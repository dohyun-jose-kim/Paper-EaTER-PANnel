"""Objective checks for one run's output.md against protocol v0.1.4 to v0.1.6 and the PDF text layer.
Prompts p010 and later (protocol v0.1.6) expect a tenth section, `10. VERBATIM-NOISE` (D17, D18).

usage: python3 check.py RUN_DIR TEXT_LAYER.md   -> writes RUN_DIR/check.json
No model is used. The checks are proxies, not a full judgement.
"""
import json
import os
import re
import sys
import unicodedata

SECTIONS = ["01. Bibliographic Metadata", "02. Abstract", "03. Figures & Tables", "04. Main Text",
            "05. Conclusion", "06. Resources", "07. Declarations", "08. References",
            "09. Supplementary Materials"]
SECTION_10 = "10. VERBATIM-NOISE"
META_FIELDS = {"title", "authors", "affiliations", "corresponding_authors", "journal", "publisher",
               "publication_date", "volume", "issue", "pages_or_article_number", "doi", "keywords",
               "article_type", "language"}
N = 8  # word n-gram size for verbatim overlap


def words(s):
    # Fold ligatures (U+FB01 fi etc.), accents and soft hyphens so that text-layer
    # artifacts do not count as mismatches.
    s = unicodedata.normalize("NFKD", s.replace("\u00ad", ""))
    s = "".join(c for c in s if not unicodedata.combining(c))
    s = re.sub(r"</?(?:sup|sub|i|b|em|strong|br)\s*/?>", "", s, flags=re.I)  # inline HTML markup
    s = re.sub(r"-\n(?=[a-z])", "", s)  # join hyphenated line breaks
    # Split letter-digit runs so "genomics1,2" and "genomics^1,2^" tokenize alike.
    return re.findall(r"[a-z]+|[0-9]+", s.lower())


def grams(ws):
    return {tuple(ws[i:i + N]) for i in range(len(ws) - N + 1)}


def split_sections(md):
    parts, cur, buf = {}, None, []
    for line in md.splitlines():
        m = re.match(r"^## (.+?)\s*$", line)
        if m:
            if cur is not None:
                parts[cur] = "\n".join(buf)
            cur, buf = m.group(1), []
        elif cur is not None:
            buf.append(line)
    if cur is not None:
        parts[cur] = "\n".join(buf)
    return parts


def prompt_number(run_dir):
    try:
        m = re.search(r"^prompt=p(\d+)", open(f"{run_dir}/run.meta").read(), re.M)
    except OSError:
        return 0
    return int(m.group(1)) if m else 0


