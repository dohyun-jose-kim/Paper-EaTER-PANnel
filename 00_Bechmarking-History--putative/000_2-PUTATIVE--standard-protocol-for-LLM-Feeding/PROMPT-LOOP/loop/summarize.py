"""Summarize one round for the optimizer: scores/<pver>-<role>.tsv and scores/<pver>-<role>-fixes.md.

usage: [JTAG=tag] python3 summarize.py PVER ROLE [REP=1]
Decision per track (GOAL.md): GO when every paper passes the protocol gate and has 0 verified critical issues.
R/P are a regression alarm only (drop > 0.05 against the previous prompt version on the same track and paper).
"""
import glob
import json
import os
import sys

L = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
pver, role = sys.argv[1], sys.argv[2]
rep = sys.argv[3] if len(sys.argv) > 3 else "1"
jt = os.environ.get("JTAG", "")  # read judge-<JTAG>.json / verify-<JTAG>.json (e.g. a calibration judge)
js = f"-{jt}" if jt else ""
tag = f"{pver}-{role}" + ("" if rep == "1" else f"-r{rep}") + js
papers = [l.split("\t")[0] for l in open(f"{L}/inputs/split.tsv").read().splitlines() if l.split("\t")[1] == role]


def latest(track, pv, paper, r=None):
    d = sorted(glob.glob(f"{L}/runs/*__{track}-{pv}__{paper}__r{r or rep if pv == pver else '1'}"))
    return d[-1] if d else None


def load(path):
    try:
        return json.load(open(path))
    except Exception:
        return None


def prev_pver(track, paper):
    pvs = sorted({os.path.basename(d).split("__")[1].split("-", 1)[1] for d in glob.glob(f"{L}/runs/*__{track}-p*__{paper}__r*")})
    pvs = [p for p in pvs if p < pver]
    return pvs[-1] if pvs else None


rows, fixes, decision = [], [], {}
for t in os.environ.get("TRACKS", "codex agy").split():
    ok_all = True
    for p in papers:
        R = latest(t, pver, p)
        if not R:
            rows.append([t, p, "NO RUN"] + [""] * 6); ok_all = False; continue
        c = load(f"{R}/check.json") or {}
        v = (load(f"{R}/verify{js}.json") or {}).get("summary", {})
        j = load(f"{R}/judge{js}.json") or {}
        alarm = ""
        pp = prev_pver(t, p)
        if pp and latest(t, pp, p):
            c0 = load(f"{latest(t, pp, p)}/check.json") or {}
            for k in ("recall_8gram", "precision_8gram"):
                if k in c and k in c0 and c[k] < c0[k] - 0.05:
                    alarm += f"{k[0].upper()}-drop "
        cv = v.get("critical_verified")
        ok = bool(c.get("gate_ok")) and cv == 0
        ok_all &= ok
        rows.append([t, p, "ok" if c.get("gate_ok") else ",".join(c.get("gate_fail", ["?"])),
                     c.get("recall_8gram", ""), c.get("precision_8gram", ""),
                     ("NO-OUTPUT" if not c else "JUDGE-FAIL") if cv is None else cv, v.get("critical_unverified", ""), v.get("minor_verified", ""), alarm.strip()])
        vs = (load(f"{R}/verify{js}.json") or {}).get("issues", [])
        for it, vv in zip(j.get("issues", []), vs):
            if vv["verified"] and it["severity"] == "critical":
                fixes.append(f"- [{t}/{p}] {it['type']} · {it['section'][:30]} · x{it.get('count', 1)}: "
                             f"{it['problem'][:220]} | FIX: {it['prompt_fix'][:220]}")
        for g in c.get("gate_fail", []):
            fixes.append(f"- [{t}/{p}] gate · {g}")
    decision[t] = "GO" if ok_all else "NO-GO"

os.makedirs(f"{L}/scores", exist_ok=True)
hdr = ["track", "paper", "gate", "R", "P", "crit_verified", "crit_unverified", "minor", "alarm"]
with open(f"{L}/scores/{tag}.tsv", "w") as f:
    f.write("\t".join(hdr) + "\n")
    for r in rows:
        f.write("\t".join(map(str, r)) + "\n")
with open(f"{L}/scores/{tag}-fixes.md", "w") as f:
    f.write(f"# {tag}: verified critical issues and gate failures\n\n" + "\n".join(fixes) + "\n")
with open(f"{L}/scores/rounds.tsv", "a") as f:
    f.write(f"{tag}\t{role}\t" + "\t".join(f"{t}={d}" for t, d in decision.items()) + "\n")
w = [max(len(str(x)) for x in col) for col in zip(hdr, *rows)]
for r in [hdr] + rows:
    print("  ".join(str(x).ljust(n) for x, n in zip(r, w)))
print("DECISION", " ".join(f"{t}={d}" for t, d in decision.items()), f"| fixes: {len(fixes)} lines -> scores/{tag}-fixes.md")
