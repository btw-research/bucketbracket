package bucketbracket

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// Oracle for tiny inputs. View sorted observations one by one. At rank j,
// intersect the rank's bin with the required side of the cut. Only this
// test expands the observations. All edges here are small multiples of 1/4.
func possible(s Snapshot, threshold, lo, hi float64, k uint64) bool {
	lower, upper := 0., 0.
	strict := false
	for j := uint64(0); j < s.Count; j++ {
		l, u := 0., math.Inf(1)
		excluded := false
		for i, hits := range s.Cumulative {
			if j < hits {
				u = s.Boundaries[i]
				break
			}
			l, excluded = s.Boundaries[i], true
		}
		if j < k {
			u = math.Min(u, threshold)
		} else {
			l = math.Max(l, threshold)
			excluded = true
		}
		if u < l || u == l && excluded {
			return false
		}
		strict = strict || excluded
		lower += l
		upper += u
	}
	return (lower < hi || lower == hi && !strict) && upper >= lo
}

func validate(t *testing.T, s Snapshot, cut float64, lo, hi *big.Rat, k uint64, atoms []Atom) {
	t.Helper()
	var n, g uint64
	total := new(big.Rat)
	counts := make([]uint64, len(s.Cumulative))
	for _, a := range atoms {
		if a.Count == 0 || a.Value.Sign() < 0 {
			t.Fatal("invalid witness atom", a)
		}
		n += a.Count
		total.Add(total, times(a.Value, a.Count))
		if a.Value.Cmp(exact(cut)) <= 0 {
			g += a.Count
		}
		for j, b := range s.Boundaries {
			if a.Value.Cmp(exact(b)) <= 0 {
				counts[j] += a.Count
			}
		}
	}
	for j, c := range counts {
		if c != s.Cumulative[j] {
			t.Fatal("wrong witness bucket", s, j, c, atoms)
		}
	}
	if n != s.Count || k != g || lo != nil && (total.Cmp(lo) < 0 || total.Cmp(hi) > 0) {
		t.Fatal("invalid witness", s, cut, k, lo, hi, total, n, g, atoms)
	}
}

func TestSingleObservation(t *testing.T) {
	first := Snapshot{Count: 1, Sum: 1}
	r, err := first.At(1, Binary64)
	if err != nil || r != (Range{1, 1, 1}) {
		t.Fatal("fresh sum", r, err)
	}
	// Both 1 and the next binary64 number above 1 give a rounded sum of 2
	// when added to 1. The single increment can fall on either side of 1.
	next := Snapshot{Count: 2, Sum: 2}
	r, err = next.Since(first, 1, Binary64)
	if err != nil || r != (Range{0, 1, 1}) {
		t.Fatal("one-event increment", r, err)
	}
	r, err = first.WithTotal(1, exact(.75), exact(1.25))
	if err != nil || r != (Range{0, 1, 1}) {
		t.Fatal("explicit total interval", r, err)
	}
}

func TestFourEvents(t *testing.T) {
	h := Snapshot{Boundaries: []float64{2, 5}, Cumulative: []uint64{3, 4}, Count: 4, Sum: 3.5}
	// One value exceeds 2, so at most one of the first three exceeds 1.
	// Both limits have witnesses with the same exact sum.
	total := exact(3.5)
	validate(t, h, 1, total, total, 2, []Atom{{2, exact(0)}, {1, exact(1.25)}, {1, exact(2.25)}})
	validate(t, h, 1, total, total, 3, []Atom{{3, exact(.25)}, {1, exact(2.75)}})
	for _, tc := range []struct {
		s    Snapshot
		mode Mode
		want Range
		half Verdict
	}{
		{h, CountsOnly, Range{0, 3, 4}, Unknown},
		{Snapshot{Count: 4, Sum: 3.5}, Binary64, Range{1, 4, 4}, Unknown},
		{h, Binary64, Range{2, 3, 4}, Pass},
	} {
		r, err := tc.s.At(1, tc.mode)
		if err != nil || r != tc.want {
			t.Fatal(tc, r, err)
		}
		if v, err := r.AtLeast(1, 2); err != nil || v != tc.half {
			t.Fatal(tc, v, err)
		}
		if v, err := r.AtLeast(3, 4); err != nil || v != Unknown {
			t.Fatal(tc, v, err)
		}
	}
}

