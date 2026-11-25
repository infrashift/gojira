#!/usr/bin/env bash
# Run golangci-lint with the configured Go toolchain first on PATH.
set -euo pipefail

go_cmd="${GO:-$HOME/.quvr/go/1.26.11/bin/go}"
gl_cmd="${GOLANGCI_LINT:-$HOME/.local/bin/golangci-lint}"
go_bin_dir="$(dirname "$go_cmd")"

PATH="$go_bin_dir:$PATH" "$gl_cmd" run ./...
