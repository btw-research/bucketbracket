"""Replay independent one-request windows through the Go CLI.

Write a CSV to stdout. Input values in seconds, no workload frequencies.
"""
import csv
import json
import subprocess
import sys
from fractions import Fraction as Q

OLD_COUNT = 100_000_000
OLD_SUM = 1_000_000.0
CUT = .005
U = Q(1, 2**53)


def reading(after):
    def series(name, before, end):
        return {"metric": {"__name__": "duration_seconds_" + name},
                "values": [[0, str(before)], [15, str(end)]]}
    rows = [series("count", OLD_COUNT, OLD_COUNT + 1),
            series("sum", OLD_SUM, after)]
    return {"status": "success", "data": {"resultType": "matrix", "result": rows}}


def decide(lo, hi):
    if hi <= CUT:
        return "pass"
    if lo > CUT:
        return "fail"
    return "unknown"


def replay(binary):
    # All partial sums of this prefix are exactly representable multiples of 1/128.
    assert 72_000_000 * Q(1, 128) + 28_000_000 * Q(1, 64) == OLD_SUM
    writer = csv.writer(sys.stdout, lineterminator="\n")
    writer.writerow(["microseconds", "reported_seconds", "truth",
                     "prefix_intervals", "stored_value", "add_cutoff", "cli"])
    cmd = [binary, "-at", str(CUT), "-goal", "1", "-sum", "binary64",
           "-matrix", "duration_seconds"]
    a = Q(OLD_SUM)
    # Single observation only. This simulation and the control both
    # round to nearest, ties to even. Equality alone is inconclusive.
    reference = float(a + Q(CUT))
    old = 1 - (OLD_COUNT - 1) * U
    new = 1 - OLD_COUNT * U
    for step in range(1, 101):
        x = float(Q(step, 10_000))
        # Round the exact sum once. Check the transmitted decimal too.
        end = float(a + Q(x))
        b = Q(end)
        assert float(str(end)) == end
        baseline = decide(max(0, new*b - a/old), b/new - old*a)
        lo, hi = max(0, (1-U)*b - a), b/(1-U) - a
        assert lo <= Q(x) <= hi
        verdict = decide(lo, hi)
        simple = "pass" if end < reference else "fail" if end > reference else "unknown"
        truth = "pass" if x <= CUT else "fail"
        assert simple in (truth, "unknown")
        assert verdict in (truth, "unknown")
        data = json.dumps(reading(end)).encode()
        result = json.loads(subprocess.check_output(cmd, input=data))
        observed = result["verdict"]
        writer.writerow([step * 100, str(end), truth, baseline, verdict, simple, observed])
        assert observed == verdict


if __name__ == "__main__":
    replay(sys.argv[1])
