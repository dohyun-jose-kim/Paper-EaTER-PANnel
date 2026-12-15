#!/bin/bash
# usage: prep_paper.sh SHORT PDF_NAME  -> inputs/SHORT/{pages/p-NN.png,text.md} + papers.tsv row
set -euo pipefail
L=$(cd "$(dirname "$0")/.." && pwd)
B=$L/../../001-Brief-Test-JoonAn30-ingester/.pixi/envs/default/bin
short=$1 pdf=$2 src=$L/papers/$2 out=$L/inputs/$1
n=$($B/pdfinfo "$src" | awk '/^Pages:/{print $2}')
mkdir -p $out/pages
$B/pdftoppm -r 130 -png "$src" $out/pages/p
: > $out/text.md
for i in $(seq 1 $n); do printf '<!-- page %d -->\n' $i >> $out/text.md; $B/pdftotext -f $i -l $i "$src" - >> $out/text.md; done
grep -q "^$short	" $L/inputs/papers.tsv || printf '%s\t%s\t%s\n' $short "$pdf" $n >> $L/inputs/papers.tsv
echo "$short: $n pages, $(ls $out/pages | wc -l | tr -d ' ') images"
