# What can I check with this histogram?

Use one population of nonnegative observations, in one unit, with exact cumulative counts at inclusive upper edges. A threshold counts an observation **equal** to it as a success. Only include a sum if you can justify [how it was measured](METHOD.md#rounded-totals). Here are decisions you can make from these inputs.

## Check a missing deadline

**A service owner asks about a deadline that fell between recorded buckets.** Start with [`Snapshot.At`](snapshot.go) or run the [5 ms check](README.md#hide-the-5-ms-counter). Pass the minimum fraction to [`Range.AtLeast`](range.go). It compares integer products, so a verdict exactly on the boundary is stable.

The [withheld Grafana counter](METHOD.md#the-grafana-example) gives one test. The minimum rises from 0 to 7,621 of 8,448 after using a compatible total. That clears 90% but leaves 95% open. It is a cumulative population. A claim about the last hour requires its own counters.

For a calibrated **exact total** or a known error interval, call [`Snapshot.WithTotal`](bound.go) with rational endpoints. A rounded sum of durations is a different measurement. The [one-second example](README.md#limits) gives different answers depending on which information you have.

## Check a reported total

**The instrument reports a total and a frequency table. Can both be right?** For a single nonnegative quantity, [`Snapshot.PossibleTotal`](bound.go) gives the sharp limits from the counts alone. It ignores `Sum`. Compare the instrument's uncertainty interval with the returned interval. An empty intersection means something is wrong. An overlap means some real sample could fit both measurements.

Four durations include one at most 3 ms and three over 3 ms through 7 ms. Together they must exceed 9 ms, but they can reach 24 ms. Try the [example](examples/totals/main.go).

```sh
go run ./examples/totals
```

- **8–9 ms** is impossible. The returned lower limit is 9 with `LowerOpen` set to `true`. Equality fails.
- **8–10 ms** is possible. For example, 0, 3.25, 3.25 and 3.5 sum to 10. Even one duration above 4 would push the total above 4 + 3 + 3, so all four finished within 4 ms.

A missing upper endpoint (`nil`) means that at least one observation has no upper bound. An empty sample gives [0, 0]. The [derivation](METHOD.md#feasibility-and-witnesses) assumes the total and bins cover the same events in the same units. A second meter including setup time cannot certify the sum of processing times.

## Check a batch weight

**You weighed a batch after the individual readings were discarded.** Keep the count in each mass bin and a balance reading for exactly those pieces. Subtract the container weight or bound its uncertainty first. A mass histogram alone cannot answer questions about the pieces’ diameters.

Five pieces each weighed at most 10 mg. Together they weighed 46 mg. Could two have weighed at most 8 mg? Could four have weighed at most 9 mg? The [offline example](examples/weighing/main.go) calls [`WithTotal`](bound.go) once for each threshold.

```sh
go run ./examples/weighing
```

| Threshold | Possible count | Sample attaining the maximum in mg |
|---|---:|---|
| 8 mg | 0–2 | 8, 8, 10, 10, 10 |
| 9 mg | 0–4 | 9, 9, 9, 9, 10 |

Five pieces of 9.2 mg attain both minima. To go one beyond either maximum, three pieces at most 8 mg would cap the total at 44 mg and five at most 9 mg would cap it at 45 mg.

**Can both maxima hold at once?** Try adding both proposed counters to the same histogram. The pieces now have ceilings of 8, 8, 9, 9 and 10 mg. At most 44 mg fits. The program rejects 46 mg. Keep the same two proposed counts. Change the balance reading to an interval from 44 to 46 mg. The [witness](witness.go) then places each piece at its ceiling. If we instead recompute each separate maximum with that wider interval, the answers rise to three and five. The interval changes what the data allow. It does not identify the original weights.

## Explain an unknown verdict

**An incident review needs to know whether another calculation could settle the question.** Add `-examples` to the snapshot command in the [quick start](README.md#quick-start). Read each `Count` as that many copies of the corresponding rational `Value`. Check all retained buckets, the threshold count and the sum enclosure. Two populations yielding different verdicts show which information the model lost.

[`Snapshot.Explain` and `Snapshot.Witness`](witness.go) produce compressed examples. The [independent check](experiments/holdout.py) expands their contributions by weight. They are compatible real-valued populations. They need not obey a clock's tick size or a particular sequence of floating-point additions. They cannot identify individual slow requests.

## Use the intermediate readings

**An endpoint comparison gives an interval too wide for an alert decision.** Retain intermediate raw scrapes from one reset-free history. Use [`Window`](window.go) or the [matrix command](README.md#check-a-time-window). The supplied [two-event history](examples/window.json) forces one success while its endpoints alone permit two.

Counts include the events after the first reading through the last. Each raw increment must have nonnegative bin counts. In sum mode, verify that the process kept adding to the same running total. Recomputing each prefix in a different order can violate that contract. The [reader](cmd/bucketbracket/matrix.go) compares timestamps as exact decimal values. [Tests](cmd/bucketbracket/main_test.go) include a mismatch below ordinary floating-point precision. The [bounds](METHOD.md#counter-histories) can remain conservative because the allowed real durations need not reproduce each rounded addition. Rates, extrapolated counts and unverified resets do not satisfy this contract.

**The old cumulative sum dwarfs the new work.** A worker with a long uptime can receive only a few requests in a quiet interval. Use [`Since`](snapshot.go) with the two exact readings. It counts rounding steps from the baseline, even when the service has processed millions of requests. Try the [one-request example](README.md#one-more-request-after-100-million). If a nonzero duration leaves the reading unchanged, that difference alone cannot prove the request took zero time.

## Combine disjoint sources

**Each replica has a histogram but you need one service-wide result.** Use [`Pool.Add` or `Pool.AddWindow`](pool.go) on a common grid. Use `-matrix FAMILY -pool` for disjoint label groups sharing a layout. Check the coverage times before treating a combined answer as a common window. For a single threshold on different grids you can ask each group separately and add its range with [`Range.Add`](range.go).

The [pool tests](pool_test.go) compare with a direct calculation. The addition argument requires disjoint events. Different labels can describe the very same requests. Never pool a cumulative snapshot with its own prefix. If a request occurs at both layers, separate histograms cannot recover which observations go together.

## Bound a percentile

**A dashboard reports a percentile based on interpolation.** To find how far it could move, use [`Snapshot.Quantile`](rank.go) or `WindowQuantile`. The empirical nearest rank for a fraction `p` is the position `ceil(p × count)` in sorted order, counting from one. With the built command, run

```sh
./bucketbracket -quantile -goal .9 < examples/hidden.jsonl
```

The 7,604th observation is in the first retained bucket. With counts alone it could be anywhere from zero to 0.01 seconds. [Rank tests](rank_test.go) check the calculation. [Selection](selection.go) can combine groups without allocating a list of every request. An open lower edge can be a limit rather than a possible value. For a nonempty population read `exact_upper`. Only `"exact_upper": null` means there is no finite upper bound. The rounded `upper` can also be `null` when a finite endpoint exceeds the binary64 range. See the [two CLI cases](cmd/bucketbracket/main_test.go) and [output convention](METHOD.md). Use a count at the deadline to resolve equality. These limits describe observed times. A confidence interval for future traffic needs a separate model.

**You have grouped measurements and an independently calibrated total.** Pass the two limits on that total to [`QuantileWithTotal`](rank.go). For an exact total use the same rational number twice. In the [median example](README.md#can-the-median-be-below-7-ms), raising the total from 29 to 31 ms forces all five times to their bucket ceilings. The middle observation must then be 9 ms. If all you have is a rounded sum from an ordinary recorder, use `Quantile` with the appropriate [sum model](METHOD.md#rounded-totals).

## Test a bucket layout

**You have a complete snapshot and want to see what a coarser layout would have lost.** Run [the holdout study](evidence/README.md#run-the-checks) on a copy. [The script](experiments/holdout.py) hides one counter at a time, compares counts, sum, intersection and joint bounds, and checks endpoint populations. Start with [five complete examples](examples/complete.jsonl). On the first cut the joint verdict string `P??F` means a pass at 90%, no decision at 95% or 99%, and a failure at 99.9%.

These [recorded results](evidence/summary.txt) use correlated observations. Empty merged buckets can make the comparison easy. Check the occupied subset and your own traffic. Hiding several counters together can have a different effect. For a stable objective, measure its counter directly.
