#!/bin/bash
# usage: quota.sh [POOL=all|gemini|claudegpt] [FLOOR=5] [LOG_TAG]
# Prints agy quota; exit 1 if any limit of the named pool is at or below FLOOR %.
# With LOG_TAG, appends a snapshot to scores/usage.tsv (per-round cost per pool).
pool=${1:-all} floor=${2:-5} tag=${3:-}
L=$(cd "$(dirname "$0")/.." && pwd)
u=$($HOME/.local/bin/agy usage 2>&1 | grep -E 'Remaining') || { echo "agy usage failed"; exit 2; }
[ -n "$tag" ] && { mkdir -p $L/scores; echo "$u" | awk -F'\t' -v t="$tag" -v d="$(date +%FT%T)" '{print d"\t"t"\t"$1"\t"$2"\t"$3}' >> $L/scores/usage.tsv; }
case $pool in gemini) sel=$(echo "$u" | grep '^Gemini');; claudegpt) sel=$(echo "$u" | grep '^Claude and GPT');; *) sel=$u;; esac
echo "$sel" | cut -f1-3
min=$(echo "$sel" | grep -oE '[0-9]+%' | tr -d % | sort -n | head -1)
[ -n "$min" ] && [ "$min" -gt "$floor" ] || { echo "QUOTA STOP ($pool): ${min:-?}% <= ${floor}%"; exit 1; }
