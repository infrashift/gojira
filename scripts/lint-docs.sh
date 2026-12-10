#!/usr/bin/env bash
# Check Markdown files, OKF wiki concepts, and Go comments against ASD-STE100.
# The script writes a SARIF 2.1.0 report to bin/reports/lexiscope.sarif.
set -euo pipefail

tools="${TOOLS:-$(cd "$(dirname "$0")/.." && pwd)/.tools}"

lex_cmd="${LEXISCOPE:-$tools/bin/lexiscope}"

report_dir="${LEXISCOPE_REPORT_DIR:-bin/reports}"
mkdir -p "$report_dir"

args=(
  --fail-on warning
  --exclude ".git/*"
  --exclude "bin/*"
  --exclude ".okfw/.ephemeral/*"
  --exclude ".tools/*"
  --exclude "docs/node_modules/*"
  --exclude "docs/dist/*"
  --exclude "docs/.astro/*"
  --allow-term Development
  --allow-term Inception
  --allow-term Elaboration
  --allow-term Construction
  --allow-term Transition
  --allow-term authentication
  --allow-term acceptance
  --allow-term pagination
  --allow-term Attachment
  --allow-term Resolution
  --allow-term integration
)

# The SARIF run records every finding. The text run below sets the exit status.
"$lex_cmd" scan --format sarif --sarif-version 2.1.0 -o "$report_dir/lexiscope.sarif" "${args[@]}" . .okfw || true
"$lex_cmd" scan "${args[@]}" . .okfw
