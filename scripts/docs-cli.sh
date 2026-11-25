#!/usr/bin/env bash
# Write the CLI reference page of the docs site from the help text of the
# binary. make docs-demo calls this script. With --check, the script compares
# the page with the help text and fails when the page is stale.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
bin_path="${GOJIRA_BIN:-$repo/bin/gojira}"
page="$repo/docs/src/content/docs/docs/reference/cli.md"
mode="${1:-write}"

[[ -x "$bin_path" ]] || { echo "FAIL  binary not found at $bin_path; run make build first" >&2; exit 1; }

# The help text must not show the paths or the settings of this machine.
help_of() {
  env -i HOME=/home/user PATH=/usr/bin:/bin "$bin_path" "$@" --help
}

# subcommands prints the subcommand names from the "Available Commands" list.
subcommands() {
  help_of "$@" | awk '/^Available Commands:/{on=1; next} on && /^$/{exit} on {print $1}' |
    grep -v -x -e help -e completion || true
}

emit_command() {
  local name="gojira${*:+ $*}"
  printf '## %s\n\n```text\n' "$name"
  help_of "$@" | sed -e 's/[[:space:]]*$//'
  printf '```\n\n'
}

render() {
  cat <<'EOF'
---
title: CLI
description: The help text of each gojira command, from the binary itself.
---

<!-- This page is generated. Run make docs-demo to write it again. -->

This page shows the help text of each `gojira` command. The `make docs-demo` target writes it from the binary, so it agrees with the code. Run `gojira <command> --help` for the same text.

EOF
  emit_command
  local top sub
  while IFS= read -r top; do
    emit_command "$top"
    while IFS= read -r sub; do
      emit_command "$top" "$sub"
    done < <(subcommands "$top")
  done < <(subcommands)
}

tmp="$(mktemp)"
trap 'rm -f "$tmp"' EXIT
render > "$tmp"

if [[ "$mode" == "--check" ]]; then
  if ! diff -q "$tmp" "$page" >/dev/null 2>&1; then
    echo "FAIL  $page is stale; run make docs-demo" >&2
    exit 1
  fi
  echo "PASS  the CLI reference agrees with the binary"
  exit 0
fi
mkdir -p "$(dirname "$page")"
cp "$tmp" "$page"
echo "Wrote $page"
