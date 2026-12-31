package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strconv"

	bb "github.com/btw-research/bucketbracket"
)

var goalForm = regexp.MustCompile(`^(?:(?:0|[1-9][0-9]*)/[1-9][0-9]*|(?:0|1)?[.][0-9]+|0|1)$`)
var floatForm = regexp.MustCompile(`^(?:[0-9]+(?:[.][0-9]*)?|[.][0-9]+)(?:[eE][+-]?[0-9]{1,3})?$`)

func decimal(s string) (float64, error) {
	if len(s) > 64 || !floatForm.MatchString(s) {
		return 0, errors.New("expected a nonnegative finite decimal")
	}
	x, e := strconv.ParseFloat(s, 64)
	if e != nil {
		return 0, e
	}
	if x == 0 {
		r, _ := new(big.Rat).SetString(s)
		if r == nil || r.Sign() != 0 {
			return 0, errors.New("decimal underflow")
		}
	}
	return x, nil
}

func counter(s string) (uint64, error) {
	const top = 1 << 53
	x, e := decimal(s)
	if e != nil || x >= top {
		return 0, errors.New("counter must be in [0,2^53)")
	}
	n, ok := new(big.Rat).SetString(s)
	if !ok || !n.IsInt() || !n.Num().IsUint64() || n.Num().Uint64() != uint64(x) {
		return 0, errors.New("counter must be an exact decimal integer")
	}
	return uint64(x), nil
}

type row struct {
	ID         string    `json:"id"`
	Bounds     []string  `json:"bounds"`
	Cumulative []*uint64 `json:"cumulative"`
	Count      *uint64   `json:"count"`
	Sum        *string   `json:"sum_text"`
}

func (o options) readSnapshots(enc *json.Encoder, raw []byte) error {
	rows := 0
	for i, line := range bytes.Split(raw, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		rows++
		entry, e := o.one(line)
		if e != nil {
			return fmt.Errorf("row %d: %w", i+1, e)
		}
		if e = enc.Encode(entry); e != nil {
			return e
		}
	}
	if rows == 0 {
		return errors.New("empty input")
	}
	return nil
}

func (o options) one(line []byte) (result, error) {
	var src row
	if e := decodeInput(line, "snapshot", &src); e != nil {
		return result{}, e
	}
	n := len(src.Bounds)
	if n == 0 || len(src.Cumulative) != n || src.Count == nil || src.Bounds[n-1] != "+Inf" || src.Cumulative[n-1] == nil || *src.Cumulative[n-1] != *src.Count {
		return result{}, errors.New("need aligned bounds and cumulative with final +Inf matching count")
	}
	s := bb.Snapshot{Count: *src.Count}
	for j, x := range src.Bounds[:n-1] {
		b, e := decimal(x)
		if e != nil {
			return result{}, fmt.Errorf("boundary %d: %w", j, e)
		}
		if src.Cumulative[j] == nil {
			return result{}, errors.New("null counter")
		}
		s.Boundaries = append(s.Boundaries, b)
		s.Cumulative = append(s.Cumulative, *src.Cumulative[j])
	}
	if o.mode == bb.Binary64 {
		if src.Sum == nil {
			return result{}, errors.New("binary64 requires sum_text")
		}
		x, e := decimal(*src.Sum)
		if e != nil {
			return result{}, fmt.Errorf("sum: %w", e)
		}
		s.Sum = x
	}
	if o.quantile {
		out, e := o.quantiles(s.Quantile(o.p, o.q, o.mode))
		out.ID = src.ID
		return out, e
	}
	r, e := s.At(o.cut, o.mode)
	if e != nil {
		return result{}, e
	}
	out, e := o.decide(r)
	if e != nil {
		return result{}, e
	}
	out.ID = src.ID
	if o.examples {
		for _, v := range []uint64{r.Min, r.Max} {
			a, e := s.Explain(o.cut, o.mode, v)
			if e != nil {
				return result{}, e
			}
			out.Examples = append(out.Examples, a)
			if r.Min == r.Max {
				break
			}
		}
	}
	return out, nil
}
