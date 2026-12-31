// Check whether two proposed counters fit the same weighing.
package main

import (
	"fmt"
	"log"
	"math/big"

	bb "github.com/btw-research/bucketbracket"
)

func main() {
	// Five pieces, each at most 10 mg. No finer bins survived.
	group := bb.Snapshot{Boundaries: []float64{10}, Cumulative: []uint64{5}, Count: 5}
	total := big.NewRat(46, 1)
	for _, cut := range []float64{8, 9} {
		r, err := group.WithTotal(cut, total, total)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("At most %.0f mg: %d to %d pieces\n", cut, r.Min, r.Max)
	}

	// Try both maxima together by inserting both proposed counters.
	both := bb.Snapshot{
		Boundaries: []float64{8, 9, 10},
		Cumulative: []uint64{2, 4, 5},
		Count:      5,
	}
	if _, err := both.WithTotal(8, total, total); err != nil {
		fmt.Println("Both maxima at 46 mg:", err)
	} else {
		log.Fatal("the proposed counters cannot sum to 46 mg")
	}

	// With a wider calibration interval, exhibit a feasible population.
	pieces, err := both.Witness(8, big.NewRat(44, 1), total, 2)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("Both proposed counts at 44 to 46 mg:")
	for _, group := range pieces {
		fmt.Printf(" %d x %s mg", group.Count, group.Value.RatString())
	}
	fmt.Println()
}
