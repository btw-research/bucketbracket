package bucketbracket_test

import (
	"fmt"
	"log"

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
