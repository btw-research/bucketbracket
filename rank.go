package bucketbracket

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
	"sort"
)

// Quantile bounds a nearest-rank order statistic. Endpoints are rational
// and may be limiting values. Upper == nil denotes an unbounded upper end.
// A nil Lower occurs only for an empty population (Count == Rank == 0).
type Quantile struct {
	Rank         uint64
	Count        uint64
	Lower, Upper *big.Rat
}

// Float64 returns an outward-rounded enclosure. The empty population
// produces two NaNs. An unbounded upper endpoint becomes positive infinity.
func (r Quantile) Float64() (float64, float64) {
	if r.Lower == nil {
		return math.NaN(), math.NaN()
	}
	down, _ := r.Lower.Float64()
	if math.IsInf(down, 1) || exact(down).Cmp(r.Lower) > 0 {
		down = math.Nextafter(down, math.Inf(-1))
	}
	up := math.Inf(1)
	if r.Upper != nil {
		up, _ = r.Upper.Float64()
		if !math.IsInf(up, 1) && exact(up).Cmp(r.Upper) < 0 {
			up = math.Nextafter(up, math.Inf(1))
		}
	}
	return down, up
}

// Quantile bounds the observation at rank ceil(p*Count/q), starting at 1.
// For example Quantile(99,100,Binary64) bounds the empirical p99.
// Use At to decide a threshold exactly at a potentially open endpoint.
func (s Snapshot) Quantile(p, q uint64, mode Mode) (Quantile, error) {
	a, e := s.prepare(mode)
	if e != nil {
		return Quantile{}, e
	}
	return a.quantile(p, q)
}

// QuantileWithTotal bounds the same nearest rank as Quantile, given a
// closed interval for the true total as in WithTotal. Use equal rational
// endpoints for an exact measurement. Sum is ignored. A lower endpoint
// can be an infimum. Call WithTotal to decide equality at a threshold.
func (s Snapshot) QuantileWithTotal(p, q uint64, lo, hi *big.Rat) (Quantile, error) {
	a, e := s.with(fromRat(lo), fromRat(hi))
	if e != nil {
		return Quantile{}, e
	}
	return a.quantile(p, q)
}

func rank(n, p, q uint64) (uint64, error) {
	if p == 0 || p > q {
		return 0, errors.New("quantile must be in (0,1]")
	}
	hi, lo := bits.Mul64(n, p)
	k, rem := bits.Div64(hi, lo, q)
	if rem > 0 {
		k++
	}
	return k, nil
}

func (s measured) quantile(p, q uint64) (Quantile, error) {
	k, e := rank(s.Count, p, q)
	if e != nil || s.Count == 0 {
		return Quantile{}, e
	}
	i, j := s.local(k)
	a := s.band(i)
	return Quantile{k, s.Count, a.lower(j).rat(), a.upper(j).rat()}, nil
}

// local returns the bin and zero-based offset of a one-based global rank.
func (s measured) local(k uint64) (int, uint64) {
	i := sort.Search(len(s.Cumulative), func(i int) bool { return s.Cumulative[i] >= k })
	if i > 0 {
		k -= s.Cumulative[i-1]
	}
	return i, k - 1
}

// One virtual sorted list per active bin. No expansion of raw observations.
type band struct {
	n           uint64
	left, right *fraction
	// rise = upper sum limit minus the support infimum. fall = finite
	// support maximum minus lower sum limit. Missing fall means that some
	// later unbounded observation can absorb all remaining mass.
	rise, fall *fraction
}

func (s measured) band(i int) band {
	a := band{n: s.Count}
	if i < len(s.Boundaries) {
		a.n = s.Cumulative[i]
	}
	if i > 0 {
		a.n -= s.Cumulative[i-1]
	}
	if a.n == 0 {
		return a
	}
	a.left = binary(0)
	if i > 0 {
		a.left = binary(s.Boundaries[i-1])
	}
	if i < len(s.Boundaries) {
		a.right = binary(s.Boundaries[i])
	}
	if s.lo != nil {
		a.rise = minus(s.hi, s.low)
		if !s.tail || a.right == nil {
			a.fall = minus(s.high, s.lo)
		}
	}
	return a
}

// At offset j, at least n-j observations in this bin are as large.
// Spend the available upward slack evenly on them.
func (b band) upper(j uint64) *fraction {
	if b.rise == nil {
		return b.right
	}
	u := shift(b.left, b.rise, b.n-j, false)
	if b.right != nil && u.cmp(b.right) > 0 {
		return b.right
	}
	return u
}

// At least j+1 observations in this bin are as small. The last rank
// of an unbounded tail must cover the residual mean of that tail.
func (b band) lower(j uint64) *fraction {
	if b.fall == nil || b.right == nil && j+1 < b.n {
		return b.left
	}
	x := shift(b.right, b.fall, j+1, true)
	if x.cmp(b.left) < 0 {
		return b.left
	}
	return x
}

// WindowQuantile bounds a nearest rank over a reset-free window. As for
// Window, the first snapshot is a baseline. It intersects the endpoint
// enclosure with one computed from the adjacent disjoint increments.
// It never computes an average of per-scrape quantiles.
func WindowQuantile(samples []Snapshot, p, q uint64, mode Mode) (Quantile, error) {
	if len(samples) < 2 {
		return Quantile{}, errors.New("need at least two snapshots")
	}
	// The net histogram fixes the bin containing the desired rank.
	first, e := samples[0].prepare(mode)
	if e != nil {
		return Quantile{}, e
	}
	last, e := samples[len(samples)-1].prepare(mode)
	if e != nil {
		return Quantile{}, e
	}
	net, e := last.since(first)
	if e != nil {
		return Quantile{}, e
	}
	out, e := net.quantile(p, q)
	if e != nil {
		return Quantile{}, e
	}
	var i int
	var offset uint64
	if out.Count != 0 {
		i, offset = net.local(out.Rank)
	}
	var bands []band
	_, e = eachWindow(samples, mode, func(d measured) error {
		if mode != CountsOnly && out.Count > 0 && d.Count > 0 {
			a := d.band(i)
			if a.n > 0 {
				bands = append(bands, a)
			}
		}
		return nil
	})
	if e != nil {
		return Quantile{}, e
	}
	if len(bands) == 0 {
		return out, nil
	}
	l := selectRank(bands, offset, band.lower)
	h := selectRank(bands, offset, band.upper)
	if l.Cmp(out.Lower) > 0 {
		out.Lower = l
	}
	if h.Cmp(out.Upper) < 0 {
		out.Upper = h
	}
	if out.Lower.Cmp(out.Upper) > 0 {
		return Quantile{}, incompatible
	}
	return out, nil
}
