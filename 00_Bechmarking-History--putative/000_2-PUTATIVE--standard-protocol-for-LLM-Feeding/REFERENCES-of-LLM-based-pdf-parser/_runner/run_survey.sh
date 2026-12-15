#!/usr/bin/env bash
# Run one category survey with Codex inside an OS-level sandbox.
#
# Usage:   _runner/run_survey.sh <A|B|C|D|E>
# Env:     MODEL  (default gpt-6.3-astra)
#          EFFORT (default medium)
#
# The Seatbelt profile (survey.sb) blocks reads and writes under $HOME,
# except the category workspace and ~/.codex. Codex's own sandbox is
# bypassed because the outer sandbox already confines it.
# The JSONL event log goes to _runs/ (written by this shell, not by Codex).
set -euo pipefail

cat_id="${1:?usage: run_survey.sh <A|B|C|D|E>}"
HERE="$(cd "$(dirname "$0")" && pwd)"
REF="$(dirname "$HERE")"
MODEL="${MODEL:-gpt-6.3-astra}"
EFFORT="${EFFORT:-medium}"
CODEX_HOME_DIR="${CODEX_HOME:-$HOME/.codex}"

ws_dir="$(awk -F'\t' -v id="$cat_id" '$1==id {print $2}' "$HERE/categories.tsv")"
[ -n "$ws_dir" ] || { echo "unknown category: $cat_id" >&2; exit 2; }
WS="$REF/$ws_dir"
[ -f "$WS/SURVEY-INSTRUCTIONS.md" ] || { echo "run setup_workspaces.py first" >&2; exit 2; }

ts="$(date +%Y%m%dT%H%M%S)"
mkdir -p "$REF/_runs"
log="$REF/_runs/${cat_id}-${ts}.jsonl"
meta="$REF/_runs/${cat_id}-${ts}.meta"

prompt="Read ./SURVEY-INSTRUCTIONS.md and ./ENTRY-TEMPLATE.md in the current directory. Then carry out the survey exactly as instructed. Today's date is $(date +%F)."

printf 'category=%s\nworkspace=%s\nmodel=%s\neffort=%s\nstarted=%s\n' \
  "$cat_id" "$WS" "$MODEL" "$EFFORT" "$(date -Iseconds)" > "$meta"

set +e
# Codex loads project config from the process cwd; it must be inside WS.
cd "$WS"
sandbox-exec -f "$HERE/survey.sb" \
  -D HOME="$HOME" -D CODEX_HOME="$CODEX_HOME_DIR" -D WS="$WS" \
  codex --search exec \
    -m "$MODEL" -c model_reasoning_effort="$EFFORT" \
    --dangerously-bypass-approvals-and-sandbox \
    --skip-git-repo-check \
    -C "$WS" \
    --json \
    "$prompt" > "$log" 2> "$REF/_runs/${cat_id}-${ts}.stderr"
rc=$?
set -e

printf 'finished=%s\nexit_code=%s\n' "$(date -Iseconds)" "$rc" >> "$meta"
echo "[$cat_id] exit=$rc log=$log"
exit "$rc"