func TestSmallOracle(t *testing.T) {
	checked, certs := 0, 0
	for _, bounds := range [][]float64{nil, {0}, {1}, {0, 1}, {1, 2}, {0, 1, 2}, {1, 2, 3}} {
		for n := uint64(0); n <= 5; n++ {
			s := Snapshot{Boundaries: bounds, Cumulative: make([]uint64, len(bounds)), Count: n}
			var enumerate func(int, uint64)
			enumerate = func(i int, min uint64) {
				if i < len(bounds) {
					for x := min; x <= n; x++ {
						s.Cumulative[i] = x
						enumerate(i+1, x)
					}
					return
				}
				for _, cut := range []float64{0, .5, 1, 1.5, 2, 2.5, 3, 5} {
					for sum := 0; sum <= 4*int(n)+2; sum++ {
						for _, plus := range []float64{0, .25} {
							lo, hi := float64(sum), float64(sum)+plus
							a, b := exact(lo), exact(hi)
							r, err := s.WithTotal(cut, a, b)
							for k := uint64(0); k <= n; k++ {
								can := possible(s, cut, lo, hi, k)
								if can != (err == nil && r.Min <= k && k <= r.Max) {
									t.Fatalf("%+v cut=%g sum=%g..%g k=%d range=%v err=%v feasible=%v", s, cut, lo, hi, k, r, err, can)
								}
								checked++
								if can {
									atoms, e := s.Witness(cut, a, b, k)
									if e != nil {
										t.Fatal(e)
									}
									validate(t, s, cut, a, b, k, atoms)
									certs++
								}
							}
						}
					}
				}
			}
			enumerate(0, 0)
		}
	}
	t.Log(checked, "feasibility decisions,", certs, "witnesses")
}

func observe(s *Snapshot, x float64) {
	for i, b := range s.Boundaries {
		if x <= b {
			s.Cumulative[i]++
		}
	}
	s.Sum += x
	s.Count++
}

func TestRandomWindows(t *testing.T) {
	rng := rand.New(rand.NewSource(348891))
	for it := 0; it < 3000; it++ {
		bounds := []float64{0, 1e-200, .0001, .1, 10, 1e200}
		a := Snapshot{Boundaries: bounds, Cumulative: make([]uint64, len(bounds))}
		draw := func() float64 {
			switch rng.Intn(4) {
			case 0:
				return math.Ldexp(rng.Float64(), rng.Intn(2055)-1075)
			case 1:
				return bounds[rng.Intn(len(bounds))]
			case 2:
				return rng.Float64()
			default:
				return math.SmallestNonzeroFloat64
			}
		}
		for n := rng.Intn(50); n > 0; n-- {
			observe(&a, draw())
		}
		cut := draw()
		b := a
		b.Cumulative = append([]uint64{}, a.Cumulative...)
		var k uint64
		for n := rng.Intn(40); n > 0; n-- {
			x := draw()
			if x <= cut {
				k++
			}
			observe(&b, x)
		}
		for _, mode := range []Mode{CountsOnly, Binary64} {
			r, e := b.Since(a, cut, mode)
			if e != nil || r.Count != b.Count-a.Count || r.Min > k || r.Max < k {
				t.Fatalf("lost actual answer %v %v %g %d %v %v", a, b, cut, k, r, e)
			}
		}
	}
}

func TestErrors(t *testing.T) {
	for _, s := range []Snapshot{
		{Boundaries: []float64{1}},
		{Boundaries: []float64{1, 1}, Cumulative: []uint64{1, 1}, Count: 1},
		{Boundaries: []float64{1, 2}, Cumulative: []uint64{1, 0}, Count: 1},
		{Boundaries: []float64{1, 2}, Cumulative: []uint64{1, 2}, Count: 1},
		{Boundaries: []float64{-1}, Cumulative: []uint64{1}, Count: 1},
		{Boundaries: []float64{math.Inf(1)}, Cumulative: []uint64{1}, Count: 1},
		{Sum: math.Inf(1)}, {Sum: math.NaN()}, {Sum: -.5}, {Count: 1 << 53}, {Sum: .5},
	} {
		if _, e := s.At(1, Binary64); e == nil {
			t.Fatal("accepted", s)
		}
	}
	s := Snapshot{[]float64{1, 2}, []uint64{0, 1}, 1, 1.5}
	for _, cut := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, e := s.At(cut, CountsOnly); e == nil {
			t.Fatal(cut)
		}
	}
	if _, e := s.At(1, Mode(9)); e == nil {
		t.Fatal("unknown mode")
	}
	for _, v := range [][2]*big.Rat{{nil, exact(3)}, {exact(2), nil}, {exact(2), exact(1)}, {exact(-1), exact(1)}} {
		if _, e := s.WithTotal(2, v[0], v[1]); e == nil {
			t.Fatal(v)
		}
	}
	if _, e := s.Explain(2, Binary64, 0); e == nil {
		t.Fatal("impossible count")
	}
	for _, v := range []Snapshot{
		{[]float64{1, 2}, []uint64{1, 1}, 1, .25},
		{[]float64{1, 2}, []uint64{0, 2}, 2, 2.5},
		{[]float64{1}, []uint64{0}, 1, 1.5},
		{[]float64{1, 2.5}, []uint64{0, 1}, 1, 1.75},
	} {
		if _, e := s.Since(v, 2, CountsOnly); e == nil {
			t.Fatal("accepted", v)
		}
	}
	// Every cumulative counter grows, but the count in (1,2] shrinks.
	z := Snapshot{[]float64{1, 2}, []uint64{3, 3}, 4, 4}
	if _, e := z.Since(s, 1, CountsOnly); e == nil {
		t.Fatal("shrunken bin")
	}
}

