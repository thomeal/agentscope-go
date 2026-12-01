"""Counts that Amendment 24 reports beside its readings, and does not read.

    python -I amendment24.py handovers <run dir> [<arm>]
    python -I amendment24.py builds <run dir>
    python -I amendment24.py names <run dir> <turns.json>

handovers: the arm's handovers from the cloud to the edge, from the ledger rows
of the scored attempts (an attempt a stop interrupted is left out). A
handover is a local main call after a cloud main call. It is "with fork" when
the cloud forked (`thread_fork`, or the prototype's `fork_b`) since the edge's
last main call. `thread_fork` books peer summaries and the cloud's own notes
alike, so "no fork" is a lower bound on handovers without a new peer summary.
The counts are split by whether the session compiled when the scripted turns
ended.

builds: the sessions whose code did not compile when the scripted turns
ended (`s2.first` in the row), by kind, the first that applies:
  own code   an error in a file the session wrote (not the hidden test file)
  name       a name the code lacks (`undefined`, `has no field or method`)
  signature  any other error at a hidden test's line: a signature or type
  other      no compile error line

names: for the same sessions, the names a hidden test calls that the build
reports missing or mismatched, once per session, and how many turns before
the end a turn first asked for each. turns.json comes from diag/turns.
"""
import collections
import json
import os
import re
import sys
from datetime import datetime

HIDDEN = "zz_hidden_test.go"
ERROR = re.compile(r"^(?P<file>[^\s:][^:]*\.go):\d+:\d+: (?P<msg>.*)$")


def ts(s):
    s = s.replace("Z", "+00:00")
    m = re.match(r"^(.*?)(?:\.(\d+))?([+-]\d\d:\d\d)?$", s)
    frac = "." + m.group(2)[:6].ljust(6, "0") if m.group(2) else ""
    return datetime.fromisoformat(m.group(1) + frac + (m.group(3) or ""))


def rows(path):
    with open(path, encoding="utf-8") as f:
        for line in f:
            if line.strip():
                yield json.loads(line)


def compiled(run, arm):
    """The arm's session -> whether its code compiled when the scripted turns
    ended. Sessions are named by task and repeat, alike in every arm."""
    return {r["session"]: not (r.get("s2") or {}).get("first")
            for r in rows(os.path.join(run, "scores.jsonl")) if r.get("arm") == arm}


def started(run, arm):
    """The arm's session -> when its scored attempt started. Ledger rows before
    it belong to an attempt a stop interrupted and the resumed run ran again,
    which report.Load leaves out too."""
    return {r["session"]: ts(r["started"])
            for r in rows(os.path.join(run, "scores.jsonl")) if r.get("arm") == arm and r.get("started")}


def handovers(run, arm):
    by = collections.defaultdict(list)
    since = started(run, arm)
    for r in rows(os.path.join(run, "ledger.jsonl")):
        if r.get("arm") == arm and not (r["session"] in since and ts(r["ts"]) < since[r["session"]]):
            by[r["session"]].append(r)
    ok = compiled(run, arm)
    groups = collections.defaultdict(collections.Counter)
    for session, rs in by.items():
        rs.sort(key=lambda r: ts(r["ts"]))
        side, forks = None, 0
        c = groups["compiled" if ok.get(session, True) else "did not compile"]
        c["sessions"] += 1
        for r in rs:
            if r["role"] in ("thread_fork", "fork_b"):
                forks += 1
                continue
            if r["role"] != "main":
                continue
            if r["side"] == "local" and side == "cloud":
                c["handovers"] += 1
                c["with fork" if forks else "no fork"] += 1
            if r["side"] == "local":
                forks = 0
            side = r["side"]
    total = collections.Counter()
    for name, c in sorted(groups.items()):
        total.update(c)
        print(arm, name, dict(c), share(c))
    print(arm, "all", dict(total), share(total))


def share(c):
    return f"no-fork share {c['no fork'] / c['handovers']:.0%}" if c["handovers"] else ""


def kind(output):
    errors = []
    for line in output.splitlines():
        m = ERROR.match(line.strip())
        if m:
            errors.append((os.path.basename(m.group("file").replace("\\", "/")), m.group("msg")))
    if not errors:
        return "other"
    if any(f != HIDDEN for f, _ in errors):
        return "own code"
    if any("undefined" in msg or "has no field or method" in msg for _, msg in errors):
        return "name"
    return "signature"


def builds(run):
    kinds = collections.defaultdict(collections.Counter)
    for r in rows(os.path.join(run, "scores.jsonl")):
        first = (r.get("s2") or {}).get("first")
        if r.get("arm") and first:
            kinds[r["arm"]][kind(first.get("build_output", ""))] += 1
    for arm, c in sorted(kinds.items()):
        print(arm, sum(c.values()), dict(c))


# A name in a hidden test's error line. For a call, the last identifier: the
# function, not its package or receiver.
NAME_PATTERNS = [
    re.compile(r"undefined: \w+\.(\w+)"),
    re.compile(r"\.(\w+) undefined"),
    re.compile(r"in call to (?:\w+\.)*(\w+)\b"),
    re.compile(r"argument to (?:\w+\.)*(\w+)\b"),
    re.compile(r"unknown field (\w+)"),
    re.compile(r"(\w+) \(value of type"),
]


def missing_names(output):
    found = []
    for line in output.splitlines():
        if HIDDEN not in line:
            continue
        for p in NAME_PATTERNS:
            m = p.search(line)
            if m:
                found.append(m.group(1))
                break
    return list(dict.fromkeys(found))


def names(run, turns_path):
    with open(turns_path, encoding="utf-8") as f:
        turns = json.load(f)
    per = collections.defaultdict(collections.Counter)
    for r in rows(os.path.join(run, "scores.jsonl")):
        first = (r.get("s2") or {}).get("first")
        if not r.get("arm") or not first:
            continue
        c = per[r["arm"]]
        found = missing_names(first.get("build_output", ""))
        c["sessions"] += 1
        c["at a hidden test"] += 1 if found else 0
        task = turns[r["session"].split("~r")[0]]
        for name in found:
            c["names"] += 1
            asked = next((t for t in task if re.search(r"\b" + re.escape(name) + r"\b", t["User"])), None)
            if asked is None:
                continue
            c["asked in a turn"] += 1
            if len(task) - 1 - asked["Index"] > 10:
                c["asked >10 turns before the end"] += 1
    for arm, c in sorted(per.items()):
        print(arm, dict(c))


def main(argv):
    if len(argv) >= 2 and argv[0] == "handovers":
        handovers(argv[1], argv[2] if len(argv) > 2 else "MT-planned")
    elif len(argv) == 2 and argv[0] == "builds":
        builds(argv[1])
    elif len(argv) == 3 and argv[0] == "names":
        names(argv[1], argv[2])
    else:
        sys.exit(__doc__)


if __name__ == "__main__":
    main(sys.argv[1:])
