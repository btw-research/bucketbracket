package bucketbracket

import (
	"math"
	"math/big"
	"math/rand"
	"testing"
)

// This reference normalizes every operation independently using math/big.
func TestFractions(t *testing.T) {
	rng := rand.New(rand.NewSource(64797))
	values := []float64{0, math.Copysign(0, -1), 1, .1, .125, math.SmallestNonzeroFloat64, math.MaxFloat64, math.Float64frombits(1 << 52), math.Float64frombits((1 << 52) - 1)}
	for i := 0; i < 2500; i++ {
		x := math.Float64frombits(rng.Uint64() & ((1 << 63) - 1))
		if !math.IsInf(x, 1) && !math.IsNaN(x) {
			values = append(values, x)
		}
	}
	var sum binarySum
	aggregate := new(big.Rat)
	for i, x := range values {
		y := values[rng.Intn(len(values))]
		n := rng.Uint64() | 1
		a, b := binary(x), binary(y)
		r, s := exact(x), exact(y)
		equal := func(got *fraction, want *big.Rat) {
			if got.rat().Cmp(want) != 0 {
				t.Fatal(i, x, y, n, got.rat(), want)
			}
		}
		equal(a, r)
		equal(product(a, b), new(big.Rat).Mul(r, s))
		equal(minus(a, b), difference(r, s))
		equal(fromRat(r), r)
		v := new(big.Rat).Quo(s, events(n))
		equal(shift(a, b, n, false), new(big.Rat).Add(r, v))
		equal(shift(a, b, n, true), difference(r, v))
		equal(shift(nil, b, n, true), new(big.Rat).Neg(v))
		if a.cmp(b) < 0 != (r.Cmp(s) < 0) || a.cmp(b) > 0 != (r.Cmp(s) > 0) {
			t.Fatal(i)
		}
		sum.add(x, n)
		aggregate.Add(aggregate, times(r, n))
		equal(sum.finish(), aggregate)
	}
	t.Log(len(values), "normalized scalar and accumulated comparisons")
}

func TestWideTotals(t *testing.T) {
	for _, k := range []uint64{0, 1, 105872, limit - 1} {
		s := Snapshot{Count: k, Sum: math.SmallestNonzeroFloat64}
		a, b, e := s.envelope()
		if e != nil {
			t.Fatal(e)
		}
		numerator := limit
		if k > 1 {
			numerator -= k - 1
		}
		v := big.NewRat(int64(numerator), int64(limit))
		if a.rat().Cmp(new(big.Rat).Mul(exact(s.Sum), v)) != 0 || b.rat().Cmp(new(big.Rat).Quo(exact(s.Sum), v)) != 0 {
			t.Fatal(k)
		}
	}
	h := Snapshot{Boundaries: []float64{1, 7}, Cumulative: []uint64{60, 93}, Count: 100}
	lo := big.NewRat(1493, 7)
	hi := big.NewRat(640, 3)
	r, e := h.WithTotal(4, lo, hi)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range []uint64{r.Min, r.Max} {
		a, e := h.Witness(4, lo, hi, x)
		if e != nil {
			t.Fatal(e)
		}
		validate(t, h, 4, lo, hi, x, a)
	}
}
