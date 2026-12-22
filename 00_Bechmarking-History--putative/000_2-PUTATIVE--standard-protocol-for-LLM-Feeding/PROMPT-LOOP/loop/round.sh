#!/bin/bash
# usage: round.sh PVER ROLE [STAGES=work,judge] [REP=1]   ROLE = dev | holdout; REP 2+ = confirmation rerun
# One round: workers (codex + agy in lockstep, parallel) -> judges (sequential, budget-gated) -> summary.
# Existing runs with the same PVER/track/paper/REP are reused; existing judge.json is kept.
# Quota (GOAL.md): agy pools never go below 5%. A short 5-hour limit waits for its reset;
# a short weekly limit stops the round, and Codex stops with agy.
set -u
TRACKS=${TRACKS:-codex agy}
L=$(cd "$(dirname "$0")/.." && pwd)
pver=$1 role=$2 stages=${3:-work,judge} rep=${4:-1}
papers=$(awk -F'\t' -v r=$role '$2==r{print $1}' $L/inputs/split.tsv)
jm=$(cat $L/rubric/judge-model.txt)
case $jm in codex) jpool=codex;; gemini*) jpool=gemini;; *) jpool=claudegpt;; esac  # codex judge: no agy gate; run_judge.sh enforces its call cap
latest() { ls -d $L/runs/*__$1-${pver}__$2__r$rep 2>/dev/null | tail -1; }
gate() {  # gate POOL KIND N : returns 0 to go, 1 to stop; waits through 5-hour resets
  while :; do
    out=$(python3 $L/loop/budget.py "$@"); rc=$?; echo "$out"
    [ $rc = 0 ] && return 0
    [ $rc = 4 ] || return 1
    s=$(echo "$out" | awk '/^WAIT/{print $2}'); echo "waiting ${s}s for the 5-hour reset ($(date +%T))"; sleep $s
  done
}
$L/loop/quota.sh all 0 "$pver-$role-r$rep-start" >/dev/null
if [[ $stages == *work* ]]; then
  todo=()
  for t in $TRACKS; do for p in $papers; do
    R=$(latest $t $p); [ -n "$R" ] && [ -s $R/output.md ] && continue; todo+=("$t:$p")
  done; done
  nagy=$(printf '%s\n' "${todo[@]:-}" | grep -c '^agy:')
  if [ ${#todo[@]} -gt 0 ]; then
    [ $nagy = 0 ] || gate gemini worker $nagy || { echo "QUOTA STOP before workers (Codex stops with agy)"; exit 1; }
    for tp in "${todo[@]}"; do $L/loop/run_worker.sh ${tp%%:*} $pver ${tp##*:} $rep & sleep 2; done; wait
  fi
fi
if [[ $stages == *judge* ]]; then
  for t in $TRACKS; do for p in $papers; do
    R=$(latest $t $p); [ -n "$R" ] && [ -s $R/output.md ] && [ ! -s $R/judge.json ] || continue
    if [ $jpool != codex ]; then gate $jpool judge 1 || { echo "QUOTA STOP before judge $(basename $R)"; python3 $L/loop/summarize.py $pver $role $rep; exit 1; }; fi
    $L/loop/run_judge.sh $R ${RUBRIC:-r003} > $R/judge.log 2>&1
    [ $? = 5 ] && { echo "CODEX JUDGE CAP STOP before judge $(basename $R)"; python3 $L/loop/summarize.py $pver $role $rep; exit 1; }
  done; done
fi
$L/loop/quota.sh all 0 "$pver-$role-r$rep-end" >/dev/null
python3 $L/loop/summarize.py $pver $role $rep
