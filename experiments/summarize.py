"""Count decisions, abstentions and interpolation mistakes in a holdout CSV."""

import argparse
from collections import Counter, defaultdict
import csv
from pathlib import Path
import re

from holdout import COLUMNS, DEMOS, GOALS, require

METHODS = ("buckets", "sum_only", "intersection", "joint", "stress")


def check(row):
    """Check ordering of goals and logical relations among the verdicts."""
    require(None not in row and None not in row.values(), "wrong number of columns")
    require(row["source"] in (*DEMOS, "local"), "unexpected source")
    require(row["place"] in ("first", "inside", "last"), "unexpected cut position")
    require(row["occupancy"] in ("empty", "one", "both"), "unexpected occupancy")
    require(row["singleton"] in ("0", "1"), "unexpected singleton flag")
    for key in ("truth", "linear", "share", *METHODS):
        s = row[key]
        pattern = r"P*F*" if key in ("truth", "linear", "share") else r"P*\?*F*"
        require(len(s) == len(GOALS) and re.fullmatch(pattern, s), f"invalid {key}")
    if row["singleton"] == "1":
        require("?" not in row["joint"], "exact count left a question open")
    if row["occupancy"] == "empty":
        require(row["singleton"] == "1" and row["buckets"] == row["truth"],
                "empty merged bucket must give an exact count")
    for i, actual in enumerate(row["truth"]):
        require(row["linear"][i] == "F" or row["share"][i] == "P",
                "raising the required count cannot make a pass easier")
        for method in METHODS:
            require(row[method][i] in (actual, "?"), f"wrong {method} verdict")
        simpler = {row[name][i] for name in ("buckets", "sum_only")}
        expect = actual if actual in simpler else "?"
        require(row["intersection"][i] == expect, "wrong intersection")
        if expect != "?" or row["stress"][i] != "?":
            require(row["joint"][i] == actual, "lost a known verdict")


def add(out, row):
    out["cuts"] += 1
    out["exact"] += int(row["singleton"])
    for i, actual in enumerate(row["truth"]):
        out["questions"] += 1
        for method in METHODS:
            out[method] += row[method][i] != "?"
        if row["buckets"][i] == "?" and actual == "F":
            out["open_failures"] += 1
            out["intersection_fails"] += row["intersection"][i] == "F"
            out["joint_fails"] += row["joint"][i] == "F"
        if row["share"][i] != actual:
            out["share_wrong"] += 1
            out["share_fp" if actual == "F" else "share_fn"] += 1
            out["share_resolved"] += row["joint"][i] != "?"
        if row["linear"][i] != actual:
            out["wrong"] += 1
            out["false_pass" if actual == "F" else "false_fail"] += 1
            out["resolved"] += row["joint"][i] != "?"
            out["sum_resolved"] += row["sum_only"][i] != "?"
            out["intersection_resolved"] += row["intersection"][i] != "?"
            out["false_pass_resolved"] += actual == "F" and row["joint"][i] != "?"
    out["extra_cuts"] += row["intersection"] != row["joint"]


def summarize(path):
    groups = defaultdict(Counter)
    sources = {}
    extra, corrected = set(), set()
    seen = set()
    with path.open(encoding="utf-8", newline="") as stream:
        reader = csv.DictReader(stream)
        require(reader.fieldnames == list(COLUMNS), "unexpected CSV schema")
        for r in reader:
            check(r)
            source = r["source"]
            series, cut = int(r["series"]), int(r["cut"])
            require(series > 0 and cut > 0 and (series, cut) not in seen, "bad cut ID")
            require(sources.setdefault(series, source) == source, "series changed source")
            seen.add((series, cut))
            if source in ("local", "promlabs-demo"):
                add(groups[source], r)
                continue
            for i, (simple, joint) in enumerate(zip(r["intersection"], r["joint"])):
                if simple == "?" and joint != "?":
                    extra.add(series)
                    if r["linear"][i] != joint:
                        corrected.add(series)
            add(groups["demo"], r)
            add(groups[source], r)
            if r["occupancy"] != "empty":
                add(groups["occupied"], r)
                add(groups["occupied-" + r["place"]], r)
                add(groups[r["place"] + "-" + r["occupancy"]], r)
    require(seen, "empty study")
    return sources, groups, extra, corrected


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("csv", type=Path)
    args = parser.parse_args()
    sources, groups, extra, corrected = summarize(args.csv)
    print("Series by source", *sorted(Counter(sources.values()).items()))
    keys = ("cuts", "questions", *METHODS, "exact", "wrong", "false_pass",
            "false_fail", "resolved", "share_wrong", "share_fp",
            "share_fn", "share_resolved", "sum_resolved", "intersection_resolved",
            "false_pass_resolved", "extra_cuts",
            "open_failures", "intersection_fails", "joint_fails")
    if "demo" in groups:
        print("Demo series with extra decisions", len(extra),
              "including extra interpolation corrections", len(corrected))
    print("group", *keys)
    for name, totals in sorted(groups.items()):
        print(name, *(totals[key] for key in keys))


if __name__ == "__main__":
    main()
