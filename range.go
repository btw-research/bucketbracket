// Package bucketbracket bounds counts at or below a latency threshold using
// cumulative counters, and optionally a known enclosure of their total.
//
// It assumes nonnegative observations, finite upper-inclusive cutoffs and
// one internally consistent measurement population. It never interpolates.
// It also bounds the value at a specified nearest rank.
package bucketbracket

import (
	"errors"
	"math"
	"math/bits"
)

// Range describes the possible number of good events out of Count.
// Good means value <= the requested threshold. Both endpoints are inclusive.
type Range struct {
	Min   uint64 `json:"min"`
	Max   uint64 `json:"max"`
	Count uint64 `json:"count"`
}

func (r Range) valid() bool { return r.Min <= r.Max && r.Max <= r.Count }

// Add pools disjoint populations at the same threshold. They may have
// different bucket layouts. A cumulative counter and its prefix overlap.
func (r Range) Add(s Range) (Range, error) {
	if !r.valid() || !s.valid() {
		return Range{}, errors.New("invalid interval")
	}
	if r.Count > math.MaxUint64-s.Count {
		return Range{}, errors.New("pooled count overflows uint64")
	}
	return Range{r.Min + s.Min, r.Max + s.Max, r.Count + s.Count}, nil
}

// Verdict is a statement about all populations consistent with the input.
type Verdict string

const (
	Pass    Verdict = "pass"
	Fail    Verdict = "fail"
	Unknown Verdict = "unknown"
	Empty   Verdict = "empty"
)

func meets(x, n, p, q uint64) bool {
	hi, l := bits.Mul64(x, q)
	hi2, l2 := bits.Mul64(n, p)
	return hi > hi2 || hi == hi2 && l >= l2
}

// AtLeast tests whether good / Count >= p / q using exact integer products.
// A population of zero events gives Empty.
func (r Range) AtLeast(p, q uint64) (Verdict, error) {
	switch {
	case !r.valid():
		return "", errors.New("invalid interval")
	case q == 0 || p > q:
		return "", errors.New("objective must be a fraction in [0,1]")
	case r.Count == 0:
		return Empty, nil
	case meets(r.Min, r.Count, p, q):
		return Pass, nil
	case !meets(r.Max, r.Count, p, q):
		return Fail, nil
	default:
		return Unknown, nil
	}
}
