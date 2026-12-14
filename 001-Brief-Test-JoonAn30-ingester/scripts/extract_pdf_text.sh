#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ]; then
  echo "Usage: bash scripts/extract_pdf_text.sh <pdf_path> [page_range=1-25] [char_cap=400000]" >&2
  exit 1
fi

PDF_PATH="$1"
PAGE_RANGE="${2:-1-25}"
CHAR_CAP="${3:-400000}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
PIXI_ENV="$BASE_DIR/.pixi/envs/default"

if [ ! -x "$PIXI_ENV/bin/python" ]; then
  echo "ERROR: pixi environment python not found at $PIXI_ENV/bin/python. Run 'pixi install' inside $BASE_DIR." >&2
  exit 1
fi

export CONDA_PREFIX="$PIXI_ENV"
case ":${PATH}:" in
  *":${PIXI_ENV}/bin:"*) ;;
  *) export PATH="${PIXI_ENV}/bin:${PATH}" ;;
esac

# Single source of truth for JAVA_HOME and PATH (lib/jvm/bin)
# shellcheck source=/dev/null
source "$BASE_DIR/scripts/activate_java.sh"

# Strict write containment: keep Python and JVM temp files inside $BASE_DIR/.tmp
TMP_ROOT="$BASE_DIR/.tmp"
mkdir -p "$TMP_ROOT"
export TMPDIR="$TMP_ROOT"
if [ -n "${JAVA_TOOL_OPTIONS:-}" ]; then
  case " ${JAVA_TOOL_OPTIONS} " in
    *" -Djava.io.tmpdir="*) ;;
    *) export JAVA_TOOL_OPTIONS="-Djava.io.tmpdir=${TMP_ROOT} ${JAVA_TOOL_OPTIONS}" ;;
  esac
else
  export JAVA_TOOL_OPTIONS="-Djava.io.tmpdir=${TMP_ROOT}"
fi

exec "$PIXI_ENV/bin/python" "$BASE_DIR/scripts/extract_worker.py" "$PDF_PATH" "$PAGE_RANGE" "$CHAR_CAP"
