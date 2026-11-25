#!/usr/bin/env bash
# Fail if gofmt would change any Go file under DIR.
set -euo pipefail

tools="${TOOLS:-$(cd "$(dirname "$0")/.." && pwd)/.tools}"

dir="${1:-$(cd "$(dirname "$0")/.." && pwd)}"
go_cmd="${GO:-$tools/go/bin/go}"
gofmt_bin="$("$go_cmd" env GOROOT)/bin/gofmt"
[[ -x "$gofmt_bin" ]] || { echo "FAIL  gofmt not found at $gofmt_bin"; exit 1; }

files=()
while IFS= read -r -d '' f; do files+=("$f"); done < <(
  find "$dir" -name '*.go' -not -path '*/.git/*' -not -path '*/bin/*' \
    -not -path '*/.tools/*' -not -path '*/.claude/*' -not -path '*/node_modules/*' -print0)
if [[ "${#files[@]}" -eq 0 ]]; then
  echo "PASS  no Go files"
  exit 0
fi

unformatted="$("$gofmt_bin" -l "${files[@]}")"
if [[ -n "$unformatted" ]]; then
  echo "FAIL  gofmt would change:"
  printf '%s\n' "$unformatted" | sed 's/^/      /'
  exit 1
fi
echo "PASS  gofmt (${#files[@]} files)"