def main(run_dir, text_path):
    global SECTIONS
    if prompt_number(run_dir) >= 10 and SECTION_10 not in SECTIONS:
        SECTIONS = SECTIONS + [SECTION_10]
    md = open(f"{run_dir}/output.md", encoding="utf-8", errors="replace").read()
    text = open(text_path, encoding="utf-8", errors="replace").read()
    r = {"chars": len(md)}
    fence = re.compile(r"```json\s*\n(.*?)\n```", re.S)
    no_code = re.sub(r"````.*?````|```.*?```", "", md, flags=re.S)

    h1 = [l for l in no_code.splitlines() if re.match(r"^# ", l)]
    h2 = [m.group(1).strip() for m in re.finditer(r"^## (.+)$", no_code, re.M)]
    r["h1_count"] = len(h1)
    r["h2_found"] = h2
    r["skeleton_ok"] = h2 == SECTIONS and len(h1) == 1
    r["h7plus"] = len(re.findall(r"^#{7,} ", no_code, re.M))

    blocks = fence.findall(md)
    bad = 0
    for b in blocks:
        try:
            json.loads(b)
        except Exception:
            bad += 1
    r["json_blocks"], r["json_bad"] = len(blocks), bad

    secs = split_sections(md)
    meta = fence.findall(secs.get(SECTIONS[0], ""))
    try:
        mobj = json.loads(meta[0]) if meta else {}
    except Exception:
        mobj = {}
    r["meta_missing"] = sorted(META_FIELDS - set(mobj))
    r["meta_extra"] = sorted(set(mobj) - META_FIELDS)
    r["meta_language"] = mobj.get("language", "MISSING")

    # Figures and tables: expected labels from caption-like lines in the text layer.
    cap = re.compile(r"^(?:Fig\.|Figure|Table|Extended Data Fig\.|Extended Data Table|Box)\s*(\d+)\s*(?:\||:|\.|\s)", re.M)
    exp = set()
    for m in cap.finditer(text):
        kind = m.group(0).split()[0].rstrip(".")
        kind = {"Fig": "Fig", "Figure": "Fig"}.get(kind, kind)
        if m.group(0).startswith("Extended"):
            kind = "ED" + ("Table" if "Table" in m.group(0) else "Fig")
        exp.add(f"{kind}{m.group(1)}")
    s03 = secs.get(SECTIONS[2], "")
    entries = re.findall(r"^### (.+)$", s03, re.M)
    got = set()
    for e in entries:
        m = re.match(r"(Extended Data )?(Fig\.?|Figure|Table)\s*(\d+)", e.strip())
        if m:
            kind = "Table" if m.group(2) == "Table" else "Fig"
            got.add(("ED" if m.group(1) else "") + kind + m.group(3))
    # expect.json "extended_data_any_section": true -> Extended Data entries in 09 count too (protocol gap: 03 or 09).
    xp = os.path.join(os.path.dirname(text_path), "expect.json")
    if os.path.exists(xp) and json.load(open(xp)).get("extended_data_any_section"):
        for m in re.finditer(r"^#{3,6} Extended Data (Fig\.?|Figure|Table)\s*(\d+)", secs.get(SECTIONS[8], ""), re.M):
            got.add("ED" + ("Table" if m.group(1) == "Table" else "Fig") + m.group(2))
    r["fig_tab_expected"] = sorted(x for x in exp if not x.startswith("Box"))
    r["fig_tab_entries"] = entries
    r["fig_tab_missing"] = sorted(x for x in exp if not x.startswith("Box") and x not in got)
    r["s03_json"] = len(fence.findall(s03))
    r["s03_images"] = len(re.findall(r"!\[[^\]]*\]\([^)]+\)", s03))
    r["s03_caption_heads"] = len(re.findall(r"^#### Original Caption", s03, re.M))

    # Verbatim overlap with the text layer (body text only).
    body = re.sub(r"```.*?```", "", md, flags=re.S)
    body = re.sub(r"^#+ .*$|!\[[^\]]*\]\([^)]+\)", "", body, flags=re.M)
    tg, og = grams(words(re.sub(r"<!-- page \d+ -->", "", text))), grams(words(body))
    inter = len(tg & og)
    r["recall_8gram"] = round(inter / len(tg), 3) if tg else 0
    r["precision_8gram"] = round(inter / len(og), 3) if og else 0

    s08 = secs.get(SECTIONS[7], "")
    r["ref_entries"] = len([l for l in s08.splitlines() if l.strip()])
    r["ref_blank_separated"] = bool(re.search(r"\S\n\n\S", s08)) and not re.search(r"^\S.*\n\S", s08.strip(), re.M)
    r["empty_sections"] = [s for s in SECTIONS if not secs.get(s, "").strip()]
    # Protocol gate (binary). Per-paper expectations come from inputs/<paper>/expect.json.
    exp_path = os.path.join(os.path.dirname(text_path), "expect.json")
    must = json.load(open(exp_path))["must_nonempty"] if os.path.exists(exp_path) else []
    fails = []
    if not r["skeleton_ok"]: fails.append("skeleton")
    if bad: fails.append("json_bad")
    if r["meta_missing"]: fails.append("meta_missing")
    if r["fig_tab_missing"]: fails.append("fig_tab_missing")
    fails += [f"empty:{s[:2]}" for s in must if s in r["empty_sections"]]
    r["gate_fail"], r["gate_ok"] = fails, not fails
    r["summary"] = (f"gate={'ok' if r['gate_ok'] else ','.join(r['gate_fail'])} skel={'ok' if r['skeleton_ok'] else 'BAD'} json_bad={bad} "
                    f"figmiss={len(r['fig_tab_missing'])}/{len(r['fig_tab_expected'])} "
                    f"R={r['recall_8gram']} P={r['precision_8gram']} refs={r['ref_entries']}")
    json.dump(r, open(f"{run_dir}/check.json", "w"), indent=2, ensure_ascii=False)
    print(r["summary"])


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
