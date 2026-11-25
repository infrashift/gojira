#!/usr/bin/env bash
# Check CUE schemas with cue vet (a Go tool in go.mod) and the Go template tests.
set -euo pipefail

tools="${TOOLS:-$(cd "$(dirname "$0")/.." && pwd)/.tools}"

repo="$(cd "$(dirname "$0")/.." && pwd)"
go_cmd="${GO:-$tools/go/bin/go}"

if [[ -d "$repo/internal/templates/schemas" ]]; then
  # go.mod pins cue as a Go tool, so every box runs the same cue vet.
  (cd "$repo" && "$go_cmd" tool cue vet ./internal/templates/schemas/...)
  (cd "$repo" && "$go_cmd" test ./internal/templates/...)
else
  echo "PASS  no CUE template schemas yet"
fi
