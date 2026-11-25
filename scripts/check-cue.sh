#!/usr/bin/env bash
# Check CUE schemas with cue vet when available, and via Go template tests.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
go_cmd="${GO:-$HOME/.quvr/go/1.26.11/bin/go}"
cue_cmd="${CUE:-$HOME/.local/bin/cue}"

if [[ -d "$repo/internal/templates/schemas" ]]; then
  if [[ -x "$cue_cmd" ]]; then
    (cd "$repo" && "$cue_cmd" vet ./internal/templates/schemas/...)
  fi
  (cd "$repo" && "$go_cmd" test ./internal/templates/...)
else
  echo "PASS  no CUE template schemas yet"
fi
