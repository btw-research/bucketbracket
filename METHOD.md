# What the counters determine

A classic histogram stores the number of observations at or below each boundary, plus the overall count. We want the smallest and largest possible number at or below a new threshold. A second question asks how far an observed rank such as p99 could move. Both concern one finite population.

## Model

Let $0\le b_1<\cdots<b_d$ be the finite boundaries. Differences between successive cumulative counts give occupancies of

$$
[0,b_1],\quad (b_1,b_2],\quad \ldots,\quad (b_d,\infty).
$$

Use $[0,\infty)$ when there are no finite boundaries. Observations are finite nonnegative reals. The final bin has no finite upper limit. A recorded boundary answers a threshold question exactly. At a missing threshold, counts alone permit any integer between the neighboring cumulative counts. Use zero and the total count as the outside neighbors.

If we also have a closed interval $[A,B]$ for the true total, assume $0\le A\le B<\infty$. Each observation contributes its bin's lower endpoint to $L$. Each observation in a finite bin contributes its upper endpoint to $U$. Thus $U$ leaves out all observations in the unbounded tail.

## Feasibility and witnesses

The unsplit histogram admits a population with a total in $[A,B]$ exactly when both conditions hold.

1. $L\le B$, strictly if any occupied bin has an open lower endpoint.
2. $U\ge A$ or the unbounded tail is occupied.

Necessity follows by adding inequalities. For sufficiency, cap an occupied tail above both $B$ and its lower endpoint. Nonnegativity ensures each observation is at most $B$. Write $a_i,c_i$ for the resulting endpoints and $M=\sum_i c_i$. The available totals run from $L$ to $M$ with the lower endpoint excluded whenever an occupied interval requires it.

To see this directly, take $S=\min(B,M)$. The conditions give $S\ge A$. If $S=L$, all required minima are included and we can take them. Otherwise put

$$
\theta=\frac{S-L}{M-L},\qquad x_i=a_i+\theta(c_i-a_i).
$$

Here $0<\theta\le1$, so every open lower endpoint is respected. Adding the $x_i$ gives $S$. In particular all observations assigned to one bin can share a value. The [witness routine](witness.go) uses the midpoint of the feasible total interval and returns one rational value and a multiplicity per occupied bin after splitting. With counts alone it can choose any finite cap above the final lower endpoint after splitting.

## A threshold inside a bin

First check feasibility. At a recorded boundary use its counter directly. This includes a counter at zero, which counts the exact zeros. For a missing edge, require $\ell<t<r$ or $t=\ell=0<r$ in the first bin. Let the threshold $t$ split a bin with lower edge $\ell$, upper edge $r$ and $m$ events. A hit means $x\le t$, so a miss requires $x>t$. Take an integer $g$ between zero and $m$ as the proposed number of hits in this bin.

- **Cost of misses.** If $g<m$, the misses raise the lower sum by $(m-g)(t-\ell)$ and introduce a strict lower edge. We need $(m-g)(t-\ell)<B-L$.
- **Cost of hits.** When $r$ is finite and the unbounded tail is empty, each hit lowers the maximum sum by $r-t$. We need $g(r-t)\le U-A$.
- **An occupied tail.** One unconstrained tail value can absorb any remaining surplus. If the split bin is the tail and all $m$ events hit, the maximum becomes $U+mt$, which must reach $A$.

These are exactly the feasibility checks for the split bins. They are sufficient as well as necessary by the construction above. The first imposes a lower bound on $g$, the others an upper bound. **Every integer between the two extremes is attainable in the real model.** Add the count in earlier bins to obtain the complete answer. Different witnesses may use different totals in $[A,B]$. A discrete clock or a particular rounding history can rule out some witnesses.

For $t>\ell$ and positive slack, the maximum number of misses is the smaller of $m$ and

$$
\left\lceil\frac{B-L}{t-\ell}\right\rceil-1.
$$

At $t=\ell=0$, a miss requires positive slack. Zero slack always forces every event in the split bin to hit. For example, with three observations totaling exactly four seconds and a two-second cutoff, two misses would consume strictly more than the entire total. At least two requests hit. Widening the total even slightly above four can change this answer. [Equality test](bound_test.go) · [Count arithmetic](bound.go)

