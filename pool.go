package bucketbracket

import (
	"errors"
	"math"
	"slices"
)

// Pool prepares disjoint populations on the same bucket grid for repeated
// threshold and nearest-rank queries. Its zero value is empty. It keeps
// one record per nonempty increment, never one record per request.
// Finish adding before concurrent reads. Do not copy a Pool after use.
type Pool struct {
	all    Snapshot
	groups []measured
	blocks []measured
	start  []int
}

// Add includes one disjoint snapshot. Input slices can be reused afterwards.
func (p *Pool) Add(s Snapshot, mode Mode) error {
	a, e := s.prepare(mode)
	if e != nil {
		return e
	}
	return p.add(a, nil)
}

// AddWindow includes all increments in one reset-free history. Its first
// snapshot is the baseline. Histories must describe disjoint events.
func (p *Pool) AddWindow(samples []Snapshot, mode Mode) error {
	var blocks []measured
	a, e := eachWindow(samples, mode, func(s measured) error {
		if s.Count != 0 {
			blocks = append(blocks, s)
		}
		return nil
	})
	if e != nil {
		return e
	}
	return p.add(a, blocks)
}

func (p *Pool) add(a measured, blocks []measured) error {
	if a.Count == 0 {
		return nil
	}
	if p.all.Count == 0 {
		p.all.Boundaries = slices.Clone(a.Boundaries)
		p.all.Cumulative = make([]uint64, len(a.Cumulative))
	}
	if !slices.Equal(a.Boundaries, p.all.Boundaries) {
		return errors.New("pool requires the same boundaries")
	}
	if math.MaxUint64-p.all.Count < a.Count {
		return errors.New("pool event count overflow")
	}
	p.all.Count += a.Count
	for j, n := range a.Cumulative {
		p.all.Cumulative[j] += n
	}
	a.Boundaries = p.all.Boundaries
	a.Cumulative = slices.Clone(a.Cumulative)
	p.groups = append(p.groups, a)
	p.start = append(p.start, len(p.blocks))
	if blocks == nil {
		p.blocks = append(p.blocks, a)
		return nil
	}
	for _, s := range blocks {
		// Each increment owns its differenced counts. Share a copy of the layout.
		s.Boundaries = p.all.Boundaries
		p.blocks = append(p.blocks, s)
	}
	return nil
}

// Count is the number of observations in the pool.
func (p *Pool) Count() uint64 { return p.all.Count }

// At adds the individual intervals after intersecting the per-history
// endpoint and increment enclosures. The objective applies to all events.
func (p *Pool) At(t float64) (Range, error) {
	if !finite(t) {
		return Range{}, errors.New("threshold must be finite and nonnegative")
	}
	var out Range
	for i, a := range p.groups {
		r, e := a.at(t)
		if e != nil {
			return Range{}, e
		}
		end := len(p.blocks)
		if i+1 < len(p.start) {
			end = p.start[i+1]
		}
		var lo, hi uint64
		for _, block := range p.blocks[p.start[i]:end] {
			b, e := block.at(t)
			if e != nil {
				return Range{}, e
			}
			lo += b.Min
			hi += b.Max
		}
		r.Min = max(r.Min, lo)
		r.Max = min(r.Max, hi)
		if !r.valid() {
			return Range{}, incompatible
		}
		out.Min += r.Min
		out.Max += r.Max
	}
	out.Count = p.all.Count
	return out, nil
}

// Quantile bounds the pooled nearest rank with exact virtual selection.
// The endpoint and increment calculations are intersected globally.
// Histories can have different start times and scrape frequencies.
func (p *Pool) Quantile(num, den uint64) (Quantile, error) {
	k, e := rank(p.all.Count, num, den)
	if e != nil || p.all.Count == 0 {
		return Quantile{}, e
	}
	i, offset := (measured{Snapshot: p.all}).local(k)
	out := Quantile{Rank: k, Count: p.all.Count}
	for _, population := range [][]measured{p.groups, p.blocks} {
		bands := make([]band, 0, len(population))
		var finite uint64
		for _, a := range population {
			b := a.band(i)
			if b.n == 0 {
				continue
			}
			bands = append(bands, b)
			if b.right != nil || b.rise != nil {
				finite += b.n
			}
		}
		l := selectRank(bands, offset, band.lower)
		if out.Lower == nil || l.Cmp(out.Lower) > 0 {
			out.Lower = l
		}
		if offset >= finite {
			continue
		}
		// With counts alone, some unbounded upper endpoints can be +Inf.
		finiteBands := bands[:0]
		for _, b := range bands {
			if b.right != nil || b.rise != nil {
				finiteBands = append(finiteBands, b)
			}
		}
		h := selectRank(finiteBands, offset, band.upper)
		if out.Upper == nil || h.Cmp(out.Upper) < 0 {
			out.Upper = h
		}
	}
	if out.Upper != nil && out.Lower.Cmp(out.Upper) > 0 {
		return Quantile{}, incompatible
	}
	return out, nil
}
