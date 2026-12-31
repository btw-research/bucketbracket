package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"

	bb "github.com/btw-research/bucketbracket"
)

type coverage struct {
	Labels map[string]string `json:"labels"`
	Start  json.Number       `json:"after"`
	End    json.Number       `json:"through"`
	Count  uint64            `json:"count"`
}

type series struct {
	Labels map[string]string   `json:"metric"`
	Values [][]json.RawMessage `json:"values"`
	Native json.RawMessage     `json:"histograms"`
}
type response struct {
	Status   string   `json:"status"`
	Warnings []string `json:"warnings"`
	Infos    []string `json:"infos"`
	Data     struct {
		Type   string   `json:"resultType"`
		Result []series `json:"result"`
	} `json:"data"`
}
type group struct {
	labels     map[string]string
	buckets    map[float64]series
	sum, count *series
}

func (o options) readMatrix(enc *json.Encoder, metric string, raw []byte) error {
	var response response
	if e := decodeInput(raw, "matrix", &response); e != nil {
		return e
	}
	if response.Status != "success" || response.Data.Type != "matrix" || len(response.Warnings) > 0 || len(response.Infos) > 0 {
		return errors.New("need a successful raw matrix without warnings or info messages")
	}
	groups := make(map[string]*group)
	var keys []string
	for i := range response.Data.Result {
		s := &response.Data.Result[i]
		if (len(s.Native) > 0 && string(s.Native) != "null") || len(s.Values) == 0 {
			return errors.New("need nonempty classic histogram series")
		}
		name := s.Labels["__name__"]
		edge, isBucket := s.Labels["le"]
		delete(s.Labels, "__name__")
		delete(s.Labels, "le")
		encoded, _ := json.Marshal(s.Labels)
		k := string(encoded)
		g := groups[k]
		if g == nil {
			g = &group{s.Labels, make(map[float64]series), nil, nil}
			groups[k] = g
			keys = append(keys, k)
		}
		switch {
		case name == metric+"_count" && !isBucket && g.count == nil:
			g.count = s
		case name == metric+"_sum" && !isBucket && g.sum == nil:
			g.sum = s
		case name == metric+"_bucket" && isBucket:
			x := math.Inf(1)
			if edge != "+Inf" {
				var e error
				x, e = decimal(edge)
				if e != nil {
					return fmt.Errorf("boundary %q: %w", edge, e)
				}
			}
			if _, ok := g.buckets[x]; ok {
				return errors.New("repeated bucket")
			}
			g.buckets[x] = *s
		default:
			return fmt.Errorf("unexpected or duplicate series %q", name)
		}
	}
	if len(keys) == 0 {
		return errors.New("no histogram series")
	}
	sort.Strings(keys)
	var pool *bb.Pool
	var sources []coverage
	if o.pool {
		pool = &bb.Pool{}
	}
	for i, key := range keys {
		r, e := o.cohort(groups[key], pool)
		if e != nil {
			return fmt.Errorf("group %d: %w", i+1, e)
		}
		if o.pool {
			sources = append(sources, r.Sources...)
			continue
		}
		r.Metric = metric
		if e = enc.Encode(r); e != nil {
			return e
		}
	}
	if o.pool {
		var r result
		var e error
		if o.quantile {
			r, e = o.quantiles(pool.Quantile(o.p, o.q))
		} else {
			var interval bb.Range
			interval, e = pool.At(o.cut)
			if e == nil {
				r, e = o.decide(interval)
			}
		}
		if e != nil {
			return e
		}
		r.Metric = metric
		r.Sources = sources
		return enc.Encode(r)
	}
	return nil
}

func timestamp(s string) *big.Rat {
	if _, e := decimal(s); e != nil {
		return nil
	}
	r, _ := new(big.Rat).SetString(s)
	return r
}