func TestRecordedZero(t *testing.T) {
	// A recorded boundary at zero counts exact zeros. With only the
	// second boundary, both (0,1) and (0.5,0.5) explain the data.
	s := Snapshot{Boundaries: []float64{0, 2}, Cumulative: []uint64{1, 2}, Count: 2}
	r, err := s.WithTotal(0, exact(1), exact(1))
	if err != nil || r != (Range{1, 1, 2}) {
		t.Fatal(r, err)
	}
	s.Boundaries, s.Cumulative = s.Boundaries[1:], s.Cumulative[1:]
	r, err = s.WithTotal(0, exact(1), exact(1))
	if err != nil || r != (Range{0, 1, 2}) {
		t.Fatal(r, err)
	}
}

func TestRationalEquality(t *testing.T) {
	s := Snapshot{Count: 3}
	// Two misses at a cut of 2 would consume strictly more than 4.
	r, e := s.WithTotal(2, exact(4), exact(4))
	if e != nil || r != (Range{2, 3, 3}) {
		t.Fatal(r, e)
	}
	s.Sum = 4
	r, e = s.At(2, Binary64) // Rounding uncertainty can change the verdict.
	if e != nil || r != (Range{1, 3, 3}) {
		t.Fatal(r, e)
	}
	s = Snapshot{Count: 2, Sum: math.MaxFloat64}
	r, e = s.At(math.SmallestNonzeroFloat64, Binary64)
	if e != nil || r != (Range{0, 1, 2}) {
		t.Fatal(r, e)
	}
}

func TestRange(t *testing.T) {
	m := uint64(math.MaxUint64)
	r := Range{m - 1, m - 1, m}
	if v, e := r.AtLeast(m-1, m); e != nil || v != Pass {
		t.Fatal(v, e)
	}
	if v, e := r.AtLeast(m-2, m-1); e != nil || v != Pass {
		t.Fatal(v, e)
	}
	if v, e := r.AtLeast(m, m); e != nil || v != Fail {
		t.Fatal(v, e)
	}
	if _, e := r.Add(Range{0, 1, 1}); e == nil {
		t.Fatal("wrapped sum")
	}
	if _, e := r.AtLeast(0, 0); e == nil {
		t.Fatal("invalid goal")
	}
	if _, e := r.AtLeast(2, 1); e == nil {
		t.Fatal("invalid goal")
	}
	if v, e := (Range{}).AtLeast(1, 2); e != nil || v != Empty {
		t.Fatal(v, e)
	}
	if _, e := (Range{13, 9, 9}).AtLeast(1, 2); e == nil {
		t.Fatal("invalid range")
	}
	p, e := (Range{2, 3, 4}).Add(Range{1, 1, 2})
	if e != nil || p != (Range{3, 4, 6}) {
		t.Fatal(p, e)
	}
	if v, e := p.AtLeast(2, 3); e != nil || v != Unknown {
		t.Fatal(v, e)
	}
}
func TestDeadlineWithEarlierBucket(t *testing.T) {
	s := Snapshot{Boundaries: []float64{1, 8}, Cumulative: []uint64{1, 4}, Count: 4}
	for _, tc := range []struct {
		upper float64
		want  uint64
	}{
		{7, 3}, {7.75, 2},
	} {
		lo, hi := exact(7), exact(tc.upper)
		r, err := s.WithTotal(3, lo, hi)
		if err != nil || r != (Range{tc.want, 4, 4}) {
			t.Fatal(tc, r, err)
		}
	}
	a, b := exact(7), exact(7.75)
	validate(t, s, 3, a, a, 3, []Atom{{1, exact(0)}, {2, exact(1.5)}, {1, exact(4)}})
	validate(t, s, 3, a, a, 4, []Atom{{1, exact(0)}, {2, exact(2)}, {1, exact(3)}})
	validate(t, s, 3, a, b, 2, []Atom{{1, exact(0)}, {1, exact(1.25)}, {2, exact(3.25)}})
}

