package bucketbracket

import (
	"errors"
	"fmt"
)

// History shows what is gained by retaining intermediate scrapes. Net
// uses the endpoints, Segments pools the adjacent disjoint differences.
// Range is their intersection. The bounds can be conservative because
// a real-valued population need not realize a sequence of rounded sums.
type History struct {
	Range          Range `json:"range"`
	Net            Range `json:"net"`
	Segments       Range `json:"segments"`
	Intervals      int   `json:"intervals"`
	EmptyIntervals int   `json:"empty_intervals"`
}

// Window bounds the events after the first snapshot, through the last.
// Input must be ordered, same-process and reset-free. No extrapolation
// to a wall-clock window or compensation for missing scrapes is performed.
func Window(samples []Snapshot, cut float64, mode Mode) (History, error) {
	out := History{Intervals: len(samples) - 1}
	net, e := eachWindow(samples, mode, func(d measured) error {
		block, e := d.at(cut)
		if e != nil {
			return e
		}
		if block.Count == 0 {
			out.EmptyIntervals++
		}
		out.Segments, e = out.Segments.Add(block)
		return e
	})
	if e != nil {
		return History{}, e
	}
	if out.Net, e = net.at(cut); e != nil {
		return History{}, e
	}
	out.Range = Range{max(out.Net.Min, out.Segments.Min), min(out.Net.Max, out.Segments.Max), net.Count}
	if !out.Range.valid() {
		return History{}, incompatible
	}
	return out, nil
}

func eachWindow(samples []Snapshot, mode Mode, visit func(measured) error) (measured, error) {
	if len(samples) < 2 {
		return measured{}, errors.New("need at least two snapshots")
	}
	first, e := samples[0].prepare(mode)
	if e != nil {
		return measured{}, fmt.Errorf("initial snapshot: %w", e)
	}
	prev := first
	for i := 1; i < len(samples); i++ {
		next, e := samples[i].prepare(mode)
		if e != nil {
			return measured{}, fmt.Errorf("snapshot %d: %w", i, e)
		}
		d, e := next.since(prev)
		if e == nil {
			e = visit(d)
		}
		if e != nil {
			return measured{}, fmt.Errorf("interval %d: %w", i, e)
		}
		prev = next
	}
	return prev.since(first)
}
