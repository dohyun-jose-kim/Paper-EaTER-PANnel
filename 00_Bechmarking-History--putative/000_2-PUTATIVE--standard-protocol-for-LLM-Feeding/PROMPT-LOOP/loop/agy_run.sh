#!/bin/zsh
# usage: agy_run.sh READ_DIR [agy args...]   (cwd = READ_DIR; stdout = agy output)
rd=$1; shift
L=${0:A:h:h}
cd "$rd" || exit 9
exec sandbox-exec -f $L/loop/agy.sb -D HOME=$HOME -D AGY_BIN=$HOME/.local/bin -D AGY_HOME=$HOME/.gemini \
  -D KEYCHAINS=$HOME/Library/Keychains -D READ_DIR="$rd" -D READ_DIR2="${AGY_READ2:-$rd}" \
  -D BRAIN=$HOME/.gemini/antigravity-cli/brain -D IMPLICIT=$HOME/.gemini/antigravity-cli/implicit \
  agy "$@"
