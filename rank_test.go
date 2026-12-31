package bucketbracket

import (
	"math"
	"math/big"
	"math/rand"
	"sort"
	"testing"
)

func TestVirtualSelection(t *testing.T) {
	rng := rand.New(rand.NewSource(33125))
	tests := 0
	for it := 0; it < 250; it++ {
		bins := make([]band, 1+rng.Intn(14))
		for i := range bins {
			bins[i] = band{uint64(1 + rng.Intn(10)), binary(2), binary(5), fractionOf(uint64(rng.Intn(32)), 3), fractionOf(uint64(rng.Intn(30)), 4)}
		}
		for _, at := range []element{band.lower, band.upper} {
			var ground []*big.Rat
			for _, b := range bins {
				for j := uint64(0); j < b.n; j++ {
					ground = append(ground, at(b, j).rat())
				}
			}
			sort.Slice(ground, func(a, b int) bool { return ground[a].Cmp(ground[b]) < 0 })
			for _, k := range []int{0, 1 % len(ground), len(ground) / 2, rng.Intn(len(ground)), len(ground) - 1} {
				got := selectRank(bins, uint64(k), at)
				if ground[k].Cmp(got) != 0 {
					t.Fatal(k, ground[k], got)
				}
				tests++
			}
		}
	}
	// Zero-based positions near the uint64 limit. No expansion.
	a := band{n: 1 << 63, left: binary(0), right: binary(1), rise: binary(1)}
	b := band{n: 1<<63 - 1, left: binary(0), right: binary(1), rise: binary(1)}
	if got := selectRank([]band{a, b}, math.MaxUint64-4, band.upper); got.Cmp(big.NewRat(1, 2)) != 0 {
		t.Fatal(got)
	}
	t.Log(tests, "selection comparisons and a uint64-sized union")
}

func TestRankDual(t *testing.T) {
	rng := rand.New(rand.NewSource(58094))
	cnt := 0
	for it := 0; it < 180; it++ {
		s := Snapshot{Boundaries: []float64{0, .5, 1, 2, 4}, Cumulative: make([]uint64, 5)}
		if it%4 == 0 {
			s = Snapshot{}
		}
		for m := rng.Intn(12) + 1; m > 0; m-- {
			observe(&s, float64(rng.Intn(11))/2)
		}
		total := exact(s.Sum)
		for j := uint64(1); j <= s.Count; j++ {
			q, e := s.QuantileWithTotal(j, s.Count, total, total)
			if e != nil || q.Rank != j {
				t.Fatal(q, e)
			}
			for cut := 0.; cut <= 8; cut += .25 {
				r, e := s.WithTotal(cut, total, total)
				if e != nil {
					t.Fatal(e)
				}
				must := q.Upper.Cmp(exact(cut)) <= 0
				cmp := q.Lower.Cmp(exact(cut))
				if must != (r.Min >= j) || cmp < 0 && r.Max < j || cmp > 0 && r.Max >= j {
					t.Fatal(s, j, q, cut, r)
				}
				cnt++
			}
		}
	}
	t.Log(cnt, "rank and threshold comparisons")
}

func TestActualQuantile(t *testing.T) {
	rng := rand.New(rand.NewSource(178734))
	count := 0
	for it := 0; it < 250; it++ {
		s := Snapshot{Boundaries: []float64{0, .1, 1, 10, 20}, Cumulative: make([]uint64, 5)}
		if it%4 == 0 {
			s = Snapshot{}
		}
		observe(&s, 1e5)
		snaps := []Snapshot{s}
		var values []float64
		for m := rng.Intn(22) + 1; m > 0; m-- {
			s.Cumulative = append([]uint64(nil), s.Cumulative...)
			for x := rng.Intn(7); x > 0; x-- {
				v := math.Ldexp(rng.Float64(), rng.Intn(27)-16)
				if x == 4 {
					v = 0
				}
				values = append(values, v)
				observe(&s, v)
			}
			snaps = append(snaps, s)
		}
		sort.Float64s(values)
		for _, p := range []uint64{1, 50, 90, 99, 100} {
			for _, mode := range []Mode{CountsOnly, Binary64} {
				q, e := WindowQuantile(snaps, p, 100, mode)
				if e != nil {
					t.Fatal(e)
				}
				lo, hi := q.Float64()
				k := (p*uint64(len(values)) + 99) / 100
				if k == 0 {
					if !math.IsNaN(lo) || !math.IsNaN(hi) {
						t.Fatal(q)
					}
					continue
				}
				if k != q.Rank || lo > values[k-1] || hi < values[k-1] {
					t.Fatal(lo, hi, k, values)
				}
				if q.Lower.Cmp(exact(lo)) < 0 || q.Upper != nil && q.Upper.Cmp(exact(hi)) > 0 {
					t.Fatal("inward rounding")
				}
				count++
			}
		}
	}
	t.Log(count, "window quantiles checked against sorted events")
}

func TestRankEdges(t *testing.T) {
	r, e := (Snapshot{Count: math.MaxUint64}).Quantile(math.MaxUint64-1, math.MaxUint64, CountsOnly)
	if e != nil || r.Rank != math.MaxUint64-1 || r.Upper != nil {
		t.Fatal(r, e)
	}
	if _, e := (Snapshot{}).Quantile(0, 5, CountsOnly); e == nil {
		t.Fatal("quantile 0")
	}
	if _, e := WindowQuantile([]Snapshot{{}, {Count: 1}, {}}, 1, 1, CountsOnly); e == nil {
		t.Fatal("reset")
	}
	if _, e := WindowQuantile([]Snapshot{{}}, 1, 1, Binary64); e == nil {
		t.Fatal("one sample")
	}
	if _, e := (Snapshot{Sum: -1}).Quantile(1, 1, Binary64); e == nil {
		t.Fatal("negative")
	}
	x := times(exact(math.MaxFloat64), 2)
	lo, hi := (Quantile{1, 1, x, x}).Float64()
	if lo != math.MaxFloat64 || !math.IsInf(hi, 1) {
		t.Fatal(lo, hi)
	}
}
func TestRankInterval(t *testing.T) {
	s := Snapshot{Count: 5, Boundaries: []float64{2, 9}, Cumulative: []uint64{2, 5}}
	lo, hi := big.NewRat(59, 2), exact(31)
	q, err := s.QuantileWithTotal(1, 2, lo, hi)
	if err != nil || q.Rank != 3 || q.Lower.Cmp(big.NewRat(15, 2)) != 0 || q.Upper.Cmp(exact(9)) != 0 {
		t.Fatal(q, err)
	}
	// Each duration can be at most its bin ceiling, totaling 31.
	for _, ends := range [][2]*big.Rat{{exact(32), exact(32)}, {hi, lo}, {nil, hi}, {lo, nil}} {
		if _, err := s.QuantileWithTotal(1, 2, ends[0], ends[1]); err == nil {
			t.Fatal(ends)
		}
	}
	q, err = s.QuantileWithTotal(1, 2, nil, nil)
	if err != nil || q.Lower.Cmp(exact(2)) != 0 || q.Upper.Cmp(exact(9)) != 0 {
		t.Fatal(q, err)
	}
	if _, err := s.QuantileWithTotal(0, 2, lo, hi); err == nil {
		t.Fatal("zero rank")
	}
}
