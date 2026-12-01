"""Amendment 24's examination beyond its readings, which Amendment 25 repeats.
Counts only, not a reading.

    python -I examine.py <run dir> <turns.json>

For each scheme: the means after and before repairs; the sessions that compiled
after repairs and their mean; the kinds (as in amendment24.py builds) of the
sessions still failing after repairs; repairs on the tasks whose last scripted
turn is the edge's, how many started and how many compiled after; and the
sessions that failed in their own code when the scripted turns ended and still
did not compile after repairs, with their compressions, lossy events and
replies at the iteration limit against the other sessions'. turns.json comes
from diag/turns. The run dir holds one scored row per session: for a run with
a rerun, a copy with the rerun's rows in place of the ones they replace.
"""
import collections
import json
import os
import re
import sys

run, turns_path = sys.argv[1], sys.argv[2]
turns = json.load(open(turns_path, encoding="utf-8"))
rows = [json.loads(l) for l in open(os.path.join(run, "scores.jsonl"), encoding="utf-8") if l.strip()]
ERR = re.compile(r"^(?P<file>[^\s:][^:]*\.go):\d+:\d+: (?P<msg>.*)$")


def kind(o):
    e = []
    for l in (o or "").splitlines():
        m = ERR.match(l.strip())
        if m:
            e.append((os.path.basename(m.group("file").replace("\\", "/")), m.group("msg")))
    if not e:
        return "other"
    if any(f != "zz_hidden_test.go" for f, _ in e):
        return "own code"
    if any("undefined" in m or "has no field or method" in m for _, m in e):
        return "name"
    return "signature"


def task(r):
    return r["session"].split("~")[0]


def first(r):
    f = r["s2"].get("first")
    if f:
        return f["passed"] / f["total"] if f["total"] > 0 else 0.0
    return r["retention"]


def mean(xs):
    return sum(xs) / len(xs) if xs else float("nan")


arms = ["MT-planned", "A4", "A3-8K-own"]
edge_tasks = {t for t, v in turns.items() if v and v[-1]["Owner"] == "local"}
by = collections.defaultdict(list)
for r in rows:
    by[r["arm"]].append(r)
for a in arms:
    rs = by[a]
    ok = [r for r in rs if not r["s2"]["build_failed"]]
    bad_end = [r for r in rs if r["s2"].get("first")]
    print(f"{a}: n {len(rs)}, after {100*mean([r['retention'] for r in rs]):.1f}, before {100*mean([first(r) for r in rs]):.1f}, "
          f"no build at turns end {len(bad_end)}, still after repairs {len(rs)-len(ok)}")
    print(f"  compiled after repairs: {len(ok)} at {100*mean([r['retention'] for r in ok]):.1f}")
    final = collections.Counter(kind(r["s2"].get("build_output", "")) for r in rs if r["s2"]["build_failed"])
    print("  final kinds", dict(final))
    er = [r for r in rs if task(r) in edge_tasks]
    started = [r for r in er if r["s2"].get("first")]
    fixed = [r for r in started if not r["s2"]["build_failed"]]
    print(f"  edge-owned last turn: {len(er)} sessions in {len({task(r) for r in er})} tasks; repairs started {len(started)}, fixed {len(fixed)}")
    own = [r for r in rs if r["s2"].get("first") and kind(r["s2"]["first"].get("build_output", "")) == "own code" and r["s2"]["build_failed"]]
    if own:
        c = collections.Counter()
        for r in own:
            for k in ("compress", "lossy_events", "max_iters"):
                c[k] += r["counters"].get(k, 0)
        print(f"  own code at turns end and still failing: {len(own)}: {[r['session'][9:] for r in own]}, "
              f"per session {[round(c[k]/len(own),1) for k in ('compress','lossy_events','max_iters')]}, final {[kind(r['s2'].get('build_output','')) for r in own]}")
        rest = [r for r in rs if r not in own]
        print(f"  others per session {[round(mean([r['counters'].get(k,0) for r in rest]),1) for k in ('compress','lossy_events','max_iters')]}")