## Nearest ranks

For $n>0$ and $0<p\le1$, take the observation at rank $k=\lceil pn\rceil$ in ascending order. The cumulative counts locate its bin. Let $j$ be its one-based position inside that bin of size $m$.

If its value is $y$, the final $m-j+1$ observations in the bin each use at least $y-\ell$ above their lower edge. This gives the upper limit

$$
h_j=\min\left(r,\ \ell+\frac{B-L}{m-j+1}\right).
$$

When the tail is empty, the first $j$ values in the bin each give up at least $r-y$ below the maximum. The lower limit is

$$
l_j=\max\left(\ell,\ r-\frac{U-A}{j}\right).
$$

With an occupied tail, one later tail event can absorb the surplus, so the lower limit is $\ell$ except at the last rank of the tail. There the maximum of the $m$ tail values must reach their minimum possible mean, giving $\max(\ell,(A-U)/m)$. Without sum information the limits are just the bin edges.

These are the infimum and supremum for a single real-model histogram. To check sharpness, vary the threshold through the bin. The lowest threshold permitting at least $j$ local hits, in the limit, is $l_j$. The lowest forcing at least $j$ is $h_j$, by the split tests. An open endpoint can exclude equality. Use [`At`](snapshot.go) for a decision at an exact cutoff.

[`Quantile`](rank.go) returns rational endpoints. `Float64` rounds outward. In CLI output a zero count indicates an empty population. For a positive count, `exact_upper` equal to `null` means an unbounded upper end. A finite exact upper end beyond the binary64 range also produces a null floating-point upper end.

## Pooling disjoint observations

At a fixed cutoff, add the lower and upper counts for disjoint populations. No statistical independence is required for containment. If feasible choices in the different populations can be made freely together, the extrema can be attained together. This extra assumption matters for sharpness.

For a common grid, locate the pooled rank's bin first. Each group contributes a sorted list of local lower limits and another of upper limits in that bin. Select the desired local rank from the union of the lower lists, then from the union of the upper lists. Componentwise bounds remain bounds after sorting. For sharpness under free joint choices, look just above or below a proposed limit. Each group needs to maximize or minimize its count at only that cutoff. The threshold argument then applies even if different local ranks have different optimizing populations.

The [selector](selection.go) evaluates entries on demand. It chooses a weighted median of list midpoints, using each list's remaining length as its weight. Binary searches count entries below the pivot and at or below it. If the rank falls among ties, return the pivot. Otherwise discard the impossible side including ties. At least half the weight has its midpoint on that side or at the pivot, and each such list loses at least half its entries. Each round therefore removes at least a quarter of the candidates. For $s$ contributing lists and $n$ events this takes $O(s\log^2(n+1))$ rational comparisons and $O(s)$ working space after preparation. The bit cost depends on the operands.

## Rounded totals

Use `-sum binary64` only for a sum accumulated from zero over the same finite nonnegative binary64 observations counted by the bins. Require round-to-nearest addition, gradual underflow, finite intermediates, no overflow, and a lossless round trip for the sum and cutoffs. Rescaling, reduced-precision storage and estimated totals need separate justification. Use `CountsOnly` or [`WithTotal`](bound.go) with a justified interval in those cases.

Write $u=2^{-53}$, $S$ for the reported sum and $T$ for the exact real sum of the observed binary64 values. For $n<2^{53}$ observations put $m=\max(n-1,0)$ and $f=1-mu$. The [implementation](snapshot.go) uses

$$
fS\le T\le S/f.
$$

For one addition with exact result $x$ and rounded result $y$, assume $(1-u)x\le y\le(1+u)x$. This gives both $(1-u)x\le y$ and $(1-u)y\le x$, since $(1-u)(1+u)\le1$. In the subnormal range a sum of two nonnegative binary64 values is representable because both are multiples of the smallest subnormal.

