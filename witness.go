package bucketbracket

import (
	"errors"
	"math/big"
)

// Atom stands for Count copies of Value. Values are exact real-model
// witnesses, typically rational. They need not be binary64 numbers.
type Atom struct {
	Count uint64
	Value *big.Rat
}

// Witness exhibits a compatible population for any good count in the
// interval returned by WithTotal. The same total conventions apply.
// It constructs one rational value per occupied (split) bucket using a
// common fraction of its width, so it can represent billions of events.
func (s Snapshot) Witness(t float64, lo, hi *big.Rat, good uint64) ([]Atom, error) {
	r, e := s.WithTotal(t, lo, hi)
	if e != nil {
		return nil, e
	}
	if good < r.Min || good > r.Max {
		return nil, errors.New("requested count outside interval")
	}
	type segment struct {
		left, right *big.Rat
		n           uint64
	}
	var bins []segment
	minSum, maxSum := new(big.Rat), new(big.Rat)
	left := new(big.Rat)
	var previous uint64
	add := func(edge *big.Rat, cumulative uint64) {
		if n := cumulative - previous; n != 0 {
			bins = append(bins, segment{left, edge, n})
			minSum.Add(minSum, times(left, n))
			maxSum.Add(maxSum, times(edge, n))
		}
		previous, left = cumulative, edge
	}
	i, _ := s.split(t)
	for k, value := range s.Boundaries {
		if k == i && value != t {
			add(exact(t), good)
		}
		add(exact(value), s.Cumulative[k])
	}
	if i == len(s.Boundaries) {
		add(exact(t), good)
	}
	artificialTop := new(big.Rat).Add(left, big.NewRat(1, 1))
	if hi != nil {
		artificialTop.Add(artificialTop, hi)
	}
	add(artificialTop, s.Count)

	// A midpoint lies strictly above every necessary open endpoint.
	// A single feasible total at the infimum requires no open endpoints.
	bottom, top := minSum, maxSum
	if lo != nil && bottom.Cmp(lo) < 0 {
		bottom = lo
	}
	if hi != nil && top.Cmp(hi) > 0 {
		top = hi
	}
	target := new(big.Rat).Add(bottom, top)
	target.Quo(target, big.NewRat(2, 1))
	ratio := new(big.Rat)
	if maxSum.Cmp(minSum) > 0 {
		ratio.Quo(difference(target, minSum), difference(maxSum, minSum))
	}
	out := make([]Atom, 0, len(bins))
	for _, b := range bins {
		x := difference(b.right, b.left)
		x.Mul(x, ratio).Add(x, b.left)
		out = append(out, Atom{b.n, x})
	}
	return out, nil
}

// Explain returns a real-model witness for At. In Binary64 mode it
// respects the rounding envelope, without reproducing the addition order.
func (s Snapshot) Explain(t float64, mode Mode, good uint64) ([]Atom, error) {
	if mode == CountsOnly {
		return s.Witness(t, nil, nil, good)
	}
	if mode != Binary64 {
		return nil, errors.New("unknown sum mode")
	}
	lo, hi, e := s.envelope()
	if e != nil {
		return nil, e
	}
	return s.Witness(t, lo.rat(), hi.rat(), good)
}
