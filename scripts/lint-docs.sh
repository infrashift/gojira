#!/usr/bin/env bash
# Check Markdown files, OKF wiki concepts, and Go comments against ASD-STE100.
set -euo pipefail

lex_cmd="${LEXISCOPE:-$HOME/.local/bin/lexiscope}"

"$lex_cmd" scan \
  --fail-on warning \
  --exclude ".git/*" \
  --exclude "bin/*" \
  --exclude ".okfw/.ephemeral/*" \
  --allow-term Development \
  --allow-term Inception \
  --allow-term Elaboration \
  --allow-term Construction \
  --allow-term Transition \
  --allow-term authentication \
  --allow-term acceptance \
  --allow-term pagination \
  --allow-term Attachment \
  --allow-term Resolution \
  . .okfw
