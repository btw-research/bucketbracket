package bucketbracket_test

import (
	"fmt"
	"log"
	"math/big"

	bb "github.com/btw-research/bucketbracket"
)

func ExampleSnapshot_At() {
	// Did both requests finish within one second?
	h := bb.Snapshot{Count: 2, Sum: 1.5}
	r, e := h.At(1, bb.Binary64)
	if e != nil {
		log.Fatal(e)
	}
	decision, e := r.AtLeast(1, 1)
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println(r.Min, r.Max, r.Count, decision)
	// Output: 1 2 2 unknown
}

func ExampleWindow() {
	h, e := bb.Window([]bb.Snapshot{{}, {Count: 1, Sum: .25}, {Count: 2, Sum: 1.5}}, 1, bb.Binary64)
	if e != nil {
		log.Fatal(e)
	}
	fmt.Println(h.Net, h.Range)
	// Output: {1 2 2} {1 1 2}
}
func ExampleSnapshot_QuantileWithTotal() {
	// Two of five durations were at most 2 ms. All five were at most 9 ms.
	h := bb.Snapshot{Count: 5, Boundaries: []float64{2, 9}, Cumulative: []uint64{2, 5}}
	total := big.NewRat(29, 1)
	median, err := h.QuantileWithTotal(1, 2, total, total)
	if err != nil {
		log.Fatal(err)
	}
	count, err := h.WithTotal(8, total, total)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(median.Rank, median.Lower.RatString(), median.Upper.RatString())
	fmt.Println(count.Min, count.Max)
	// Output:
	// 3 7 9
	// 2 4
}

func ExampleWindow_segments() {
	// Cumulative total count, count at or below 2 ms, and sum in ms.
	sample := func(n, quick uint64, sum float64) bb.Snapshot {
		return bb.Snapshot{Count: n, Boundaries: []float64{2}, Cumulative: []uint64{quick}, Sum: sum}
	}
	h, err := bb.Window([]bb.Snapshot{sample(0, 0, 0), sample(3, 0, 8.5), sample(4, 1, 10)}, 5, bb.Binary64)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(h.Net, h.Segments, h.Range)
	// Output: {3 4 4} {4 4 4} {4 4 4}
}
