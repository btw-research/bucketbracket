# BucketBracket

When a Prometheus histogram lacks a latency bucket, service engineers can still bound how many requests met their deadline.

## What's inside

- [Go library](snapshot.go) for counts, [percentiles](rank.go) and [windows](example_test.go).
- [Offline command](cmd/bucketbracket/main.go) for [JSON snapshots](examples/ambiguous.jsonl) or a [raw scrape history](examples/window.json). It ignores the sum by default.
- [Grafana data](examples/hidden.jsonl) and a [test](cmd/bucketbracket/main_test.go) that hides a known counter.
- [Method](METHOD.md) and [Lean proofs](formal/README.md) for the bounds under stated assumptions. The proofs exclude the Go code and collector.

## Did at least 90% of requests finish within 5 ms?

The first bucket says 8,438 of 8,448 requests finished within 10 ms. The 5 ms count is missing. To answer the question you need only show that at least 7,604 requests met the deadline.

The idea is to try both extremes. How many requests could run late before their combined time exceeds the recorded total? How many could finish on time before the total becomes too large to explain? If the extremes disagree on the verdict, the answer is `unknown`.

## Two requests

Two requests took a total of 1.5 seconds. Did **both** finish within one second?

| Possible durations | Total | Within one second |
|---|---:|---:|
| 0.75 s and 0.75 s | 1.5 s | 2 |
| 0.25 s and 1.25 s | 1.5 s | 1 |

## Quick start

Both rows produce the same [synthetic snapshot](examples/ambiguous.jsonl). Try it from this checkout with Go 1.22 or newer. The Go code uses only the standard library.

```sh
go run ./cmd/bucketbracket -at 1 -goal 1 -sum binary64 < examples/ambiguous.jsonl
```

```json
{"threshold":1,"goal":"1","sum_model":"binary64","range":{"min":1,"max":2,"count":2},"verdict":"unknown"}
```