Adding two nonnegative enclosures preserves the smaller factor. Composing successive enclosures multiplies their factors. By induction on the addition tree, $(1-mu)(1-u)\ge1-(m+1)u$ bounds the loss after another addition. An ordinary sum over $n>0$ leaves uses at most $n-1$ nontrivial additions. Adding zero is exact. The [Lean calculation](formal/BucketBracket.lean#L329) assumes the per-operation bound. The producer and transport require separate checks.

## Counter histories

Each earlier snapshot must count a prefix of the same population as the later snapshot. Check the difference of every bin, including the tail. Even when all cumulative counters grow, an individual bin can shrink. A running sum of nonnegative observations cannot decrease. If the count stays unchanged, the reported sum must stay unchanged too. A reset or a change in how a scrape aggregates workers can escape these checks.

**How much rounding can affect a new block of requests?** Given only two enclosures $[A_0,B_0]$ and $[A_1,B_1]$ for the real cumulative totals, their nonnegative difference lies in $[\max(0,A_1-B_0), B_1-A_0]$. Both intervals include the uncertainty of the earlier additions.

In binary64 mode, [`Since`](snapshot.go) requires a stronger fact. The two readings $a,b$ show the same running accumulator before and after $k$ new observations. Call the true sum of the new observations $X$. The first input to this block is exactly $a$, however much error it already contains. Apply the [addition bound](#rounded-totals) to $a+X$ with reported value $b$. Set $m=k$ unless $a=0$ and $k>0$, in which case the first addition is exact and $m=k-1$. Write $g=1-mu$. The later count is below $2^{53}$ in binary64 mode, so $m<2^{53}$ and $g>0$. Subtracting $a$ in exact arithmetic gives

$$
\max(0,gb-a) \le X \le b/g-a .
$$

The [Lean statement](formal/BucketBracket.lean#L381) takes the new addition tree as its hypothesis. This interval lies inside the difference of cumulative intervals. The new block has at most as many rounding steps as the later prefix, and the earlier interval contains $a$. The width can still grow with the magnitude of $b$. A single request may even leave the running value unchanged.

**Use the spacing of the final reading too.** Let $h$ be the distance from $b$ to its next larger binary64 neighbor, using $2^{1024}$ above the largest finite value. Every rounded partial sum in the block is at most $b$. The gaps on either side of every partial sum are therefore at most $h$. Each nearest rounding can change the sum by at most $h/2$. Adding these absolute errors gives

$$
b-a-mh/2 \le X \le b-a+mh/2 .
$$

Intersect this with the relative bound above. [Lean](formal/BucketBracket.lean#L396) checks how the absolute errors accumulate given the per-step limit. Adding to zero contributes no error. In [one two-request case](increment_test.go), $a=10^6$ and $b$ is the binary64 reading `1000000.0100000001`. Subtracting one full spacing from the difference leaves more than twice the 5 ms cutoff. At least one request was late, even though the relative bound alone admits two successes.

**A single new request permits a tighter check.** Round-to-nearest maps $a+x$ to $b$ only if it lies between the midpoints of $b$ and its two neighboring representable numbers. In [`oneAddition`](snapshot.go) subtract $a$ from those midpoints, clamp the lower bound at zero and round each endpoint **inward** to a binary64 duration. All possible inputs already lie on this grid. Keep both ties to allow either tie direction. At the largest finite value use the spacing to $2^{1024}$ on the right. Starting from zero, the new duration is $b$ exactly.

For example, after a reading of 100 seconds, adding the binary64 value for 5 ms gives `100.005`. A new reading of `100.00500000000001` requires a longer request. The relative allowance alone spans the cutoff. The [midpoint test](increment_test.go) also rejects a simultaneous increase in the 5 ms bucket. Tie conventions can make additional readings impossible. For example, take `a=1`, cutoff `1.0000000000000002` and `b=2.0000000000000004`. Adding the cutoff lands halfway between 2 and `b`. Ties to even would produce 2, forcing a miss for the observed `b`. The interval allows either tie direction, so it leaves the question open. Lean checks the relative bound, while the midpoint refinement is tested in Go.

[The one-request check](evidence/README.md#small-increments-after-a-long-history) shows both the gain and its limit. If a collector reorders or regroups the prefix at each scrape, use counts alone for that history. Individual readings may still qualify for the snapshot calculation.

[`Window`](window.go) intersects the interval from the first and last readings with the sum of intervals from the adjacent increments. Each block starts from the stored value at its own baseline. Histories that actually realize these readings concatenate. The bounds can still be conservative because a real-valued population in the permitted interval may never produce the recorded binary64 sum. Use the endpoint calculation to see how much was gained by keeping intermediate readings. [`Pool.At`](pool.go) intersects each history before adding. For pooled ranks, the code intersects two global enclosures, one from endpoint differences and one from all adjacent increments.

Use a saved raw [instant-query matrix](https://prometheus.io/docs/prometheus/latest/querying/api/#instant-queries). Within each label group the series used must share the same strictly increasing timestamps. The parser compares their numerical values as exact rationals after checking the decimal inputs. For example, `15`, `15.0` and `1.5e1` agree. A time of `15.0000000000000001` differs even if it would round to the same binary64 number. Matrix counters must be exact nonnegative decimal integers below $2^{53}$. The [parser](cmd/bucketbracket/matrix.go) rejects warnings, info messages, native histograms, duplicate series and mismatched inputs for the fields it uses. The CLI ignores sum values in counts-only mode. Integer-valued rates and hidden resets can still evade checks. Verify continuity, scrape coverage and replica deduplication separately.

## The Grafana example

The [example](examples/hidden.jsonl) uses one aggregate of `grafana_http_request_duration_seconds` from the Grafana 13.1.0 [public scrape](https://grafana.demo.prometheus.io/metrics) on the [Prometheus demo site](https://github.com/prometheus/demo-site). The capture was made on 20 December 2026 at 05:44:56 UTC. The recorded SHA-256 of the original response was `99b3c7bc150fb3384b46c621b141b5a792fe1e99c62e408c9fbf335111fb5286`. The live endpoint changes. This checkout includes only the numbers needed for the comparison.

| Upper boundary | Cumulative requests |
|---|---:|
| 5 ms, withheld | 8,429 |
| 10 ms | 8,438 |
| 25 ms | 8,441 |
| 50 ms | 8,444 |
| 100 ms | 8,448 |
| All | 8,448 |

The reported total was `4.392037351999989` seconds. We omitted the 5 ms counter and redundant larger boundaries with empty bins. The ten requests beyond 10 ms include three beyond 10 and at most 25 ms, three beyond 25 and at most 50 ms, and four beyond 50 and at most 100 ms. Those requests alone consume more than $3(10)+3(25)+4(50)=305$ ms in nominal boundary units.

With only the request count and the assumed binary64 sum, at least 7,570 requests met 5 ms. Accounting for the retained buckets raises the minimum to 7,621. The [comparison test](cmd/bucketbracket/main_test.go) uses the exact binary64 values represented by the decimal edges and total. It checks that all three intervals include the recorded answer, 8,429.

This example was chosen to show how retaining the other boundaries can change a decision. It cannot estimate a success rate on new archives. The total's collection and transport remain assumptions. The measurement covers the recorded cumulative population. A rolling objective would require a history spanning the requested window. See [all 4,029 withheld counters](evidence/README.md) for a comparison with simpler bounds, including a simulation where no erroneous interpolation was resolved.

## Prior work

Sharp bounds under partial moment information, ordered selection and rounding analysis have long histories. BucketBracket applies these ideas to integer counts, strict bin edges and cumulative measurements.

- D. Bertsimas and I. Popescu, [Optimal inequalities in probability theory](https://doi.org/10.1137/S1052623401399903), *SIAM Journal on Optimization*, 2005.
- G. N. Frederickson and D. B. Johnson, [The complexity of selection and ranking in X + Y and matrices with sorted columns](https://doi.org/10.1016/0022-0000(82)90048-4), *Journal of Computer and System Sciences*, 1982.
- N. J. Higham, [The accuracy of floating point summation](https://doi.org/10.1137/0914050), *SIAM Journal on Scientific Computing*, 1993.