func TestRunningSum(t *testing.T) {
	first := Snapshot{Count: 1, Sum: 1}
	next := Snapshot{Count: 2, Sum: math.Nextafter(1, 0)}
	// Enclosures touch, but a running total cannot decrease.
	if _, e := next.Since(first, 0, Binary64); e == nil {
		t.Fatal("accepted a decreasing running sum")
	}
	samples := []Snapshot{first, next, {Count: 3, Sum: 2}}
	var pool Pool
	if _, e := Window(samples, 0, Binary64); e == nil {
		t.Fatal("accepted a decrease between valid endpoints")
	}
	if _, e := WindowQuantile(samples, 1, 2, Binary64); e == nil {
		t.Fatal("quantile accepted a decreasing running sum")
	}
	if e := pool.AddWindow(samples, Binary64); e == nil || pool.Count() != 0 {
		t.Fatal("invalid history added to pool")
	}
	if _, e := next.Since(first, 0, CountsOnly); e != nil {
		t.Fatal(e)
	}
	next.Sum = 1
	if _, e := next.Since(first, 0, Binary64); e != nil {
		t.Fatal("a new observation can leave the sum unchanged", e)
	}
	change := Snapshot{Count: 2, Sum: math.Nextafter(1, 2)}
	if _, e := change.Since(next, 0, Binary64); e == nil {
		t.Fatal("sum changed while count stayed constant")
	}
	if _, e := next.Since(next, 0, Binary64); e != nil {
		t.Fatal("identical consecutive readings", e)
	}
}
func TestAllLate(t *testing.T) {
	s := Snapshot{Boundaries: []float64{10}, Cumulative: []uint64{4}, Count: 4}
	for good := uint64(0); good <= 4; good++ {
		lower, upper := 4*(4-good), 4*good+10*(4-good)
		for twice := uint64(0); twice <= 82; twice++ {
			total := big.NewRat(int64(twice), 2)
			_, err := s.Witness(4, total, total, good)
			want := (good == 4 || twice > 2*lower) && twice <= 2*upper
			if (err == nil) != want {
				t.Fatal(good, total, want, err)
			}
		}
	}
	r, err := s.WithTotal(4, exact(17), exact(17))
	if err != nil || r != (Range{0, 3, 4}) {
		t.Fatal(r, err)
	}
}
func TestPossibleTotal(t *testing.T) {
	for _, tc := range []struct {
		s    Snapshot
		low  int64
		high int64 // -1 for unbounded
		open bool
	}{
		{Snapshot{}, 0, 0, false},
		{Snapshot{Count: 7}, 0, -1, false},
		{Snapshot{[]float64{0}, []uint64{3}, 3, 123}, 0, 0, false},
		{Snapshot{[]float64{0}, []uint64{2}, 3, 0}, 0, -1, true},
		{Snapshot{[]float64{3, 7}, []uint64{4, 4}, 4, 0}, 0, 12, false},
		{Snapshot{[]float64{3, 7}, []uint64{1, 4}, 4, 0}, 9, 24, true},
		{Snapshot{[]float64{3, 7}, []uint64{1, 3}, 4, 0}, 13, -1, true},
	} {
		s := tc.s
		got, err := s.PossibleTotal()
		if err != nil || got.Lower.Cmp(big.NewRat(tc.low, 1)) != 0 || got.LowerOpen != tc.open {
			t.Fatal(s, got, err)
		}
		if (got.Upper == nil) != (tc.high < 0) || got.Upper != nil && got.Upper.Cmp(big.NewRat(tc.high, 1)) != 0 {
			t.Fatal(s, got)
		}
		for i := int64(0); i <= 60; i++ {
			total := big.NewRat(i, 2)
			_, err := s.WithTotal(1, total, total)
			in := (i > 2*tc.low || i == 2*tc.low && !tc.open) && (tc.high < 0 || i <= 2*tc.high)
			if (err == nil) != in {
				t.Fatal(s, total, in, err)
			}
		}
	}
	if _, err := (Snapshot{Count: 1, Cumulative: []uint64{0}}).PossibleTotal(); err == nil {
		t.Fatal("unmatched cumulative count")
	}
}