func times(s series) ([]json.Number, error) {
	t := make([]json.Number, len(s.Values))
	var previous *big.Rat
	for i, v := range s.Values {
		if len(v) != 2 {
			return nil, errors.New("expected timestamp-value pair")
		}
		k := string(v[0])
		next := timestamp(k)
		if next == nil {
			return nil, errors.New("invalid timestamp")
		}
		if previous != nil && previous.Cmp(next) >= 0 {
			return nil, errors.New("timestamps must be strictly increasing")
		}
		previous = next
		t[i] = json.Number(k)
	}
	return t, nil
}

func sameTimestamp(raw json.RawMessage, count json.Number) bool {
	// times already validated the count token. Parse only differing spellings.
	if string(raw) == count.String() {
		return true
	}
	x, y := timestamp(string(raw)), timestamp(count.String())
	return x != nil && y != nil && x.Cmp(y) == 0
}

func aligned(s series, t []json.Number, fn func(int, string) error) error {
	if len(s.Values) != len(t) {
		return errors.New("unequal sample counts")
	}
	for j, v := range s.Values {
		if len(v) != 2 || !sameTimestamp(v[0], t[j]) {
			return fmt.Errorf("sample %d: timestamps differ", j)
		}
		var x string
		if e := json.Unmarshal(v[1], &x); e != nil {
			return e
		}
		if e := fn(j, x); e != nil {
			return fmt.Errorf("sample %d: %w", j, e)
		}
	}
	return nil
}

func (o options) cohort(g *group, pool *bb.Pool) (result, error) {
	infinity := math.Inf(1)
	last, ok := g.buckets[infinity]
	if !ok && len(g.buckets) > 0 || g.count == nil || o.mode == bb.Binary64 && g.sum == nil {
		return result{}, errors.New("need count, +Inf if buckets exist, and sum if using binary64")
	}
	t, e := times(*g.count)
	if e != nil {
		return result{}, e
	}
	// Check the dimensions before allocating one counter per sample per bucket.
	if o.mode == bb.Binary64 && len(g.sum.Values) != len(t) {
		return result{}, errors.New("unequal sample counts")
	}
	bounds := make([]float64, 0, len(g.buckets))
	for x, bucket := range g.buckets {
		if len(bucket.Values) != len(t) {
			return result{}, errors.New("unequal sample counts")
		}
		if x != infinity {
			bounds = append(bounds, x)
		}
	}
	sort.Float64s(bounds)
	data := make([]bb.Snapshot, len(t))
	if e = aligned(*g.count, t, func(i int, x string) error {
		n, e := counter(x)
		data[i] = bb.Snapshot{Count: n, Boundaries: bounds, Cumulative: make([]uint64, len(bounds))}
		return e
	}); e != nil {
		return result{}, e
	}
	if ok {
		if e = aligned(last, t, func(i int, x string) error {
			n, e := counter(x)
			if e != nil || n != data[i].Count {
				return errors.New("+Inf and count disagree")
			}
			return nil
		}); e != nil {
			return result{}, e
		}
	}
	if o.mode == bb.Binary64 {
		if e = aligned(*g.sum, t, func(i int, x string) error {
			f, e := decimal(x)
			data[i].Sum = f
			return e
		}); e != nil {
			return result{}, e
		}
	}
	for j, b := range bounds {
		if e = aligned(g.buckets[b], t, func(i int, x string) error {
			n, e := counter(x)
			data[i].Cumulative[j] = n
			return e
		}); e != nil {
			return result{}, fmt.Errorf("le=%g: %w", b, e)
		}
	}
	if pool != nil {
		before := pool.Count()
		if e = pool.AddWindow(data, o.mode); e != nil {
			return result{}, e
		}
		return result{Sources: []coverage{{g.labels, t[0], t[len(t)-1], pool.Count() - before}}}, nil
	}
	var out result
	if o.quantile {
		out, e = o.quantiles(bb.WindowQuantile(data, o.p, o.q, o.mode))
	} else {
		var h bb.History
		h, e = bb.Window(data, o.cut, o.mode)
		if e == nil {
			out, e = o.decide(h.Range)
			out.History = &h
		}
	}
	if e != nil {
		return result{}, e
	}
	out.Labels = g.labels
	out.Start = t[0]
	out.End = t[len(t)-1]
	return out, nil
}
