"""Verify the evidence quotes in RUN_DIR/judge.json against the files; write RUN_DIR/verify.json.

usage: python3 verify_judge.py RUN_DIR [TAG]   (TAG reads judge-TAG.json, writes verify-TAG.json)
The text layer is used only to confirm that a quoted PDF passage exists. It is not a target.
"""
import importlib.util
import json
import os
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
spec = importlib.util.spec_from_file_location("check", f"{HERE}/check.py")
check = importlib.util.module_from_spec(spec)
spec.loader.exec_module(check)


def found(quote, doc_words, doc_grams):
    """Fraction of the quote found in the document (8-gram share; exact run for short quotes)."""
    q = check.words(quote)
    if not q:
        return None
    if len(q) < check.N:
        s = " " + " ".join(q) + " "
        return 1.0 if s in " " + " ".join(doc_words) + " " else 0.0
    qg = [tuple(q[i:i + check.N]) for i in range(len(q) - check.N + 1)]
    return sum(g in doc_grams for g in qg) / len(qg)


def main(run_dir, tag=""):
    sfx = f"-{tag}" if tag else ""
    meta = dict(l.split("=", 1) for l in open(f"{run_dir}/run.meta").read().splitlines() if "=" in l and " " not in l)
    paper_dir = os.path.join(os.path.dirname(HERE), "inputs", meta["paper"])
    pdf_w = check.words(open(f"{paper_dir}/text.md", encoding="utf-8").read())
    out_w = check.words(open(f"{run_dir}/output.md", encoding="utf-8").read())
    pdf_g, out_g = set(check.grams(pdf_w)), set(check.grams(out_w))
    judge = json.load(open(f"{run_dir}/judge{sfx}.json"))
    res = []
    for i, it in enumerate(judge.get("issues", [])):
        fp = found(it["pdf_quote"], pdf_w, pdf_g)
        fo = found(it["output_quote"], out_w, out_g)
        fpo = found(it["pdf_quote"], out_w, out_g)   # is the PDF passage present in the output?
        fop = found(it["output_quote"], pdf_w, pdf_g)  # is the output passage present in the PDF?
        t, ok, why = it["type"], False, ""
        if t == "omission":
            ok = fp is not None and fp >= 0.8 and (fpo or 0) < 0.5 and (fo is None or fo >= 0.8)
            why = "pdf quote found, absent from output" if ok else "pdf quote not found or present in output"
        elif t == "addition":
            ok = fo is not None and fo >= 0.8
            why = ("output quote found; " + ("also in PDF (furniture or duplicate)" if (fop or 0) >= 0.8 else "not in PDF")) if ok else "output quote not found"
        elif t == "alteration":
            ok = fp is not None and fp >= 0.8 and fo is not None and fo >= 0.8 and check.words(it["pdf_quote"]) != check.words(it["output_quote"])
            why = "both quotes found and differ" if ok else "quote not found or identical"
        else:  # misplacement, protocol
            ok = (fo is None or fo >= 0.8) and (fp is None or fp >= 0.8) and not (fo is None and fp is None and it["section"] == "")
            why = "quotes found" if ok else "quote not found"
        res.append({"i": i, "type": t, "severity": it["severity"], "section": it["section"], "count": it.get("count", 1),
                    "verified": ok, "why": why, "pdf_found": fp, "output_found": fo})
    crit = [r for r in res if r["severity"] == "critical"]
    summary = {"issues": len(res), "critical": len(crit),
               "critical_verified": sum(r["verified"] for r in crit),
               "critical_verified_occurrences": sum(r["count"] for r in crit if r["verified"]),
               "critical_unverified": sum(not r["verified"] for r in crit),
               "minor_verified": sum(r["verified"] for r in res if r["severity"] == "minor")}
    json.dump({"summary": summary, "issues": res}, open(f"{run_dir}/verify{sfx}.json", "w"), indent=2)
    print(json.dumps(summary))


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2] if len(sys.argv) > 2 else "")
