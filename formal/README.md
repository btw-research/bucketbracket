# Which claims does Lean check?

[BucketBracket.lean](BucketBracket.lean) assigns each observation in a finite population a real interval. The lower edge can be open and the upper edge is included. [The derivation](../METHOD.md) connects these statements to cumulative counts and the Go implementation.

| Statements | Scope |
|---|---|
| [`exact_sum`, `interval_sum`](BucketBracket.lean#L46) | Necessary and sufficient conditions for a compatible total. One common interpolation weight constructs a population. |
| [`split_iff`, `threshold`](BucketBracket.lean#L107) | An allocation of events to the two sides of a cutoff is feasible exactly when the sum conditions hold for valid split intervals. Closed lower edges must be at or below the cutoff. |
| [`misses`, `hits`](BucketBracket.lean#L159) | The miss inequality is strict for a nonempty set. The finite bound on hits is inclusive. |
| [`finite_tail`](BucketBracket.lean#L198) | A finite upper bound on a nonnegative population's total bounds each observation. |
| [`pooled` through `rank_possible`](BucketBracket.lean#L208) | Adding group bounds is safe. Joint attainability needs local extrema and freedom to choose group populations together. |
| [`Tree` through `reported_interval`](BucketBracket.lean#L296) | An addition tree satisfies the sum enclosure given the per-operation error hypothesis and a bound on the number of additions. |
| [`since`](BucketBracket.lean#L337) | Subtracting the two sum intervals and clamping the lower endpoint at zero retains a nonnegative increment. |
| [`increment_interval`](BucketBracket.lean#L381) | Subtracting the exact starting accumulator from the enclosure for the new block bounds the sum of just the new observations. |
| [`block_interval`](BucketBracket.lean#L396) | An absolute error limit per addition gives an enclosure for the new total by summing the errors. The spacing bound is a separate arithmetic hypothesis. |
| [`rank_upper`, `rank_lower`](BucketBracket.lean#L346) | A sorted suffix or prefix in a bin gives a one-sided bound on a rank value. |

## Rebuild

With Git and elan installed, run from the repository root. The first build needs network access for the toolchain, dependencies and mathlib cache. Lean and mathlib are pinned to 4.19.0.

```sh
cd formal
lake exe cache get
lake build
lake env lean Audit.lean
```

[Audit.lean](Audit.lean) prints the axioms used by 27 named declarations. The expected dependencies are drawn from `propext`, `Classical.choice` and `Quot.sound`. A dependency on `sorryAx` would indicate a proof gap.

The model assumes its measurements and arithmetic hypotheses. The single-addition midpoint refinement, producer, processor settings, parser, Go code, selection algorithm and empirical comparison are outside this formalization. [Go checks](../README.md#reproduce-the-checks) exercise the implementation separately.
