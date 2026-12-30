package bucketbracket

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
)

// Snapshot is one classic nonnegative histogram, without the +Inf bucket.
// Count supplies the total, including any events beyond the final bound.
// Sum can be omitted when using CountsOnly. Empty Boundaries is valid.
type Snapshot struct {
	Boundaries []float64
	Cumulative []uint64
	Count      uint64
	Sum        float64
}

// Mode specifies the provenance of an observation sum.
type Mode int

const (
	// CountsOnly ignores Sum, even if present.
	CountsOnly Mode = iota
	// Binary64 assumes round-to-nearest binary64 additions from zero over
	// the same binary64 observations. No overflow, lossy transport or hidden scaling.
	Binary64
)

func finite(x float64) bool { return x >= 0 && !math.IsInf(x, 1) }
func (s Snapshot) check() error {
	if len(s.Boundaries) != len(s.Cumulative) {
		return errors.New("boundary and counter lengths differ")
	}
	for i, x := range s.Boundaries {
		if !finite(x) || i > 0 && x <= s.Boundaries[i-1] {
			return fmt.Errorf("invalid or unordered boundary at %d", i)
		}
		if s.Cumulative[i] > s.Count || i > 0 && s.Cumulative[i] < s.Cumulative[i-1] {
			return fmt.Errorf("invalid cumulative count at %d", i)
		}
	}
	return nil
}

func (q Snapshot) split(t float64) (int, Range) {
	i := sort.SearchFloat64s(q.Boundaries, t)
	out := Range{0, q.Count, q.Count}
	if i > 0 {
		out.Min = q.Cumulative[i-1]
	}
	if i < len(q.Boundaries) {
		out.Max = q.Cumulative[i]
		if q.Boundaries[i] == t {
			out.Min = out.Max
		}
	}
	return i, out
}

// At bounds observations at or below t. The bucket edges, observations
// and t use the same unit. Binary64 mode compares the exact real values
// represented by the floats and checks consistency with the sum enclosure.
func (s Snapshot) At(t float64, mode Mode) (Range, error) {
	v, e := s.prepare(mode)
	if e != nil {
		return Range{}, e
	}
	return v.at(t)
}

// Since bounds the events added since old. The caller must establish that
// old is a prefix of s, with no counter reset or different label set.
// It rejects visible violations, including decreases in noncumulative bins.
// The sum enclosures are differenced conservatively, before any rounding.
func (s Snapshot) Since(old Snapshot, t float64, mode Mode) (Range, error) {
	a, e := old.prepare(mode)
	if e != nil {
		return Range{}, fmt.Errorf("old snapshot: %w", e)
	}
	b, e := s.prepare(mode)
	if e != nil {
		return Range{}, fmt.Errorf("new snapshot: %w", e)
	}
	d, e := b.since(a)
	if e != nil {
		return Range{}, e
	}
	return d.at(t)
}

type measured struct {
	Snapshot
	lo, hi    *fraction
	low, high *fraction
	tail      bool
}

func (s Snapshot) prepare(mode Mode) (measured, error) {
	switch mode {
	case CountsOnly:
		return s.with(nil, nil)
	case Binary64:
		lo, hi, e := s.envelope()
		if e != nil {
			return measured{}, e
		}
		return s.with(lo, hi)
	default:
		return measured{}, errors.New("unknown sum mode")
	}
}

func (s Snapshot) with(lo, hi *fraction) (measured, error) {
	if e := s.check(); e != nil {
		return measured{}, e
	}
	v := measured{Snapshot: s, lo: lo, hi: hi}
	if lo == nil && hi == nil {
		return v, nil
	}
	if lo == nil || hi == nil || lo.sign() < 0 || lo.cmp(hi) > 0 {
		return measured{}, errors.New("invalid bounds on total")
	}
	var open bool
	v.low, v.high, v.tail, open = s.support()
	if cmp := v.low.cmp(hi); cmp > 0 || cmp == 0 && open || !v.tail && v.high.cmp(lo) < 0 {
		return measured{}, incompatible
	}
	return v, nil
}

func (s measured) since(old measured) (measured, error) {
	if old.Count > s.Count {
		return measured{}, errors.New("count decreased")
	}
	if len(old.Boundaries) != len(s.Boundaries) {
		return measured{}, errors.New("layout changed")
	}
	d := Snapshot{Boundaries: s.Boundaries, Cumulative: make([]uint64, len(s.Cumulative)), Count: s.Count - old.Count}
	for i, v := range s.Cumulative {
		if old.Boundaries[i] != s.Boundaries[i] {
			return measured{}, errors.New("layout changed")
		}
		if v < old.Cumulative[i] {
			return measured{}, fmt.Errorf("counter %d decreased", i)
		}
		d.Cumulative[i] = v - old.Cumulative[i]
	}
	if s.lo == nil {
		return d.with(nil, nil)
	}
	x := minus(s.lo, old.hi)
	if x.sign() < 0 {
		x = binary(0)
	}
	return d.with(x, minus(s.hi, old.lo))
}

const limit = uint64(1) << 53

// A fresh sum of n binary64 observations has at most m = max(n-1, 0)
// nontrivial additions. Adding zero is exact. Each path's rounding factor
// lies between 1-mu and 1/(1-mu), u=2^-53. Invert this same enclosure.
func (s Snapshot) envelope() (*fraction, *fraction, error) {
	if !finite(s.Sum) || s.Count >= limit {
		return nil, nil, errors.New("binary64 requires finite nonnegative sum and count below 2^53")
	}
	x := binary(s.Sum)
	additions := max(s.Count, 1) - 1
	k := limit - additions
	return product(x, fractionOf(k, limit)), product(x, fractionOf(limit, k)), nil
}

func exact(x float64) *big.Rat            { return new(big.Rat).SetFloat64(x) }
func events(n uint64) *big.Rat            { return new(big.Rat).SetUint64(n) }
func difference(a, b *big.Rat) *big.Rat   { return new(big.Rat).Sub(a, b) }
func times(x *big.Rat, n uint64) *big.Rat { return new(big.Rat).Mul(x, events(n)) }
