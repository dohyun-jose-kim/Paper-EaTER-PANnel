#!/usr/bin/env bash
# Start all five category surveys in parallel and wait for them.
# Usage: _runner/run_all.sh [IDs...]   (default: A B C D E)
set -uo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ids=("$@"); [ ${#ids[@]} -gt 0 ] || ids=(A B C D E)
for id in "${ids[@]}"; do
  "$HERE/run_survey.sh" "$id" &
done
wait
echo "all runs finished; see _runs/*.meta for exit codes"
