#!/bin/zsh
# usage: run_worker.sh TRACK(agy|agysonnet|codex) PROMPT_VER(p001) PAPER(short name) REP
# agy = agy + gemini-4-neon-high; agysonnet = agy + claude-sonnet-5-5-high (both read the PDF natively).
# codex = standalone codex CLI (gpt-6.3-astra, medium); set DISABLE_CODEX_CLI=1 to block it.
# Overrides (2026-12-18, for the app-default runs of p010): CODEX_MODEL, CODEX_EFFORT, AGY_MODEL.
#   App defaults (docs/design-status.md): CODEX_MODEL=gpt-6.1-terra CODEX_EFFORT=medium AGY_MODEL=gemini-4-neon-medium.
# Creates runs/<run-id>/, runs the worker in a sandbox, writes output.md + run.meta, appends runs/index.tsv.
set -u
track=$1 pver=$2 paper=$3 rep=$4
[ $track = codex ] && [ "${DISABLE_CODEX_CLI:-}" = 1 ] && { echo 'codex CLI disabled'; exit 3; }
cmodel=${CODEX_MODEL:-gpt-6.3-astra} ceffort=${CODEX_EFFORT:-medium}
case $track in agy) amodel=${AGY_MODEL:-gemini-4-neon-high};; agysonnet) amodel=claude-sonnet-5-5-high;; codex) ;; *) echo "unknown track $track"; exit 3;; esac
L=${0:A:h:h}
pdf=$(awk -F'\t' -v p=$paper '$1==p{print $2}' $L/inputs/papers.tsv)
id="$(date +%Y%m%dT%H%M%S)__${track}-${pver}__${paper}__r${rep}"
R=$L/runs/$id; mkdir -p $R
base=$L/prompts/${pver}-${track}.md; [ -f $base ] || base=$L/prompts/${pver}-base.md
in=$L/prompts/input-${track%sonnet}.md
python3 - "$base" "$in" "$pdf" "$L/inputs/$paper/text.md" "$track" > $R/prompt.txt <<'PY'
import sys
base,inp,pdf,text,track=sys.argv[1:]
s=open(base).read().replace("{{INPUT_SECTION}}",open(inp).read().replace("{{PDF_NAME}}",pdf))
if track=="codex":
    s+="\n\nBEGIN TEXT LAYER\n"+open(text).read()+"\nEND TEXT LAYER\n"
print(s)
PY
start=$(date +%s)
if [ $track = codex ]; then
  imgs=(); for f in $L/inputs/$paper/pages/*.png; do imgs+=(-i $f); done
  cd $R && sandbox-exec -f $L/loop/codex.sb -D HOME=$HOME -D CODEX_HOME=$HOME/.codex -D INPUT_DIR=$L/inputs/$paper -D RUN_DIR=$R \
    codex exec -m $cmodel -c model_reasoning_effort=$ceffort --dangerously-bypass-approvals-and-sandbox --skip-git-repo-check \
    -C $R --json -o $R/output.md $imgs < $R/prompt.txt > $R/worker.jsonl 2> $R/worker.stderr
  rc=$?
else
  $L/loop/agy_run.sh $L/papers -p "$(cat $R/prompt.txt)" --model $amodel --output-format json --dangerously-skip-permissions > $R/worker.json 2> $R/worker.stderr
  rc=$?
  python3 -c "import json,sys;d=json.load(open('$R/worker.json'));open('$R/output.md','w').write(d.get('response') or '');print(d.get('status'),d.get('usage'),file=sys.stderr)" 2>> $R/worker.stderr
fi
dur=$(( $(date +%s) - start ))
model=$([ $track = codex ] && echo $cmodel/$ceffort || echo $amodel)
printf 'run_id=%s\ntrack=%s\nprompt=%s\nprompt_sha=%s\npaper=%s\npdf=%s\nmodel=%s\nexit=%s\nseconds=%s\n' $id $track $pver $(shasum -a 256 $R/prompt.txt | cut -c1-12) $paper "$pdf" $model $rc $dur > $R/run.meta
python3 $L/loop/check.py $R $L/inputs/$paper/text.md > /dev/null 2>&1
st=$(python3 -c "import json;d=json.load(open('$R/check.json'));print(d.get('summary',''))" 2>/dev/null)
[ -f $L/runs/index.tsv ] || printf 'run_id\ttrack\tprompt\tpaper\tmodel\texit\tseconds\tcheck\n' > $L/runs/index.tsv
printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' $id $track $pver $paper $model $rc $dur "$st" >> $L/runs/index.tsv
echo $R
