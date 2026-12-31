package bucketbracket

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

func TestSmallIncrement(t *testing.T) {
	const cut = .005
	// 72 million copies of 1/128 and 28 million of 1/64 sum exactly.
	a := Snapshot{Count: 100_000_000, Sum: 1_000_000}
	for _, tc := range []struct {
		x    float64
		want Range
	}{
		{.0049, Range{1, 1, 1}},
		{.005, Range{0, 1, 1}},
		{.0051, Range{0, 0, 1}},
	} {
		b := a
		observe(&b, tc.x)
		r, e := b.Since(a, cut, Binary64)
		if e != nil || r != tc.want {
			t.Fatal(tc, r, e)
		}
		if a.Sum+math.Nextafter(tc.x, math.Inf(1)) != b.Sum {
			t.Fatal("the next larger observation should give the same reading")
		}
		q, e := WindowQuantile([]Snapshot{a, b}, 1, 1, Binary64)
		if e != nil || q.Count != 1 || q.Lower.Cmp(exact(tc.x)) > 0 || q.Upper.Cmp(exact(tc.x)) < 0 {
			t.Fatal(tc, q, e)
		}
	}
	// The bucket reports one new hit but the sum grew by about 10 ms.
	a.Boundaries, a.Cumulative = []float64{cut}, []uint64{0}
	b := Snapshot{a.Boundaries, []uint64{1}, a.Count + 1, a.Sum + .01}
	if _, err := b.Since(a, cut, Binary64); err != incompatible {
		t.Fatal("inconsistent increment", err)
	}
	if r, e := b.Since(a, cut, CountsOnly); e != nil || r != (Range{1, 1, 1}) {
		t.Fatal("counts only", r, e)
	}
}

