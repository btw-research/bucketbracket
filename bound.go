package bucketbracket

import (
	"errors"
	"math/big"
)

var incompatible = errors.New("sum and histogram are incompatible")

// TotalRange is the interval of possible sums for one histogram of
// nonnegative reals. LowerOpen excludes equality at Lower. A nil Upper
// means there is no finite upper limit. A finite Upper is included.
type TotalRange struct {
	Lower, Upper *big.Rat
	LowerOpen    bool
}

// PossibleTotal uses the cumulative counts and ignores Sum. It returns
// [0,0] for an empty histogram. Every total in the interval is attainable
// in the real model. A discrete recorder may impose further restrictions.
func (s Snapshot) PossibleTotal() (TotalRange, error) {
	if err := s.check(); err != nil {
		return TotalRange{}, err
	}
	lo, hi, tail, open := s.support()
	total := TotalRange{Lower: lo.rat(), LowerOpen: open}
	if !tail {
		total.Upper = hi.rat()
	}
	return total, nil
}

// WithTotal bounds the number at or below t given a closed interval
// [lo,hi] for the true sum of the observations. Sum is ignored.
// Two nil pointers mean no information about the sum.
// These bounds are sharp in the nonnegative real model, with (a,b] bins
// and the origin included. A discrete clock can narrow the set further.
func (s Snapshot) WithTotal(t float64, lo, hi *big.Rat) (Range, error) {
	v, e := s.with(fromRat(lo), fromRat(hi))
	if e != nil {
		return Range{}, e
	}
	return v.at(t)
}

func (s measured) at(t float64) (Range, error) {
	if !finite(t) {
		return Range{}, errors.New("threshold must be finite and nonnegative")
	}
	i, r := s.split(t)
	if s.lo == nil {
		return r, nil
	}
	low, high, tail, lo, hi := s.low, s.high, s.tail, s.lo, s.hi
	if r.Min == r.Max {
		return r, nil
	}
	cut := binary(t)
	left := binary(0)
	if i > 0 {
		left = binary(s.Boundaries[i-1])
	}
	a, b := r.Min, r.Max

	// Every event in the split bucket that misses adds strictly more
	// than t-left to the minimum mass. Count how many can fit.
	slack := minus(hi, low)
	if slack.sign() == 0 {
		r.Min = b
	} else if cut.cmp(left) > 0 {
		r.Min = b - capQuotient(slack, minus(cut, left), b-a, true)
	}

	// Each hit gives up right-t of maximum mass. If the last bucket is
	// unbounded and occupied, only making *all* of it good can cap the sum.
	switch {
	case !tail && i < len(s.Boundaries):
		right := binary(s.Boundaries[i])
		r.Max = a + capQuotient(minus(high, lo), minus(right, cut), b-a, false)
	case tail && i == len(s.Boundaries):
		if product(cut, fractionOf(b-a, 1)).cmp(minus(lo, high)) < 0 {
			r.Max = b - 1
		}
	}
	if !r.valid() {
		return Range{}, incompatible
	}
	return r, nil
}

// support returns the infimum, the maximum contributed by finite
// buckets, whether the upper tail is occupied, and whether the lower
// endpoint is excluded. The latter holds if any event is in an open-left bin.
func (s Snapshot) support() (low, high *fraction, tail, open bool) {
	var l, h binarySum
	var prior uint64
	for i, v := range s.Cumulative {
		if n := v - prior; n != 0 {
			if i > 0 {
				open = true
				l.add(s.Boundaries[i-1], n)
			}
			h.add(s.Boundaries[i], n)
		}
		prior = v
	}
	tail = prior < s.Count
	if tail && len(s.Boundaries) > 0 {
		l.add(s.Boundaries[len(s.Boundaries)-1], s.Count-prior)
		open = true
	}
	return l.finish(), h.finish(), tail, open
}

// min(cap, floor(x/y)), excluding equality for a strict constraint.
// x is nonnegative (positive for a strict constraint), y is positive.
// Apply the cap before narrowing to uint64, even with subnormal cutoffs.
func capQuotient(x, y *fraction, cap uint64, strict bool) uint64 {
	top := new(big.Int).Mul(&x.n, &y.d)
	bottom := new(big.Int).Mul(&x.d, &y.n)
	if strict {
		top.Sub(top, big.NewInt(1))
	}
	q := top.Quo(top, bottom)
	if !q.IsUint64() || q.Uint64() > cap {
		return cap
	}
	return q.Uint64()
}
