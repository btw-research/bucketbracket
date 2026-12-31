// Check an independent measurement against a frequency table.
package main

import (
	"fmt"
	"log"
	"math/big"

	bb "github.com/btw-research/bucketbracket"
)

func main() {
	// Of four nonnegative durations in ms, one is at most 3 and all are at most 7.
	h := bb.Snapshot{Boundaries: []float64{3, 7}, Cumulative: []uint64{1, 4}, Count: 4}
	r, err := h.PossibleTotal()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Lower limit in ms:", r.Lower.RatString(), "open:", r.LowerOpen)
	if r.Upper != nil {
		fmt.Println("Maximum in ms:", r.Upper.RatString())
	}
	for _, end := range []int64{9, 10} {
		count, err := h.WithTotal(4, big.NewRat(8, 1), big.NewRat(end, 1))
		if err != nil {
			fmt.Printf("Total 8 to %d ms: %v\n", end, err)
			continue
		}
		fmt.Printf("Total 8 to %d ms: %d to %d within 4 ms\n", end, count.Min, count.Max)
	}
}
