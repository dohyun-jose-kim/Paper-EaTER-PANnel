#!/bin/zsh
# usage: run.sh ARM PROMPT_TEXT_OR_FILE [extra agy args...]
SP=/private/tmp/claude-501/s/789098120516/scratchpad/agy-review
arm=$1; shift
cd $SP/$arm || exit 9
exec sandbox-exec -f $SP/review.sb -D HOME=$HOME -D AGY_BIN=$HOME/.local/bin -D AGY_HOME=$HOME/.gemini \
  -D ARM=$SP/$arm -D KEYCHAINS=$HOME/Library/Keychains \
  -D BRAIN=$HOME/.gemini/antigravity-cli/brain -D IMPLICIT=$HOME/.gemini/antigravity-cli/implicit \
  agy "$@"
