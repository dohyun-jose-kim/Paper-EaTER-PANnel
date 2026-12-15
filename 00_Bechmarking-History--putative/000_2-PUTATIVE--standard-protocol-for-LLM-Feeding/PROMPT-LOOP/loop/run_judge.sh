#!/bin/zsh
# usage: [JUDGE_MODEL=...] [JTAG=tag] run_judge.sh RUN_DIR [RUBRIC_VER=r002]
#   -> RUN_DIR/judge[-tag].json and verify[-tag].json
#   JUDGE_MODEL=codex      -> codex CLI (gpt-6.3-astra, medium by default; CODEX_JUDGE_EFFORT overrides); sees page images + text layer + output inline.
#                             Capped: total calls in scores/codex-judge.count < rubric/codex-judge-cap.txt (exit 5 at cap).
#   JUDGE_MODEL=<agy model> -> agy, sandboxed; reads only RUN_DIR and papers/
set -u
R=${1:A} rv=${2:-r002}
L=${0:A:h:h}
jm=${JUDGE_MODEL:-$(cat $L/rubric/judge-model.txt 2>/dev/null || echo claude-opus-5-5-high)}
sfx=${JTAG:+-$JTAG}
pdf=$(sed -n 's/^pdf=//p' $R/run.meta)
paper=$(sed -n 's/^paper=//p' $R/run.meta)
mode=agy; [ $jm = codex ] && mode=codex
if [ $mode = codex ]; then
  cap=$(cat $L/rubric/codex-judge-cap.txt); cnt=$(cat $L/scores/codex-judge.count 2>/dev/null || echo 0)
  [ $cnt -ge $cap ] && { echo "CODEX JUDGE CAP reached ($cnt/$cap)"; exit 5; }
fi
pf=$(sed -n 's/^protocol=//p' $L/rubric/$rv.meta); pf=${pf:+$L/rubric/$pf}; pf=${pf:-$L/prompts/p001-base.md}
python3 - $L/rubric/$rv.md "$L/papers/$pdf" "$R/output.md" $pf $mode "$L/inputs/$paper/text.md" > $R/judge$sfx.prompt.txt <<'PY'
import sys,re
rub,pdf,out,base,mode,text=sys.argv[1:]
prot=open(base).read().split("# Protocol",1)[1]  # base = rubric protocol file (meta protocol=) or p001-base.md
r=open(rub).read()
if mode=="codex":
    files=re.search(r"Files in this task.*?\n- Output Markdown: `\{\{OUTPUT_PATH\}\}`\n", r, re.S).group(0)
    r=r.replace(files, "Inputs in this task (do not run commands; do not read or edit files):\n"
      "- Source PDF: attached as page images in page order (first image = page 1), and its text layer between BEGIN TEXT LAYER and END TEXT LAYER below. The page images are the reference; use the text layer to copy quotes exactly.\n"
      "- Output Markdown: between BEGIN OUTPUT and END OUTPUT below.\n")
    r=r.replace("{{PROTOCOL}}",prot.strip())
    r+="\n\nBEGIN TEXT LAYER\n"+open(text).read()+"\nEND TEXT LAYER\n\nBEGIN OUTPUT\n"+open(out).read()+"\nEND OUTPUT\n"
    print(r)
else:
    print(r.replace("{{PDF_PATH}}",pdf).replace("{{OUTPUT_PATH}}",out).replace("{{PROTOCOL}}",prot.strip()))
PY
cp $L/rubric/$(sed -n 's/^schema=//p' $L/rubric/$rv.meta) $R/judge.schema.json  # sandbox reads only RUN_DIR and papers/
start=$(date +%s)
if [ $mode = codex ]; then
  echo $(( cnt + 1 )) > $L/scores/codex-judge.count
  imgs=(); for f in $L/inputs/$paper/pages/*.png; do imgs+=(-i $f); done
  ( cd $R && sandbox-exec -f $L/loop/codex.sb -D HOME=$HOME -D CODEX_HOME=$HOME/.codex -D INPUT_DIR=$L/inputs/$paper -D RUN_DIR=$R \
    codex exec -m gpt-6.3-astra -c model_reasoning_effort=${CODEX_JUDGE_EFFORT:-medium} --dangerously-bypass-approvals-and-sandbox --skip-git-repo-check \
    -C $R --json --output-schema $R/judge.schema.json -o $R/judge$sfx.json $imgs < $R/judge$sfx.prompt.txt > $R/judge$sfx.raw.jsonl 2> $R/judge$sfx.stderr )
  rc=$?; jmodel=codex:gpt-6.3-astra/${CODEX_JUDGE_EFFORT:-medium}
  python3 -c "
import json;so=json.load(open('$R/judge$sfx.json'));json.dump(so,open('$R/judge$sfx.json','w'),indent=2,ensure_ascii=False)
u=[json.loads(l) for l in open('$R/judge$sfx.raw.jsonl') if '\"usage\"' in l];print('codex', u[-1].get('usage') if u else None, len(so.get('issues',[])))"
else
  AGY_READ2=$L/papers $L/loop/agy_run.sh $R -p "$(cat $R/judge$sfx.prompt.txt)" --model $jm --output-format json --json-schema $R/judge.schema.json --dangerously-skip-permissions > $R/judge$sfx.raw.json 2> $R/judge$sfx.stderr
  rc=$?; jmodel=$jm
  python3 -c "
import json;d=json.load(open('$R/judge$sfx.raw.json'));so=d.get('structured_output');so=json.loads(so) if isinstance(so,str) else so
json.dump(so,open('$R/judge$sfx.json','w'),indent=2,ensure_ascii=False);print(d.get('status'), d.get('usage',{}).get('total_tokens'), len(so.get('issues',[])) if so else None)"
fi
echo "judge${sfx}_exit=$rc judge${sfx}_seconds=$(( $(date +%s) - start )) judge${sfx}_rubric=$rv judge${sfx}_model=$jmodel" >> $R/run.meta
python3 $L/loop/verify_judge.py $R ${JTAG:-}
