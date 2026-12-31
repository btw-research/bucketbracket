# Use BucketBracket in another project

The caller needs to decide whether recorded latencies met a deadline that the histogram did not count directly. A smooth interpolation can assign the wrong side of a threshold to thousands of requests. Return a range, its assumptions and the decision it supports. When the bounds disagree, keep the result open and explain which measurement would help.

## Choose an input

- [One snapshot](examples/ambiguous.jsonl) gives the cumulative counts of a population. Check units and population first. Preserve the exact integers, nonnegative values and inclusive upper edges. A count at the requested edge answers the question directly.
- [A history](examples/window.json) gives raw cumulative counters from a single lifetime per label set. Use [these rules](METHOD.md#counter-histories) for multiple readings. Never treat rates as observations. Refuse a window across an unexplained reset or a sum from a different population.
- [Several disjoint sources](APPLICATIONS.md#combine-disjoint-sources) can share one threshold. Require the same grid for the pool interface. Check that labels correspond to disjoint requests. Use a common unit even if upstream names differ.
- [A rank query](APPLICATIONS.md#bound-a-percentile) asks for an observation in sorted order. A bound on the value may be open. Use a count query for a decision on equality at a deadline. For a verified total interval, pass the same two rational endpoints to `Snapshot.QuantileWithTotal` and `Snapshot.WithTotal`. Recheck the [five-request median](example_test.go) by maximizing the time available to the four other observations.

## Run a small case

From the repository root with Go 1.22 or newer, run the following. No third-party Go modules are needed. Building writes the executable and uses Go's build cache.

```sh
go build -o ./bucketbracket ./cmd/bucketbracket
./bucketbracket -at 1 -goal 1 -sum binary64 -examples < examples/ambiguous.jsonl
```

In [the input](examples/ambiguous.jsonl), `"+Inf"` includes both requests. There are no finite edges. The sum is 1.5 seconds. [The command](cmd/bucketbracket/main.go) parses the goal as an exact fraction. For a target of at least *k* out of *n* observations, use `-goal k/n` with the actual integers, for example `-goal 3/4`. [The snapshot](snapshot.go) bounds the total under the chosen [binary64 contract](METHOD.md#rounded-totals). [The solver](bound.go) splits at one second and returns `min=1` and `max=2`. [The verdict](range.go) is `unknown` out of two. Check each example by adding the rational values multiplied by their counts. The [witness code](witness.go) constructs possible populations, which can differ from the actual events.

**Change the input.** Try three requests totaling 2.5 seconds. Keep the deadline at one second and ask about two thirds.

```sh
printf '%s\n' '{"bounds":["+Inf"],"cumulative":[3],"count":3,"sum_text":"2.5"}' |
  ./bucketbracket -at 1 -goal 2/3 -sum binary64 -examples
```

Expect 1–3 and `unknown`. Three late requests need more than three seconds. The triples (0, 1.25, 1.25) and (0.5, 1, 1) reach both ends. With the default counts-only setting even zero successes are possible. A deadline of 1.25 seconds raises a subtle issue. An exact total of 2.5 precludes two misses, but the rounding allowance includes slightly higher totals. Decide whether you have independent evidence for exactness before narrowing the interval.

**Check the endpoints by hand.** Subtract cumulative counts to find how many observations occupy each bin. Assign all of them, including those on time. For each proposed miss, charge at least the larger of its bin's lower edge and the deadline. Every remaining observation still has its own bin minimum. If even one minimum excludes equality, the total must exceed the sum of those minima. Check the upper edges too. Recount every bucket for any population you propose. In a history, rebuild each prefix, then count only the events after the baseline. Use a direct comparison on each event, including any ties. Here is a check independent of the Go solver for the two examples above.

```sh
python3 -BS - <<'PY'
for times, expected in [([0, 1.25, 1.25], 1), ([0.5, 1, 1], 3)]:
    assert len(times) == 3 and min(times) >= 0 and sum(times) == 2.5
    assert sum(t <= 1 for t in times) == expected
    print(times, expected)
PY
```

These values are exactly representable. For other inputs, compare rational endpoints exactly or justify the allowed measurement error.

Use one running sum for a history. A falling sum or a changed sum with no new observations invalidates it. If the producer regroups earlier additions, use counts only. The CLI parses deadlines, measurements and bucket edges as binary64. Keep the original units. Integer milliseconds are convenient when the thresholds are exact integers in milliseconds.

For [a reported total](APPLICATIONS.md#check-a-reported-total), run `go run ./examples/totals`. The allowed sums exceed 9 ms and include 24 ms. Change the last cumulative count from 4 to 3 with `Count` still 4. One event now belongs to the unbounded tail. Check for a nil `Upper` before using the upper limit.

To check [two proposed counters at once](APPLICATIONS.md#check-a-batch-weight), run `go run ./examples/weighing`. Preserve all original counters and insert the proposals in sorted order. At 46 mg the two maxima conflict. At 44–46 mg verify the returned masses by hand. For a negative control raise the lower endpoint to 45 mg. No joint population fits. This test requires the same population and measurement unit throughout.

## Use the Go package

The [module](go.mod), exported package and tests share the root in Go's usual layout. The executable lives under [cmd/](cmd/bucketbracket/). [METHOD.md](METHOD.md) retains its established path so the original derivations stay reachable.

In the caller's Go module, pin `github.com/btw-research/bucketbracket` at the reviewed commit with `go get`. This requires network access or a populated module cache and can change `go.mod` and `go.sum`. The library needs no data files. The examples and experiments below use this repository's checkout.

**Offline caller.** From the checkout root, create a separate module with a local replacement. The script below takes the Go block directly from this guide and writes only to a temporary directory and the Go build cache.

```sh
root=$(pwd)
caller=$(mktemp -d)
(
  set -e
  cd "$caller"
  export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
  go mod init example.org/check
  go mod edit -require=github.com/btw-research/bucketbracket@v0.0.0
  go mod edit "-replace=github.com/btw-research/bucketbracket=$root"
  sed -n '/^```go$/,/^```$/p' "$root/AGENTS.md" | sed '1d;$d' > main.go
  go run .
)
```

```go
package main

import (
    "fmt"
    "log"
    "math/big"
    bb "github.com/btw-research/bucketbracket"
)

func main() {
    h := bb.Snapshot{Count: 3}
    total := big.NewRat(5, 2)
    r, err := h.WithTotal(1.25, total, total)
    if err != nil { log.Fatal(err) }
    verdict, err := r.AtLeast(2, 3)
    if err != nil { log.Fatal(err) }
    fmt.Println(r.Min, r.Max, r.Count, verdict)
}
```

This caller supplies exact evidence of a 2.5-second total and prints `2 3 3 pass`. Two durations of 0.25 and one of 2 give two successes, and (0.5, 1, 1) gives three. In Go omit the final infinite bucket and set `Count` separately. For the CLI include it. A total of six with two zeros and four observations at or below 10 gives `Boundaries: []float64{0, 10}, Cumulative: []uint64{2, 4}, Count: 6`. The last two durations exceed 10. A call to `AtLeast(3, 4)` asks for three quarters of the population. See the [compiled examples](example_test.go). Handle every error before using the result. `empty` means no observations.

## Read a raw matrix

Run `./bucketbracket -matrix duration_seconds -at 1 -goal 1 -sum binary64 < examples/window.json`. A count after 15 seconds has a cumulative sum of 0.25. At time 30 the total is 1.5 for two events. Starting each addition at the previous reading gives two segments, the first in time and the second late. Expect a range of 1–1 and `fail`. With just the first and last readings the range is 1–2.

For a [long history](examples/long-counter.json), start the replay at the earlier stored value. Count only the new additions. A newly rounded value can represent several durations. Run the [synthetic comparison](evidence/README.md#small-increments-after-a-long-history) before changing how `Since` treats the sum. Refuse that mode if the collector rebuilds totals at every scrape.

Use a saved instant-query matrix with a raw range selector for one classic histogram family. Include `_count`, matching `_bucket` series with `+Inf` if any buckets remain, and `_sum` when using sum mode. For every label group supply at least two strictly increasing times, aligned across the series used. The [parser](cmd/bucketbracket/matrix.go) treats 15 and 15.0 as the same time, even across series. A different decimal value fails the check. The first reading is the baseline. Inspect each source's coverage before pooling.

The command reads up to 64 MiB from standard input. Use trusted UTF-8 JSON with unique keys, exact field spellings and at most 32 levels of nesting. The [reader](cmd/bucketbracket/fields.go) rejects aliases such as `SUM_TEXT` that would otherwise overwrite `sum_text`. Metric labels have case-sensitive names and string values. The CLI tolerates unrelated metadata. Check that the producer supplied the fields you intended. Capture exit status and discard output on error. To test a contradiction, use the following.

```sh
printf '%s\n' '{"bounds":["1","+Inf"],"cumulative":[0,1],"count":1,"sum_text":"0.5"}' |
  ./bucketbracket -at 1 -sum binary64
```

Expect exit 2. The single duration would need to exceed one second while summing to half a second. Investigate units, resets and missing series before interpreting any verdict. Never alter the bounds to force an answer.

## Check a change

- After editing Go, run `go test -count=1 -v ./...` and `go vet ./...` from the root. [The small oracle](bound_test.go) checks 628,880 feasibility decisions and 105,823 examples. Rerun the CLI on the README examples after changing inputs, output or arithmetic. See [parser tests](cmd/bucketbracket/main_test.go) for timestamp and error cases.
- For ranks and pools include the [rank](rank_test.go) and [pool](pool_test.go) tests. They run in the same test suite. Use [the study instructions](evidence/README.md#run-the-checks) with Python 3.11 or newer to compare the hidden-counter tables and recount outcomes after changing [the checker](experiments/holdout.py). The study fits in memory on the included examples. The scripts use standard libraries and write to standard output. The full original telemetry is omitted.
- For model or proof changes, check the [derivation](METHOD.md), [Lean scope and rebuild](formal/README.md) and [audit](formal/Audit.lean). Expect 27 declarations with only standard axioms. The first Lean build downloads the toolchain, packages and mathlib cache. The proofs exclude the collector, Go implementation and measurements.
- For the [technical note](paper/main.pdf), run the command below **twice** inside `paper/` with pdfLaTeX, Latin Modern, Microtype, AMS, booktabs, TikZ and hyperref. It writes local build files and the PDF. Use a disposable checkout when comparing editions. Expect six pages.

```sh
pdflatex -no-shell-escape -interaction=nonstopmode -halt-on-error main.tex
```

Cite the exact revision with [CITATION.cff](CITATION.cff). See [NOTICE](NOTICE) and [LICENSE](LICENSE) for software, writing, measurements and commercial requests. Share only synthetic inputs in a public issue.
