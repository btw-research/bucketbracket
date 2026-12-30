package bucketbracket

import (
	"math"
	"math/big"
	"math/bits"
)

// Internal exact fractions. All denominators are positive and every
// operation leaves its operands alone. No gcd is needed for comparisons
// or floors. Only the exported endpoints require canonical form.
//
// Arithmetic here has bounded depth. Sums over arbitrarily many bins
// go through binarySum, never a chain of denominator products.
type fraction struct{ n, d big.Int }

func fromRat(q *big.Rat) *fraction {
	if q == nil {
		return nil
	}
	z := new(fraction)
	z.n.Set(q.Num())
	z.d.Set(q.Denom())
	return z
}

func (z *fraction) rat() *big.Rat {
	if z == nil {
		return nil
	}
	return new(big.Rat).SetFrac(&z.n, &z.d)
}

func (z *fraction) sign() int { return z.n.Sign() }
func (z *fraction) cmp(y *fraction) int {
	if z == y {
		return 0
	}
	if z.n.Sign() != y.n.Sign() {
		return z.n.Sign() - y.n.Sign()
	}
	if z.d.Cmp(&y.d) == 0 {
		return z.n.Cmp(&y.n)
	}
	var a, b big.Int
	a.Mul(&z.n, &y.d)
	b.Mul(&y.n, &z.d)
	return a.Cmp(&b)
}

func product(x, y *fraction) *fraction {
	z := new(fraction)
	z.n.Mul(&x.n, &y.n)
	z.d.Mul(&x.d, &y.d)
	return z
}

func minus(x, y *fraction) *fraction {
	z := new(fraction)
	if x.d.Cmp(&y.d) == 0 {
		z.d.Set(&x.d)
		z.n.Sub(&x.n, &y.n)
	} else {
		var v big.Int
		v.Mul(&y.n, &x.d)
		z.n.Mul(&x.n, &y.d).Sub(&z.n, &v)
		z.d.Mul(&x.d, &y.d)
	}
	return z
}

func fractionOf(n, d uint64) *fraction {
	z := new(fraction)
	z.n.SetUint64(n)
	z.d.SetUint64(d)
	return z
}

// A finite nonnegative binary64 value is exactly mantissa * 2^exponent.
// Strip powers of two to keep common values such as 1 and .5 small.
func parts(x float64) (uint64, int) {
	b := math.Float64bits(x)
	m := b & ((1 << 52) - 1)
	e := int((b >> 52) & 2047)
	if e == 0 {
		if m == 0 {
			return 0, 0
		}
		e = 1
	} else {
		m |= 1 << 52
	}
	shift := bits.TrailingZeros64(m)
	return m >> shift, e - 1075 + shift
}

type binarySum struct {
	mantissa big.Int
	exp      int
}

func (s *binarySum) add(x float64, n uint64) {
	m, e := parts(x)
	if m == 0 || n == 0 {
		return
	}
	var v, count big.Int
	v.SetUint64(m)
	if n > 1 {
		v.Mul(&v, count.SetUint64(n))
	}
	switch {
	case s.mantissa.Sign() == 0:
		s.exp = e
	case e < s.exp:
		s.mantissa.Lsh(&s.mantissa, uint(s.exp-e))
		s.exp = e
	case e > s.exp:
		v.Lsh(&v, uint(e-s.exp))
	}
	s.mantissa.Add(&s.mantissa, &v)
}

func (s *binarySum) finish() *fraction {
	z := new(fraction)
	z.d.SetUint64(1)
	if s.exp < 0 {
		z.d.Lsh(&z.d, uint(-s.exp))
		z.n.Set(&s.mantissa)
	} else {
		z.n.Lsh(&s.mantissa, uint(s.exp))
	}
	return z
}

func binary(x float64) *fraction {
	var v binarySum
	v.add(x, 1)
	return v.finish()
}

// Shift anchor by +/- step / count. A missing anchor means zero.
// This is the only affine expression needed by the rank selector.
func shift(anchor, step *fraction, count uint64, down bool) *fraction {
	z := new(fraction)
	z.d.SetUint64(count)
	z.d.Mul(&z.d, &step.d)
	if anchor == nil {
		z.n.Set(&step.n)
		if down {
			z.n.Neg(&z.n)
		}
		return z
	}
	var term big.Int
	z.n.Mul(&anchor.n, &z.d)
	z.d.Mul(&z.d, &anchor.d)
	term.Mul(&step.n, &anchor.d)
	if down {
		z.n.Sub(&z.n, &term)
	} else {
		z.n.Add(&z.n, &term)
	}
	return z
}
