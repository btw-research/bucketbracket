package bucketbracket

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

func TestPool(t *testing.T) {
	rng := rand.New(rand.NewSource(5243))
	var values []float64
	var pooled Pool
	var intervals []Range
	for i := 0; i < 100; i++ {
		bounds := []float64{.2, .5, 1}
		s := Snapshot{Boundaries: bounds, Cumulative: make([]uint64, 3)}
		seq := []Snapshot{s}
		mode := CountsOnly
		if i%3 != 0 {
			mode = Binary64
		}
		for n := 1 + rng.Intn(4); n > 0; n-- {
			s.Cumulative = append([]uint64(nil), s.Cumulative...)
			for k := 0; k < 5; k++ {
				x := rng.Float64() * 2
				observe(&s, x)
				values = append(values, x)
			}
			seq = append(seq, s)
		}
		var ref Range
		var err error
		if i%2 == 0 {
			err = pooled.AddWindow(seq, mode)
			h, e := Window(seq, .35, mode)
			if e != nil {
				t.Fatal(e)
			}
			ref = h.Range
		} else {
			err = pooled.Add(s, mode)
			ref, _ = s.At(.35, mode)
		}
		if err != nil {
			t.Fatal(err)
		}
		intervals = append(intervals, ref)
		// Reusing storage must not affect the pool.
		bounds[0] = math.NaN()
		for j := range seq {
			seq[j].Cumulative[2] = math.MaxUint64
		}
	}
	sort.Float64s(values)
	for k := uint64(1); k <= 100; k++ {
		q, e := pooled.Quantile(k, 100)
		if e != nil {
			t.Fatal(e)
		}
		l, h := q.Float64()
		x := values[(int(k)*len(values)+99)/100-1]
		if l > x || h < x {
			t.Fatal(k, l, h, x)
		}
	}
	var desired Range
	for _, r := range intervals {
		desired, _ = desired.Add(r)
	}
	got, e := pooled.At(.35)
	if e != nil || got != desired || got.Count != pooled.Count() {
		t.Fatal(got, desired, e)
	}
	if e := pooled.Add(Snapshot{Count: 1}, CountsOnly); e == nil {
		t.Fatal("mixed layouts")
	}
	if e := pooled.AddWindow([]Snapshot{{Count: 1}, {}}, CountsOnly); e == nil {
		t.Fatal("decrease")
	}
	if e := pooled.Add(Snapshot{Sum: 1}, Binary64); e == nil {
		t.Fatal("bad addition")
	}
	if _, e := pooled.At(math.NaN()); e == nil {
		t.Fatal("bad cutoff")
	}
	if got, e := pooled.At(.35); e != nil || got != desired {
		t.Fatal("partial update", got)
	}
}

func TestPoolLimits(t *testing.T) {
	var p Pool
	if _, e := p.Quantile(99, 100); e != nil {
		t.Fatal(e)
	}
	if e := p.Add(Snapshot{}, Binary64); e != nil {
		t.Fatal(e)
	}
	if e := p.Add(Snapshot{Count: math.MaxUint64}, CountsOnly); e != nil {
		t.Fatal(e)
	}
	if e := p.Add(Snapshot{Count: 1}, CountsOnly); e == nil {
		t.Fatal("overflow")
	}
	q, e := p.Quantile(1, 1)
	if e != nil || q.Upper != nil || q.Lower.Sign() != 0 {
		t.Fatal(q, e)
	}
}
