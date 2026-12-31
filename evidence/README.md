# How often does a total help?

If the target is already a bucket boundary, read its counter. To test the harder case we hid each finite boundary in turn, asked four service-level questions and compared the answers with the missing counter.

**The total settled 725 more questions than the retained counts alone.** A simpler procedure gets 695 of those. Compute a second interval using just the total duration and the number of events, then intersect the two intervals. The last 30 decisions require combining the constraints more tightly. [One example](../METHOD.md#the-grafana-example) is a 5 ms target that neither separate check can certify.

[Decision records](decisions.csv) · [Recount](../experiments/summarize.py) · [Expected output](summary.txt) · [Run a new study](../experiments/holdout.py)

## Count the answers

Each question asks whether **at least** 90%, 95%, 99% or 99.9% of the events finished by the hidden deadline. A method decides if its whole interval lies on one side of that test. It can pass, fail or leave the question open. A single exact count can answer all four, but a broad interval can do that too.

| Inputs | All 13,416 questions | 2,720 with a nonempty merged bucket |
|---|---:|---:|
| Remaining buckets and event count | 12,036 | 1,340 |
| Reported sum and event count | 11,218 | 1,365 |
| Intersection of those intervals | 12,731 | 2,035 |
| Joint bounds | 12,761 | 2,065 |
| Joint bounds with a wider sum interval | 12,761 | 2,065 |

None of the definite answers contradicted a hidden count. The joint interval recovered the exact count at 2,805 of 3,354 boundaries. That includes 2,674 easy cases where the adjacent counters were equal. Among the 680 other boundaries only **131** exact counts were recovered. Many decisions need much less information than an exact count.

**Where the difference shows up.** Of the 30 decisions beyond intersection, ten concern the first finite boundary and twenty an interior boundary. None concern the last finite boundary. At that last boundary the merged bucket can extend to infinity. All 30 come from this particular collection and choice of goals.

**Which missed goals can we prove?** Buckets alone left 1,380 demo questions undecided. In 277 the hidden count showed the service missed the goal. Intersection proved 30 of those failures. Joint bounds proved 46. On the separate simulator, all nine extra decisions were also failures. Interpolation happened to guess those nine correctly. Proving a failure and correcting a bad estimate are different outcomes.

## Compare with a point estimate

For a cut between two finite endpoints we also put a uniform density in the merged bucket. Use zero at the left edge of the first bucket. For an unbounded bucket, carry forward the preceding cumulative count. Compare the resulting fractional estimate directly with the required **integer** count. This defines our baseline independently of any query engine.

That baseline disagreed with the observed decision **1,083 times out of 13,416**. Two errors were false passes. The other 1,081 were false failures. In 859 of those 1,083 errors the missing counter was the first one. The joint method resolved 677 errors correctly and withheld judgment on the other 406. In total it left 655 questions open, including 249 that interpolation answered correctly.

All 677 corrections were false failures. The sum with the event count already corrected 664 of them. Intersecting the two individual answers still corrected 664. The joint bounds corrected the other 13. Neither false pass was settled. Across all questions, the 30 extra decisions over intersection came from 15 cuts in 15 series. The 13 extra interpolation corrections came from only seven of the 284 demo series. See the [recount](summary.txt).

**Where the method helped least.** For 248 interior cuts, both bins next to the hidden boundary contained requests. Interpolation missed 77 of 992 decisions there. The bounds settled only two of those 77. The sum alone also settled both. At the other extreme, hiding a first boundary with only one of the two bins occupied accounted for 559 of the 677 corrections, including 558 available from the sum alone. These [subgroups](summary.txt) (`inside-both` and `first-one`) use the withheld truth. You cannot tell which side was occupied from the merged count alone.

Interpolation is useful when you need an estimate and the model fits. Use the interval when you need to know whether the counters force a verdict. A passing example and a failing example for the same counters explain why an estimate alone cannot do that.

A second rule compares the interpolated **fraction** directly with the goal. That rule gives 1,072 errors, including three false passes. The joint method settles 674 of them. The two rules agree for an observed integer count. They can disagree when interpolation gives a fraction of a request.

## What was measured

On 20 December 2026 we took classic cumulative latency histograms from three public demos. We used 187 Grafana series, 73 Prometheus series and 24 from the VictoriaMetrics playground. These are 284 distinct cohorts after removing duplicate numerical rows within each source and metric. Two Prometheus HTTP handlers used in earlier examples were excluded. Some services run in the same environment, and some traffic is generated. A request can appear at more than one layer. Cuts in the same series and the four goals on a cut are related. Each question gets one vote regardless of traffic volume.

We report 27 additional PromLabs simulator series separately. With 675 hidden boundaries and 2,700 questions, the joint method settled 2,502 questions versus 2,493 for intersection. It resolved **none** of the 96 wrong interpolated answers. The comparison cannot predict the benefit on another service. Run the check on a snapshot with your own boundaries and traffic.

The [decision table](decisions.csv) contains all 4,029 cuts including the simulator. It records decisions by source, series number and cut number, without the underlying telemetry or label sets. You can recount the outcomes from this table. Reconstructing all the original readings from those decisions is impossible. For a complete example with numerical inputs see [the small study](../examples/complete.jsonl). It contains the reduced Grafana example and four synthetic fixtures, including a singleton exactly on a boundary.

## Read a row

Series and cut numbers start at one. The first cut removes the lowest finite boundary. The last removes the highest finite boundary. `occupancy` describes the merged bucket. It can be empty, have all its observations on one side of the cut, or have observations on both sides.

Each four-character code is ordered 90%, 95%, 99%, 99.9%. `P` means pass, `F` fail and `?` unknown. For example, `P??F` settles the first and last goals only.

| Field | Meaning |
|---|---|
| `truth` | Verdict using the counter before it was hidden |
| `linear`, `share` | Interpolation compared with the required integer count or with the fractional goal |
| `buckets`, `sum_only` | Compare the two sources of information separately, using the number of events in both cases |
| `intersection` | Keep the counts allowed by both separate intervals |
| `joint` | Require one population to fit all the data together |
| `stress` | Repeat the joint check with sum bounds `0.999 × reported` and `reported / 0.999` |
| `singleton` | 1 if the joint range determines the count exactly |

`resolved` counts wrong estimates for which the joint check gave a definite answer. Columns starting with `share_` apply the same comparison to `share`. The four columns from `sum_resolved` through `extra_cuts` count errors resolved by the sum alone, errors resolved by intersection, false passes resolved by the joint bounds and cuts on which the joint method decides more than intersection. The last three columns count real failures left open by buckets alone and how many of those failures intersection and joint bounds respectively certified. The wider sum interval left the joint verdicts unchanged on both demo groups. It can widen count ranges even when a verdict stays the same.

## Small increments after a long history

The [increment experiment](../experiments/increments.py) tests rounding independently of the hidden counters. Start with 100 million requests and exactly 1 million seconds. This is possible with 72 million durations of 1/128 s and 28 million of 1/64 s. Every partial sum is an exactly representable multiple of 1/128 s.

Reset to that same starting state for each of 100 trials. Add one duration from 0.1 to 10 ms in steps of 0.1 ms, rounded to binary64 in seconds. Round the addition once. Give the command just the two counts and two sum readings. No finite buckets. Ask whether the new request met 5 ms, including equality.

| Method | Pass | Fail | Open |
|---|---:|---:|---:|
| Subtract the two full sum intervals | 0 | 0 | 100 |
| Start at the stored value | 49 | 50 | 1 |
| Add the cutoff to the starting value | 49 | 50 | 1 |
| Direct check on the input duration | 50 | 50 | 0 |

The [rows](increments.csv) record the nominal duration in microseconds, the second reading in seconds, the direct answer, the two [rational calculations](../METHOD.md#counter-histories), a one-request control and the CLI verdict. The `stored_value` column uses a relative error allowance for one addition. The CLI uses the neighboring floating-point midpoints. They agree on this grid. [Two closer cases](../increment_test.go) need the extra precision to settle the question. Each of the 99 definite verdicts agrees with the input. For `add_cutoff`, round the sum of the old reading and the cutoff just as the recorder would. Monotonicity certifies a pass below that reading and a failure above. Withhold judgment on equality. This control needs a known common rounding rule and exactly one new duration. The simulation uses ties to even. The Go interval also allows other choices at a tie.

The remaining request took exactly the binary64 cutoff. The next larger duration gives the same rounded sum. [The Go test](../increment_test.go) verifies that ambiguity and rejects an incompatible bucket increase. This designed grid checks a numerical failure mode. It says nothing about how frequently such windows occur.

## Run the checks

From the project root, use Go 1.22 or newer and Python 3.11 or newer. The scripts need only the standard library. Run these commands in a clean checkout.

```sh
python3 -BS experiments/summarize.py evidence/decisions.csv > totals.txt
diff -u evidence/summary.txt totals.txt
go build -o ./bucketbracket ./cmd/bucketbracket
python3 -BS experiments/holdout.py ./bucketbracket examples/complete.jsonl > new.csv
diff -u evidence/smaller.csv new.csv
python3 -BS experiments/increments.py ./bucketbracket > windows.csv
diff -u evidence/increments.csv windows.csv
```

The first comparison checks the decision records and recounts the published totals. The second removes 14 counters from five complete examples, one at a time. The third replays the 100 independent windows. All comparisons should be silent. In the very first row of [the small table](smaller.csv), `truth` is `PPPF`, `buckets` is `???F`, `intersection` is `???F` and `joint` is `P??F`. The sum and all the other buckets together just clear the 90% goal. The true 95% and 99% answers still require more information.

To try your own small, trusted snapshots replace `examples/complete.jsonl` with a JSON Lines file in that format. Include at least two finite boundaries and a final `"+Inf"` on each line, plus the cumulative counts, event count and `sum_text`. Omit `source` to group your data under `local`. Use complete cumulative rows from one counter lifetime with [a compatible binary64 sum](../METHOD.md#rounded-totals). Counts must be positive and at most $2^{53}/1000$ for this study. Never substitute a rate or a quantile estimate for the observed counter.

For every hidden boundary the script checks the Go result against a separate rational calculation from the retained inputs. It reconstructs each endpoint from the CLI's example population, including every retained count and the sum interval. It checks that the withheld count is inside the range. That is a finite test of the implementation. [The model and derivation](../METHOD.md) explain the assumptions behind the bounds.
