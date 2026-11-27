#!/usr/bin/env bash
# Run golangci-lint with the configured Go toolchain first on PATH.
set -euo pipefail

tools="${TOOLS:-$(cd "$(dirname "$0")/.." && pwd)/.tools}"

go_cmd="${GO:-$tools/go/bin/go}"
gl_cmd="${GOLANGCI_LINT:-$tools/bin/golangci-lint}"
go_bin_dir="$(dirname "$go_cmd")"

PATH="$go_bin_dir:$PATH" "$gl_cmd" run ./... ./jiraclient/...
