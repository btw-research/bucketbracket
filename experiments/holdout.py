"""Hide one boundary at a time and audit the CLI and endpoint witnesses.

Use small trusted JSON Lines snapshots with totals, like examples/complete.jsonl.
No network access needed.
"""

import argparse
from collections import defaultdict
import csv
from fractions import Fraction as Q
import json
from math import ceil, floor
from pathlib import Path
import subprocess
import sys

GOALS = (900, 950, 990, 999)
COLUMNS = ("source", "series", "cut", "place", "occupancy", "truth", "linear", "share",
           "buckets", "sum_only", "intersection", "joint", "stress", "singleton")
DEMOS = ("grafana-demo", "prometheus-demo", "victoriametrics-play", "promlabs-demo")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def estimates(exe, rows, threshold):
    """Use the actual CLI. IDs let us check output order and completeness."""
    data = "".join(json.dumps(dict(row, id=str(i))) + "\n" for i, row in enumerate(rows))
    result = subprocess.run(
        [exe, "-sum", "binary64", "-at", threshold, "-examples"],
        input=data, text=True, stdout=subprocess.PIPE, check=True,
    )
    return list(map(json.loads, result.stdout.splitlines()))


def bounds(x, y, S, t):
    """x upper endpoints, last None. y cumulative. S sum enclosure."""
    require(len(x) == len(y) and x[-1] is None, "missing tail")
    lower, upper = S
    z = next(j for j, b in enumerate(x) if b is None or b > t)
    a, b = (y[z - 1] if z else 0), y[z]
    if z and x[z - 1] == t:
        return a, a
    m = b - a
    l, r = (x[z - 1] if z else Q(0)), x[z]
    c = [v - u for u, v in zip([0, *y], y)]
    # Allocate all m in the split bucket to its lower part to start.
    low = sum(n * q for n, q in zip(c, [Q(0), *x[:-1]]))
    top = sum(n * q for n, q in zip(c, x[:-1]))
    require(upper > low or (upper == low and y[-1] == y[0]), "sum below bucket minima")
    require(c[-1] or lower <= top, "sum above bucket maxima")
    # Number of observations that could lie strictly above the cut.
    misses = (
        m
        if m == 0
        else min(m, max(0, ceil((upper - low) / (t - l)) - 1))
        if t > l
        else (m if upper > low else 0)
    )
    first = b - misses
    # Allocate all m in the split bucket to its upper part to start.
    if r is None:
        last = b - int(lower > top + m * t)
    elif c[-1]:
        last = b
    else:
        last = a + min(m, floor((top - lower) / (r - t)))
    require(a <= first <= last <= b, "inconsistent range")
    return first, last


def witness(atoms, target, edges, counts, total, t):
    """Check every retained cumulative count, the sum and the proposed extreme."""
    population = [(Q(z["Value"]), z["Count"]) for z in atoms]
    require(all(x >= 0 and type(k) is int and k > 0 for x, k in population),
            "invalid endpoint population")
    require(sum(k for _, k in population) == counts[-1], "wrong population size")
    s = sum(x * k for x, k in population)
    require(total[0] <= s <= total[1], "witness outside sum envelope")
    for edge, want in zip(edges[:-1] + [t], counts[:-1] + [target], strict=True):
        require(sum(k for x, k in population if x <= edge) == want, "wrong witness count")


def trial(row, i, answer):
    n = row["count"]
    c = row["cumulative"]
    x = [Q(float(x)) for x in row["bounds"][:-1]] + [None]
    s = Q(float(row["sum_text"]))
    t, withheld = x[i], c[i]
    # The reference and witnesses receive only the retained boundaries.
    edges = x[:i] + x[i + 1:]
    counts = c[:i] + c[i + 1:]
    a, b = c[i - 1] if i else 0, c[i + 1]
    left, right = x[i - 1] if i else Q(0), x[i + 1]
    # The first addition to zero is exact, even at the smallest subnormal.
    factor = 1 - Q(n - 1, 2**53)
    total = (s * factor, s / factor)
    buckets = (a, b)
    alone = bounds([None], [n], total, t)
    intersect = max(a, alone[0]), min(b, alone[1])
    both = bounds(edges, counts, total, t)
    wide = bounds(edges, counts, (s * Q(999, 1000), s * Q(1000, 999)), t)
    require(intersect[0] <= both[0] <= withheld <= both[1] <= intersect[1],
            "reference missed the truth or exceeded a simpler interval")
    require(a <= wide[0] <= both[0] <= both[1] <= wide[1] <= b,
            "stress interval did not enclose the original")
    r = answer["range"]
    require((r["min"], r["max"], r["count"]) == (*both, n), "CLI disagrees")
    for atoms, target in zip(answer["examples"], sorted(set(both)), strict=True):
        witness(atoms, target, edges, counts, total, t)

    estimate = a if right is None else a + (b - a) * (t - left) / (right - left)

    def verdict(interval):
        low, high = interval
        needed = (ceil(Q(n * p, 1000)) for p in GOALS)
        return "".join("P" if low >= k else "F" if high < k else "?" for k in needed)

    place = "first" if not i else "last" if right is None else "inside"
    occupancy = "empty" if a == b else "both" if a < withheld < b else "one"
    methods = [(withheld, withheld), (estimate, estimate), buckets, alone, intersect, both, wide]
    # A second common rule compares the estimated fraction directly to
    # the target. Rounding up the required count first can change a verdict.
    share = "".join("P" if 1000 * estimate >= n * p else "F" for p in GOALS)
    truth, linear, *intervals = map(verdict, methods)
    return place, occupancy, truth, linear, share, *intervals, int(both[0] == both[1])


def evaluate(exe, rows):
    require(rows, "empty study")
    by_threshold = defaultdict(list)
    for j, row in enumerate(rows):
        n = row["count"]
        require(type(n) is int and 0 < n <= 2**53 // 1000, "need 0 < count <= 2^53/1000")
        require(len(row["bounds"]) >= 3, "include at least two finite cuts and +Inf")
        for i, t in enumerate(row["bounds"][:-1]):
            by_threshold[t].append((j, i))
    # Validate the full schema and sum compatibility before removing any fields.
    require(len(estimates(exe, rows, "0")) == len(rows), "input validation failed")
    records = []
    for threshold, indices in by_threshold.items():
        masked = []
        for j, i in indices:
            item = dict(rows[j])
            for name in ("bounds", "cumulative"):
                item[name] = item[name][:i] + item[name][i + 1:]
            masked.append(item)
        results = estimates(exe, masked, threshold)
        for number, ((j, i), out) in enumerate(zip(indices, results, strict=True)):
            require(out["id"] == str(number), "row order changed")
            source = rows[j].get("source")
            name = source if source in DEMOS else "local"
            try:
                details = trial(rows[j], i, out)
            except ValueError as err:
                raise ValueError(f"series {j + 1}, cut {i + 1}: {err}") from err
            records.append((name, j + 1, i + 1, *details))
    return sorted(records, key=lambda r: r[1:3])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path, help="trusted local bucketbracket executable")
    parser.add_argument("snapshots", type=Path, help="trusted JSON Lines file")
    args = parser.parse_args()
    rows = []
    with args.snapshots.open(encoding="utf-8") as stream:
        for line in stream:
            if line.strip():
                raw = json.loads(line)
                row = {key: raw[key] for key in ("bounds", "cumulative", "count", "sum_text")}
                row["source"] = raw.get("source")
                rows.append(row)
    records = evaluate(args.binary.resolve(strict=True), rows)
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(COLUMNS)
    writer.writerows(records)


if __name__ == "__main__":
    main()
