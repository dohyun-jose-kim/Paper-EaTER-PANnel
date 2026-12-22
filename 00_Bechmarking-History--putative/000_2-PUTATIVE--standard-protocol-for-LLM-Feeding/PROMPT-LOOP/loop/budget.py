"""Quota gate for one agy call. Keeps every limit of the pool at or above the floor after the call.

usage: python3 budget.py POOL(gemini|claudegpt) KIND(judge|worker) [N=1] [FLOOR=5]
exit 0: go. exit 1: STOP (weekly limit would fall below the floor).
exit 4: WAIT (only the 5-hour limit is short); prints the seconds until its reset.
Per-call costs are measured estimates (scores/usage.tsv, 2026-12-15), rounded up.
"""
import datetime as dt
import re
import subprocess
import sys

COST = {("gemini", "judge"): (2.5, 10), ("gemini", "worker"): (1, 3),
        ("claudegpt", "judge"): (13, 30), ("claudegpt", "worker"): (5, 15)}
pool, kind = sys.argv[1], sys.argv[2]
n = int(sys.argv[3]) if len(sys.argv) > 3 else 1
floor = float(sys.argv[4]) if len(sys.argv) > 4 else 5
cw, ch = (c * n for c in COST[(pool, kind)])
name = {"gemini": "Gemini Models", "claudegpt": "Claude and GPT models"}[pool]
out = subprocess.run([f"{__import__('os').path.expanduser('~')}/.local/bin/agy", "usage"], capture_output=True, text=True).stdout
lim = {}
for line in out.splitlines():
    f = line.split("\t")
    if len(f) >= 3 and f[0] == name:
        lim["week" if "Weekly" in f[1] else "5h"] = (int(f[2].rstrip("%")), f[3] if len(f) > 3 else "")
if "week" not in lim or "5h" not in lim:
    print("budget: cannot read agy usage"); sys.exit(1)
w, h = lim["week"][0], lim["5h"][0]
print(f"budget {pool}/{kind} x{n}: week {w}% - {cw} ; 5h {h}% - {ch} ; floor {floor}%")
if w - cw < floor:
    print("STOP: weekly limit would fall below the floor"); sys.exit(1)
if h - ch < floor:
    reset = lim["5h"][1]
    secs = 1800
    if reset:
        t = dt.datetime.fromisoformat(reset.replace("Z", "+00:00"))
        secs = max(60, int((t - dt.datetime.now(dt.timezone.utc)).total_seconds()) + 120)
    print(f"WAIT {secs}"); sys.exit(4)
sys.exit(0)