**A rounded total gives an interval.** Change `sum_text` to `"1"`.
With an exact total of one second, both nonnegative durations must be
at most one. The CLI still reports 1 through 2. Its
[rounding allowance](METHOD.md#rounded-totals) admits real totals
slightly above one, and its bounds cover that whole interval.
An endpoint witness for this wider problem need not reproduce the
original floating-point addition. With independent evidence of an
exact total, use the same rational number for both endpoints in
[`Snapshot.WithTotal`](bound.go).

## Check a time window

Now keep [one intermediate reading](examples/window.json). After the first request the total was 0.25 seconds. The second took about 1.25 seconds, more than one second even allowing for rounding. **Exactly one passed.**

```sh
go build -o ./bucketbracket ./cmd/bucketbracket
./bucketbracket -at 1 -goal 1 -sum binary64 -matrix duration_seconds < examples/window.json
```

The verdict is `fail`. Compare `history.net` (one to two successes from the endpoints) with `history.segments` (one success from the two increments). The command intersects the two bounds.

## Use your own counters

**Start with counts.** Use nonnegative observations, inclusive upper boundaries and one unit throughout. `-at .005` means 5 ms for durations in seconds. `-goal` accepts a fraction such as `99/100` or a decimal. A lower bound meeting the goal gives `pass`. An upper bound below it gives `fail`. An inconclusive interval gives `unknown`, and zero events gives `empty`.

- **One snapshot per line.** Follow [this JSON format](examples/hidden.jsonl). Use increasing decimal strings in `bounds`, cumulative integer counts and a final `"+Inf"` matching `count`. The optional `sum_text` is a decimal string. Add `-examples` to see compatible populations at the count endpoints.
- **One history per label set.** Supply a saved Prometheus instant-query matrix from a raw range selector for one classic histogram family. Use `-matrix` with the family name. Include `_count`, matching `_bucket` series with `+Inf` if any buckets remain, and `_sum` for sum mode. Use at least two aligned scrapes per group. The window excludes the first reading and includes the last. Verify process continuity and rule out resets, rate conversions and resampling.
- **Several histories.** Add `-pool` only for disjoint events with a common bucket layout. Check the reported time coverage of each source. Distinct labels can still describe the same requests.
- **A percentile.** Replace `-at` with `-quantile -goal .99` to bound the observation at rank `ceil(.99 × count)`. An open bin can make an endpoint unattainable. Use `-at` to decide equality at a deadline.

## Go library

Import `github.com/btw-research/bucketbracket` as `bb`. In a Go [`Snapshot`](snapshot.go), omit the `+Inf` entry. `Count` includes every observation, even those above the last finite boundary. The [runnable examples](example_test.go) show how to check errors and read both results for the two requests.

| Question | Entry point |
|---|---|
| How many met a deadline? | `Snapshot.At`, then `Range.AtLeast` |
| Which populations give the two extremes? | `Snapshot.Explain`, or `Snapshot.Witness` with explicit total bounds |
| What changed between readings? | `Snapshot.Since` for two snapshots, `Window` for a full history |
| Where is the nearest rank? | `Snapshot.Quantile` or `WindowQuantile` |
| How do I reuse several disjoint histories? | [`Pool.AddWindow`](pool.go), then `Pool.At` or `Pool.Quantile` |

## Hide the 5 ms counter

A single public Grafana demo histogram recorded **8,429** requests within 5 ms. We removed that counter and asked whether at least 90% met the deadline. The [remaining input](examples/hidden.jsonl) contains only aggregate numbers and a short example name.

```sh
./bucketbracket -at .005 -goal .9 < examples/hidden.jsonl
./bucketbracket -at .005 -goal .9 -sum binary64 < examples/hidden.jsonl
go test ./cmd/bucketbracket -run '^TestHiddenCounter$' -v
```

| Information retained | Possible successes | Verdict |
|---|---:|---|
| Bucket counts and request count | 0–8,438 | `unknown` |
| Total duration and request count | 7,570–8,448 | `unknown` |
| All three | 7,621–8,438 | `pass` |

The [test](cmd/bucketbracket/main_test.go) removes all finite boundaries for the middle row. Why does the last row help? The other buckets show that the ten requests above 10 ms used more than 305 ms in total. That leaves less time for slow requests in the first bucket.

This is one selected example from a cumulative scrape. The two rows using the sum assume ordinary binary64 addition and lossless transport. A scrape alone cannot establish either condition. [Source, arithmetic and limits](METHOD.md#the-grafana-example)

## What the bounds mean

The [derivation](METHOD.md#feasibility-and-witnesses) assigns each request an interval. Splitting the bucket at the deadline gives a candidate count. The count is possible if the resulting intervals can accommodate the total, including any rounding allowance. Equality matters because late requests take **strictly more** than the deadline.

[Lean](formal/README.md) checks the interval criteria, rank inequalities and bounds on accumulated error under explicit hypotheses. It does not verify the parser, Go code, collector or its rounding behavior.

## Limits

These bounds concern the recorded events. They say nothing about future traffic. For a recurring deadline, record a bucket at that deadline.

For a matrix, use the **same spelling of each timestamp** in every
series used in the calculation. The [reader](cmd/bucketbracket/matrix.go)
checks increasing times numerically in `_count`, then compares number
tokens across series. It rejects `15` paired with `15.0` in a bucket.
It checks `_sum` timestamps only with `-sum binary64`.
Separate histograms cannot tell which events belong to the same request.

**Enable `-sum binary64` only with evidence** that the producer accumulated those same binary64 observations from zero with ordinary binary64 rounding, without overflow, rescaling or lossy storage. For a different justified total interval use [`Snapshot.WithTotal`](bound.go) in Go. See [worked Go examples](example_test.go) and the [measurement contract](METHOD.md).

The CLI reads up to 64 MiB of trusted JSON with unique object keys from standard input. A rejected input exits with status 2. For example, this histogram says its only request took more than one second, yet reports a total of half a second.

```sh
printf '%s\n' '{"bounds":["1","+Inf"],"cumulative":[0,1],"count":1,"sum_text":"0.5"}' |
  ./bucketbracket -at 1 -sum binary64
```

```text
bucketbracket: row 1: sum and histogram are incompatible
```

## Reproduce the checks

Run from the repository root with Go 1.22 or later. See the [agent guide](AGENTS.md) for the expected results and a changed input.

```sh
go test ./...
go vet ./...
```

The [small-case tests](bound_test.go) enumerate possible success counts and check the populations returned by the library. [Rank tests](rank_test.go) compare against sorted observations. [Rebuild the proofs](formal/README.md#rebuild) separately.

## Credit and reuse

Nick Oak directed the research. OpenAI Codex assisted with the mathematics, formalization, implementation, tests and writing. [Citation](CITATION.cff) · [Prior work](METHOD.md#prior-work)

Code is source-available under [PolyForm Noncommercial 1.0.0](LICENSE). Original writing and figures are [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). See [NOTICE](NOTICE) for scope. Use [public Issues](https://github.com/btw-research/bucketbracket/issues) to report a problem or request commercial software terms. Keep private data out of issues.