func TestIncrementEnclosure(t *testing.T) {
	// One positive duration followed by zeros can realize any of these
	// starting readings. Include unchanged sums and absorbed increments.
	rng := rand.New(rand.NewSource(10051))
	for i := 0; i < 1024; i++ {
		a := Snapshot{Count: limit - 33, Sum: math.Ldexp(rng.Float64(), rng.Intn(2040)-1030)}
		switch i % 8 {
		case 0:
			a.Sum = 0
		case 1:
			a = Snapshot{}
		case 2:
			a.Sum = math.SmallestNonzeroFloat64
		case 3:
			a.Sum = math.MaxFloat64
		}
		b := a
		mass := new(big.Rat)
		for n := rng.Intn(33); n > 0; n-- {
			x := math.Ldexp(rng.Float64(), rng.Intn(2040)-1030)
			if math.IsInf(b.Sum+x, 1) {
				x = math.SmallestNonzeroFloat64
			}
			observe(&b, x)
			mass.Add(mass, exact(x))
		}
		first, e := a.prepare(Binary64)
		if e != nil {
			t.Fatal(e)
		}
		last, e := b.prepare(Binary64)
		if e != nil {
			t.Fatal(e)
		}
		d, e := last.since(first)
		if e != nil || d.lo.rat().Cmp(mass) > 0 || d.hi.rat().Cmp(mass) < 0 {
			t.Fatal("lost true increment", i, e)
		}
		if d.lo.sign() < 0 || d.lo.cmp(minus(last.lo, first.hi)) < 0 || d.hi.cmp(minus(last.hi, first.lo)) > 0 {
			t.Fatal("wider than subtraction of total intervals", i)
		}
		if a.Sum == 0 && d.Count <= 1 && d.lo.cmp(d.hi) != 0 {
			t.Fatal("adding to zero must be exact", i)
		}
	}
}
func TestCloseToThreshold(t *testing.T) {
	const cut = .005
	for _, tc := range []struct {
		count uint64
		start float64
		x     float64
		hits  uint64
	}{
		{10_000, 100, .00500000000001, 0},
		{1_000, 10, .004999999999999, 1},
	} {
		// Both baselines use 72% at 1/128 and 28% at 1/64.
		a := Snapshot{Count: tc.count, Sum: tc.start}
		b := a
		observe(&b, tc.x)
		// Monotonicity forces a decision when the reading differs
		// from the sum obtained by adding exactly the threshold.
		if tc.hits == 0 && b.Sum <= a.Sum+cut || tc.hits == 1 && b.Sum >= a.Sum+cut {
			t.Fatal("degenerate fixture", tc)
		}
		r, e := b.Since(a, cut, Binary64)
		if e != nil || r != (Range{tc.hits, tc.hits, 1}) {
			t.Error("missed decision", tc, r, e)
		}
		a.Boundaries, a.Cumulative = []float64{cut}, []uint64{0}
		b.Boundaries, b.Cumulative = a.Boundaries, []uint64{1 - tc.hits}
		if _, e := b.Since(a, cut, Binary64); e != incompatible {
			t.Error("accepted contradicted bucket", tc, e)
		}
	}
}
func TestOneAddition(t *testing.T) {
	tiny := math.SmallestNonzeroFloat64
	maximum := math.MaxFloat64
	for _, tc := range []struct {
		start, end, lo, hi float64
	}{
		{tiny, tiny, 0, 0},
		{tiny, 2 * tiny, tiny, tiny},
		{1, 1, 0, 0x1p-53},
		{1, 2, math.Nextafter(1, 0), math.Nextafter(1, 2)},
		{maximum, maximum, 0, 0x1p970},
		{tiny, maximum, maximum, maximum},
	} {
		lo, hi := oneAddition(tc.start, tc.end)
		if lo != tc.lo || hi != tc.hi {
			t.Fatal(tc, lo, hi)
		}
	}

	// Probe widely separated exponents and observations swallowed by
	// the running total. A true addend must survive. The next candidate
	// outside either limit must round to a different reading.
	rng := rand.New(rand.NewSource(7652))
	for i := 0; i < 4096; i++ {
		draw := func() float64 {
			return math.Float64frombits(1 + uint64(rng.Int63n(0x7fefffffffffffff)))
		}
		a, x := draw(), draw()
		b := a + x
		if math.IsInf(b, 1) {
			continue
		}
		lo, hi := oneAddition(a, b)
		if lo > x || hi < x || lo < 0 || math.IsInf(hi, 1) {
			t.Fatal("lost addend", a, x, b, lo, hi)
		}
		if lo > 0 && a+math.Nextafter(lo, 0) == b || a+math.Nextafter(hi, math.Inf(1)) == b {
			t.Fatal("lost neighboring addend", a, x, b, lo, hi)
		}
	}
}
func TestTieConvention(t *testing.T) {
	a := Snapshot{Count: 1, Sum: 1}
	cut := math.Nextafter(1, 2)
	b := Snapshot{Count: 2, Sum: math.Nextafter(2, 3)}
	if a.Sum+cut != 2 || a.Sum+math.Nextafter(cut, 2) != b.Sum {
		t.Fatal("expected a midpoint and the following duration")
	}
	// Ties to even force a miss here. The library permits either tie.
	if r, e := b.Since(a, cut, Binary64); e != nil || r != (Range{0, 1, 1}) {
		t.Fatal(r, e)
	}
}
func TestTwoCloseAdditions(t *testing.T) {
	const cut = .005
	a := Snapshot{Count: 100_000_000, Sum: 1_000_000}
	b := a
	observe(&b, .005000000004656613)
	observe(&b, .005000000121071935)
	if b.Sum != 1000000.0100000001 {
		t.Fatal("wrong fixture", b.Sum)
	}
	r, e := b.Since(a, cut, Binary64)
	if e != nil || r != (Range{0, 1, 2}) {
		t.Fatal("two additions", r, e)
	}
	// One success is also possible. The same reading can hide the split.
	c := a
	observe(&c, cut)
	observe(&c, .005000000121071935)
	if c.Sum != b.Sum {
		t.Fatal("wanted the same reading", c.Sum)
	}
}
