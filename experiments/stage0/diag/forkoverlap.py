"""Counts MT-planned cloud fork jobs that overlap a cloud main call of the same session.

Usage: python diag/forkoverlap.py <ledger.jsonl>...
A call spans [ts - latency_ms - wait_ms, ts]. Fork calls less than 2 s apart form one job.
A retried call's row carries only its last attempt's latency, so its earlier attempts
fall outside the span; the script prints how many rows were retried, by role.
"""
import json, sys
from datetime import datetime, timedelta
from collections import defaultdict
def ts(s):
    s = s.rstrip("Z")
    if "." in s:
        a, b = s.split("."); s = a + "." + b[:6].ljust(6, "0")
    return datetime.fromisoformat(s)
for path in sys.argv[1:]:
    rows = [json.loads(l) for l in open(path, encoding="utf-8") if l.strip()]
    roles = defaultdict(int)
    retried = defaultdict(int)
    by = defaultdict(lambda: {"main": [], "fork": []})
    for r in rows:
        if r.get("arm") != "MT-planned" or r.get("side") != "cloud":
            continue
        roles[r["role"]] += 1
        if r.get("attempt", 1) > 1:
            retried[r["role"]] += 1
        end = ts(r["ts"]); start = end - timedelta(milliseconds=r.get("latency_ms", 0) + r.get("wait_ms", 0))
        k = "fork" if "fork" in r["role"] else ("main" if r["role"] == "main" else None)
        if k:
            by[r["session"]][k].append((start, end))
    calls_overlap = jobs = jobs_overlap = 0
    for s, d in by.items():
        forks = sorted(d["fork"]); mains = d["main"]
        for fs, fe in forks:
            if any(ms < fe and fs < me for ms, me in mains):
                calls_overlap += 1
        cl = []
        for fs, fe in forks:  # cluster fork calls into jobs: overlapping or <2s apart
            if cl and fs <= cl[-1][1] + timedelta(seconds=2):
                cl[-1][1] = max(cl[-1][1], fe)
            else:
                cl.append([fs, fe])
        jobs += len(cl)
        jobs_overlap += sum(1 for js, je in cl if any(ms < je and js < me for ms, me in mains))
    print(path.replace("\\", "/").split("runs/")[-1], dict(roles), "retried:", dict(retried), "fork calls overlapping a main call:", calls_overlap, "| jobs:", jobs, "overlapping a main call:", jobs_overlap)
