// Command bucketbracket reads a single raw matrix response or a series of
// classic histogram snapshots, and writes JSON decisions only on success.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"

	bb "github.com/btw-research/bucketbracket"
)

type options struct {
	cut      float64
	mode     bb.Mode
	sum      string
	p, q     uint64
	goal     string
	examples bool
	quantile bool
	pool     bool
}

type result struct {
	Cut      *float64          `json:"threshold,omitempty"`
	Rank     *rankReport       `json:"quantile,omitempty"`
	Goal     string            `json:"goal"`
	Model    string            `json:"sum_model"`
	Range    *bb.Range         `json:"range,omitempty"`
	Verdict  bb.Verdict        `json:"verdict,omitempty"`
	ID       string            `json:"id,omitempty"`
	Metric   string            `json:"metric,omitempty"`
	Labels   map[string]string `json:"labels,omitempty"`
	Start    json.Number       `json:"after,omitempty"`
	End      json.Number       `json:"through,omitempty"`
	Sources  []coverage        `json:"sources,omitempty"`
	History  *bb.History       `json:"history,omitempty"`
	Examples [][]bb.Atom       `json:"examples,omitempty"`
}

func (o options) decide(r bb.Range) (result, error) {
	v, e := r.AtLeast(o.p, o.q)
	return result{Cut: &o.cut, Goal: o.goal, Model: o.sum, Range: &r, Verdict: v}, e
}

func start(args []string, input io.Reader, out, usage io.Writer) error {
	fs := flag.NewFlagSet("bucketbracket", flag.ContinueOnError)
	fs.SetOutput(usage)
	var o options
	threshold := fs.String("at", "", "upper inclusive cutoff in the observation unit")
	fs.StringVar(&o.goal, "goal", "99/100", "exact fraction of observations required, e.g. 0.999")
	fs.StringVar(&o.sum, "sum", "ignore", "ignore or binary64 (verified nonnegative addition and lossless storage)")
	fs.BoolVar(&o.quantile, "quantile", false, "bound nearest-rank latency for the goal instead of evaluating -at")
	fs.BoolVar(&o.examples, "examples", false, "show compatible endpoint populations for JSON lines")
	fs.BoolVar(&o.pool, "pool", false, "combine all disjoint matrix groups as one population")
	matrix := fs.String("matrix", "", "metric family in a raw Prometheus matrix, one window per label set")
	if e := fs.Parse(args); e != nil {
		return e
	}
	if fs.NArg() != 0 {
		return errors.New("read from standard input, no positional arguments")
	}
	var err error
	if o.quantile {
		if *threshold != "" || o.examples {
			return errors.New("-quantile is incompatible with -at and -examples")
		}
	} else {
		o.cut, err = decimal(*threshold)
		if err != nil {
			return fmt.Errorf("provide -at or -quantile: %w", err)
		}
	}
	goal, e := parseGoal(o.goal)
	if e != nil {
		return e
	}
	o.p, o.q = goal.Num().Uint64(), goal.Denom().Uint64()
	o.goal = goal.RatString()
	if o.quantile && o.p == 0 {
		return errors.New("-quantile requires positive goal")
	}
	switch o.sum {
	case "binary64":
		o.mode = bb.Binary64
	case "ignore":
		o.mode = bb.CountsOnly
	default:
		return errors.New("-sum must be ignore or binary64")
	}
	if *matrix != "" && o.examples {
		return errors.New("-examples only applies to a single snapshot per row")
	}
	if o.pool && *matrix == "" {
		return errors.New("-pool requires -matrix")
	}
	const limit = 64 << 20
	raw, e := io.ReadAll(io.LimitReader(input, limit+1))
	if e != nil {
		return e
	}
	if len(raw) > limit {
		return errors.New("input exceeds 64 MiB")
	}
	var buffer bytes.Buffer
	enc := json.NewEncoder(&buffer)
	if *matrix != "" {
		err = o.readMatrix(enc, *matrix, raw)
	} else {
		err = o.readSnapshots(enc, raw)
	}
	if err != nil {
		return err
	}
	_, err = buffer.WriteTo(out)
	return err
}

func parseGoal(s string) (*big.Rat, error) {
	bad := errors.New("-goal needs a decimal or p/q in [0,1] with uint64 numerator and denominator")
	if len(s) > 44 || !goalForm.MatchString(s) {
		return nil, bad
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok || r.Sign() < 0 || r.Cmp(big.NewRat(1, 1)) > 0 || !r.Num().IsUint64() || !r.Denom().IsUint64() {
		return nil, bad
	}
	return r, nil
}

func main() {
	if e := start(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "bucketbracket:", e)
		os.Exit(2)
	}
}

type rankReport struct {
	Rank       uint64   `json:"rank"`
	Count      uint64   `json:"count"`
	Lower      *float64 `json:"lower"`
	Upper      *float64 `json:"upper"`
	ExactLower *big.Rat `json:"exact_lower"`
	ExactUpper *big.Rat `json:"exact_upper"`
}

func (o options) quantiles(r bb.Quantile, e error) (result, error) {
	if e != nil {
		return result{}, e
	}
	rank := &rankReport{Rank: r.Rank, Count: r.Count, ExactLower: r.Lower, ExactUpper: r.Upper}
	if r.Count > 0 {
		lo, hi := r.Float64()
		rank.Lower = &lo
		if !math.IsInf(hi, 1) {
			rank.Upper = &hi
		}
	}
	return result{Goal: o.goal, Model: o.sum, Rank: rank}, nil
}
