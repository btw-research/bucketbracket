# BucketBracket

**Check a latency goal when a Prometheus histogram is missing the bucket you need.** This offline Go library and command give service engineers bounds on how many requests finished on time. These are group results. The counters cannot tell you which requests they were, their order or what caused a delay. For a comparison such as cache hits versus misses, the recorder must already have separated those groups.

## Why this exists

Your service recorded how many requests finished within 10 ms. Now you need to know whether 90% finished within **5 ms**. The individual times are gone. A cumulative bucket tells you how many requests finished by its upper edge, leaving the distribution inside it open.

In [one Grafana snapshot](METHOD.md#the-grafana-example), spreading the requests evenly across the first bucket suggests that just **4,219** met the new deadline. Yet the other counters and total duration together force **at least 7,621**. That clears the goal of 7,604. The hidden counter actually read 8,429.

[Across 13,416 questions](evidence/README.md), interpolation gave 1,083 wrong decisions. The sum and count alone settled 664 of those. Combining them with all the buckets settled 13 more across just seven of the 284 demo histograms. In all 677 cases interpolation said the service failed when it had passed. The bounds left both false passes open. On a [separate simulator](evidence/summary.txt) the bounds settled **none** of the 96 interpolation errors. These are checks on recorded traffic under explicit [sum assumptions](METHOD.md#rounded-totals). Start with just the counts if you cannot verify the sum.

## What's inside

- The [Go library](snapshot.go) bounds counts and [percentiles](rank.go). The [command](cmd/bucketbracket/main.go) reads a [snapshot](examples/hidden.jsonl) or a [scrape history](examples/window.json) from standard input.
- [Applications](APPLICATIONS.md) cover deadlines, missing counters, nearest ranks and pooling. The [examples](example_test.go) show the Go calls. [Check which totals fit](APPLICATIONS.md#check-a-reported-total) before combining measurements. The same calculation works on other grouped, nonnegative measurements. Try [weighing a batch](APPLICATIONS.md#check-a-batch-weight) with an uncertain total.
- The [experiment](experiments/holdout.py) hides a counter and checks the answer against it. [Per-cut results](evidence/decisions.csv) let you recount every verdict. [Five complete inputs](examples/complete.jsonl) let you rerun the calculation on 14 cuts. The original demo telemetry is omitted.
- The [technical note](paper/main.pdf) derives the bounds and compares alternatives. [Lean proofs](formal/README.md) check the interval model and conditional error bounds. The Go program and collector have separate checks and assumptions.

## How it works

A request that missed 5 ms used **more than 5 ms** of the recorded time. There is only so much time to go around. In the example, 8,438 of 8,448 requests took at most 10 ms. The ten slower requests used more than 305 ms between them, as the [other buckets show](METHOD.md#the-grafana-example).

That leaves less than 4,088 ms for the first bucket. At most 817 of those requests could have taken more than 5 ms. Subtract 817 from 8,438 to get 7,621. The same reasoning in the other direction asks how many requests could finish quickly while still accounting for the total.

## Quick start

Two requests took a total of 1.5 seconds. Did **both** finish within one second? Here are two explanations of the same counters.

| Possible durations | Total | Within one second |
|---|---:|---:|
| 0.75 s and 0.75 s | 1.5 s | 2 |
| 0.25 s and 1.25 s | 1.5 s | 1 |

Use Go 1.22 or newer at the repository root. The Go code uses only the standard library. Here we know how the [synthetic total](examples/ambiguous.jsonl) was recorded, so we can use `-sum binary64`. It allows for rounding in ordinary double-precision addition.

```sh
go run ./cmd/bucketbracket -at 1 -goal 1 -sum binary64 < examples/ambiguous.jsonl
```

```json
{"threshold":1,"goal":"1","sum_model":"binary64","range":{"min":1,"max":2,"count":2},"verdict":"unknown"}
```

The cutoff includes equality. The command reads durations and deadlines as binary64. For example, `-at 0.99999999999999999` rounds to 1. Give `-goal` the fraction of requests that must qualify. For example, use `3/4` for at least three of four. Here `1` means every request. One or two succeeded. The range straddles the goal and the verdict is `unknown`. Try `-goal 1/2` instead. Even the lower bound meets it, so the answer becomes `pass`. To see populations at the extremes, add `-examples`.

## Work out the range before you run it

**Try zero first.** Four requests took at most 10 ms each and exactly 17 ms together. How many finished within 4 ms? Giving each one the mean, 4.25 ms, makes **every request late**. Could all four be on time? Their total would be at most 16 ms. Three can pass with times of 4, 4, 4 and 5 ms.

| On time | Smallest total or strict lower limit in ms | Largest total in ms | Does 17 fit? |
|---:|---:|---:|---|
| 0 | More than 16 | 40 | Yes |
| 1 | More than 12 | 34 | Yes |
| 2 | More than 8 | 28 | Yes |
| 3 | More than 4 | 22 | Yes |
| 4 | 0 | 16 | No |

**Build the table.** Each miss costs more than 4 ms and at most 10 ms. Each hit costs from 0 to 4 ms. Add the lower limits and then the upper limits for each proposed count. If a measurement gives a range of totals, any overlap suffices. Exclude each open endpoint. This [test](bound_test.go) checks the whole table.

Before you accept a range, write down **one list of times for each end**. Check the sum and every counter against each list. To rule out the next count on either side, try to spend as little time as possible on the misses and as much as possible on the hits. A list that fits one total or one time window can fail on another.

**Turn counters into bins.** If six events were recorded and four lasted at most 10 ms, the other two took **more than** 10 ms. They can be arbitrarily long unless another measurement limits them. A final `+Inf` count includes those two. When a counter at zero reads two, there were exactly two zero durations.

**Split the bin containing the deadline.** Suppose the deadline is 8 ms and no other buckets are present. The two zeros pass, the two over 10 fail, and only the other two can change sides. For each proposed number of successes, put every event in its interval. Add up the smallest and largest allowed times. A proposed total must fit between them. With two late requests above 10 ms the total must exceed 20 ms, even before charging for the two remaining positive durations.

**How many misses can fit?** Give every observation its own place in a bucket before adding up the time. Take four requests, one at or below 1 ms and the other three between 1 ms (excluded) and 8 ms (included). The deadline is 3 ms.

- With a total of exactly 7 ms, two misses would require **more than 3 + 3 + 1 + 0**. The third request in the upper bucket costs more than 1 ms even if it meets the deadline. At most one can miss. Times of 0, 1.5, 1.5 and 4 attain that limit.
- Allow the total to reach 7.75 ms and two misses fit. Try 0, 1.25, 3.25 and 3.25. The [test](bound_test.go) checks every retained counter for these examples.

**An uncertain count can still give a definite verdict.** A 75% goal needs at least three of the four requests on time. With exactly 7 ms the range is 3–4, so the service **passes**. Equality at the lower bound is enough. With 7–7.75 ms the range is 2–4, so the verdict is **unknown**.

**What if the total looks too big?** Work from the bucket ceilings. In the same four-request example, the maximum total is 1 + 8 + 8 + 8 = 25 ms. Each extra success in the upper bucket cuts its ceiling from 8 to 3 ms. With a total of 21 ms, even one extra success would leave room for at most 20 ms. Exactly one request met the deadline.

With only the event count and an exact total, check **both** ends of the range.

- **Fewest on time.** Each miss costs strictly more than the deadline. Fit as many misses as possible, allowing the other requests to take zero time.
- **Most on time.** Divide the total evenly. If the average is at or below the deadline, every request could have met it. Otherwise at least one missed. A single request could have used all the time.

These shortcuts assume a nonempty population and no finite bucket constraints. For an interval of possible totals, check the largest total for the fewest successes and the smallest total for the most.

If different hosts have their own totals, solve each separately and add the ranges for disjoint events.

**One population per question.** A witness for the smallest count at one cutoff need not give the smallest count at another. To check two counts together, split the bins at both cutoffs and check the resulting time budget once. The [weighing example](examples/weighing/main.go) uses this test to reject two individually attainable counts.

### Can the median be below 7 ms?

Five requests took exactly 29 ms in total. Two took at most 2 ms and all five took at most 9 ms. Sorted from fastest to slowest, the **third** request is the median. Give the other four as much time as possible. Their ceilings add to 2 + 2 + 9 + 9 = 22 ms. That leaves **at least 7 ms** for the middle request. No request exceeded 9 ms.

| Times in ms | Total | Median | Finished within 8 ms |
|---|---:|---:|---:|
| 1, 1, 9, 9, 9 | 29 | 9 | 2 |
| 2, 2, 7, 9, 9 | 29 | 7 | 3 |
| 2, 2, 8, 8, 9 | 29 | 8 | 4 |

**Did the median meet the deadline?** At 9 ms, yes. Even the largest possible median meets an inclusive 9 ms deadline. At 8 ms, the first two rows give opposite answers. The third request in sorted order meets the deadline if **at least three** requests do. The last row has four, including two ties at 8 ms.

**Could all five have met 8 ms?** The largest total would be 2 + 2 + 8 + 8 + 8 = 28 ms. So at least one missed, even though the median could be as low as 7 ms. The [Go example](example_test.go) obtains both ranges with `QuantileWithTotal` and `WithTotal`. For an even sample, the nearest rank at 50% is the lower middle observation. A median defined as the average of the two middle observations needs a separate calculation.

## Hide the 5 ms counter

Try the [deadline check](APPLICATIONS.md#check-a-missing-deadline) with the [remaining Grafana counters](examples/hidden.jsonl). The durations are in seconds.

```sh
go build -o ./bucketbracket ./cmd/bucketbracket
./bucketbracket -at .005 -goal .9 < examples/hidden.jsonl
./bucketbracket -at .005 -goal .9 -sum binary64 < examples/hidden.jsonl
```

| Measurement | Possible successes | Verdict |
|---|---:|---|
| Buckets only | 0–8,438 | `unknown` |
| Sum only | 7,570–8,448 | `unknown` |
| Intersection of the two answers | 7,570–8,438 | `unknown` |
| Joint bounds | 7,621–8,438 | `pass` |

Every row uses the request count. The two commands give the first and last rows. The [comparison test](cmd/bucketbracket/main_test.go) also removes every finite boundary to test the sum on its own. Intersection can keep a count that needs two different populations to explain the measurements. The joint check requires one population that explains both. At a **95%** goal even the joint check has to abstain.

## Check a time window

Keep [one intermediate reading](examples/window.json) from the two-request example. After the first request the total was 0.25 seconds. The second took about 1.25 seconds, more than one second even allowing for rounding.

```sh
./bucketbracket -at 1 -goal 1 -sum binary64 -matrix duration_seconds < examples/window.json
```

Compare `history.net` (one to two successes from the endpoints) with `history.segments` (one from the two increments). The command intersects them. Exactly one request passed, so the goal of two **fails**. See [window requirements](APPLICATIONS.md#use-the-intermediate-readings).

### What if several requests arrive between readings?

Subtract **both** the count and each cumulative bucket from one reading to the next. Check the cost of a miss separately in each interval. Here is [a second example](example_test.go) with a 5 ms deadline.

| New requests | New requests within 2 ms | Increase in sum | Within 5 ms |
|---:|---:|---:|---:|
| 3 | 0 | 8.5 ms | 3 |
| 1 | 1 | 1.5 ms | 1 |
| 4 taken together | 1 | 10 ms | 3–4 |

In the first interval **all three** took more than 2 ms. One miss would cost more than 5 + 2 + 2 = 9 ms. The next interval adds one quick request. All four passed. The endpoints alone also allow 5.25, 2.125, 2.125 and 0.5 ms. Those times sum to 10 ms but the first three sum to 9.5 ms, contradicting the middle reading. The rounding allowance is much smaller than these gaps.

### One more request after 100 million

A running total rose from 1,000,000 to 1,000,000.0049 seconds. The count went up by one. **Did that request meet 5 ms?** The earlier reading may have accumulated rounding error for months. But we know exactly which number the recorder added the new duration to. Only one new addition could have rounded. Add the duration to the old reading and the result must be at least as close to the new reading as to either neighboring floating-point number. The [midpoints](METHOD.md#counter-histories) give us a short interval of possible durations.

```sh
./bucketbracket -matrix duration_seconds -at .005 -goal 1 -sum binary64 < examples/long-counter.json
```

Expect `pass`. Change the final sum to `1000000.0051` and it becomes `fail`. At `1000000.005` it stays `unknown`. Values just below and just above the cutoff can produce that same reading. Treating the displayed difference as exact can give the wrong answer.

On [100 synthetic trials](evidence/README.md#small-increments-after-a-long-history), subtracting two independently bounded totals left every case open. Starting from the stored value settled 99. A [simpler check](evidence/README.md#small-increments-after-a-long-history) gave the same answers here. With just one new request, compare the new reading with the old one plus the deadline, rounded the same way. Leave equality open. This requires **one uninterrupted accumulator**. Use counts alone if each scrape combines sums from different workers. For several new requests the [rounding allowance](METHOD.md#counter-histories) accounts for the number of additions and the spacing of floating-point values at the final reading.

## Use your own counters

Use nonnegative durations and one unit throughout. `-at .005` means 5 ms when durations are in seconds. Supply the required fraction with `-goal`. Multiply the goal by the event count and round up to an integer. The [verdict](range.go) is `pass` if the minimum reaches that number, `fail` if even the maximum falls short and `unknown` otherwise. Zero events gives `empty`.

- **One snapshot per line.** Use [these JSON fields](examples/hidden.jsonl). Supply increasing decimal strings in `bounds`, cumulative integer counts and a final `"+Inf"` matching `count`. The optional `sum_text` is a decimal string. The default ignores the sum.
- **One history per label set.** Supply a raw Prometheus instant-query matrix with at least two aligned scrapes. Verify continuity. Add `-pool` only for [disjoint histories](APPLICATIONS.md#combine-disjoint-sources) on a common bucket layout.
- **A percentile.** Replace `-at` with `-quantile -goal .99` to [bound the 99th percentile](APPLICATIONS.md#bound-a-percentile). An open bucket edge can make a limit unattainable. Use `-at` to decide equality. For a nonempty input, read `exact_upper` to distinguish an unbounded rank from a finite endpoint too large for `upper`.

## Go library

Import `github.com/btw-research/bucketbracket` as `bb`. Omit the `+Inf` entry from a Go [`Snapshot`](snapshot.go). `Count` includes every observation, even above the last finite boundary. See the [minimal caller](AGENTS.md#use-the-go-package) and [runnable examples](example_test.go).

| Question | Entry point |
|---|---|
| How many met a deadline? | `Snapshot.At`, then `Range.AtLeast` |
| Which totals would agree with these bins? | [`Snapshot.PossibleTotal`](examples/totals/main.go) |
| What if the total is known exactly? | `Snapshot.WithTotal` with equal rational endpoints |
| Can I see compatible populations? | `Snapshot.Explain`, or `Snapshot.Witness` for an explicit total interval |
| What changed between readings? | `Snapshot.Since` for two readings, `Window` for a history |
| Where is the nearest rank? | `Snapshot.Quantile`, `Snapshot.QuantileWithTotal` or `WindowQuantile` |
| Can I combine separate histories? | `Pool.AddWindow`, then `Pool.At` or `Pool.Quantile` |

## Results

We hid each of 3,354 boundaries in 284 public demo histograms in turn. At each deadline we asked whether at least 90%, 95%, 99% or 99.9% finished on time. A method settles a question if its whole range gives one verdict. The 13,416 questions overlap. Each carries equal weight.

| Inputs | Questions settled | Of 2,720 with requests in the merged bucket |
|---|---:|---:|
| Buckets | 12,036 | 1,340 |
| Sum | 11,218 | 1,365 |
| Intersection | 12,731 | 2,035 |
| Joint bounds | 12,761 | 2,065 |

On [248 interior cuts](evidence/README.md#compare-with-a-point-estimate) with requests on both sides of the missing edge, the bounds settled only **2 of 77** interpolation errors. Both were already settled by the sum alone.

The simple intersection captures **695 of 725** extra decisions over buckets alone. The joint calculation adds 30 more across 15 hidden boundaries. None of the definite answers contradicted a withheld counter. On the 680 nonempty cuts it recovered the exact count only 131 times. A decision often needs much less.

The opening comparison spreads requests uniformly across the merged bucket and compares the estimate with the required integer count. It carries the preceding count forward in the unbounded tail. Comparing the fractional estimate directly with the goal instead gives 1,072 errors. See [both controls, the simulation and the stress test](evidence/README.md). [Recount](experiments/summarize.py) the [decision records](evidence/decisions.csv) or [try a complete example](APPLICATIONS.md#test-a-bucket-layout).

## What the bounds mean

Split the bucket at the deadline. For each proposed count, can the resulting intervals of durations accommodate the total? Equality matters because late requests take **strictly more** than the deadline. In the single-snapshot real model, every integer between the returned endpoints is attainable. [Constructing a witness](witness.go) gives one compatible population at a time.

The [derivation](METHOD.md#feasibility-and-witnesses) and [paper](paper/main.pdf) cover strict edges, rank limits, pooling and rounded totals. [Lean](formal/README.md) checks the interval criteria, rank inequalities and accumulated error bound under stated hypotheses. The parser, collector, Go code, selection algorithm and empirical results lie outside the formalization.

## Limits

For a recurring deadline, record a bucket there. These answers concern recorded events only. They cannot identify slow requests, recover pairing across services or predict future traffic.

**Check how the sum was produced.** Use `-sum binary64` only for the same nonnegative binary64 observations accumulated from zero by ordinary round-to-nearest binary64 addition and transported losslessly. Rule out overflow, rescaling and incompatible aggregation. A real-valued witness within the rounding allowance need not reproduce the original sequence of operations.

Change `sum_text` from `"1.5"` to `"1"` in the two-request example. An exact total of one would force both requests to meet one second. The command still returns 1–2. Its [rounding allowance](METHOD.md#rounded-totals) admits real totals slightly above one. With independent evidence of an exact total, use [`Snapshot.WithTotal`](bound.go) in Go.

The [matrix reader](cmd/bucketbracket/matrix.go) accepts `15` and `15.0` as the same timestamp. It rejects `15.0000000000000001` at that position. For a history in sum mode, supply one running total. The reader rejects a decrease or a change with no new requests. Counts-only mode ignores that series. Hidden resets, missed scrapes and overlapping populations need separate checks. Use up to 64 MiB of trusted UTF-8 JSON with unique keys. Use the documented field names exactly. For example, `Cumulative` is rejected even alongside `cumulative`. The command exits with status 2 on rejected input. Discard output on failure.

## Reproduce the checks

```sh
go test ./...
go vet ./...
go test ./cmd/bucketbracket -run '^TestHiddenCounter$' -v
```

The [small-case tests](bound_test.go) enumerate possible counts and check witnesses. The [rank tests](rank_test.go) compare against sorted observations. The [increment tests](increment_test.go) include subnormal values and additions too small to change a large stored sum. [Recount the experiment](evidence/README.md#run-the-checks) with Python 3.11 or newer. The [agent guide](AGENTS.md) includes a changed input and instructions for [rebuilding the proofs](formal/README.md#rebuild) and [paper](paper/main.tex).

## Credit and reuse

Nick Oak directed the research. OpenAI Codex assisted with mathematics, formalization, implementation, testing and writing. [Citation](CITATION.cff) · [Prior work](METHOD.md#prior-work) · [Measurements](evidence/README.md#what-was-measured)

The Go and Python code, Lean proofs and code examples use [PolyForm Noncommercial 1.0.0](LICENSE). Original writing, figures and decision tables use [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). [NOTICE](NOTICE) covers credit and third-party rights. Use [public Issues](https://github.com/btw-research/bucketbracket/issues) to report a problem or request separate commercial software terms. Keep private data out of issues.
