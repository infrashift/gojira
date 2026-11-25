#!/usr/bin/env bash
# Install the quality-gate tools from tools.lock into a bin directory.
#
# Usage: scripts/install-tools.sh [BIN_DIR]   (default: ~/.local/bin)
#
# The script downloads the release binaries for Linux amd64 from GitHub and
# checks each file against the *_SHA256 value in tools.lock. It stops at the
# first bad checksum and installs nothing for that tool. Go comes from the
# system or from actions/setup-go; staticcheck comes from go.mod (go tool).
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
repo="$(cd "$here/.." && pwd)"
bin_dir="${1:-$HOME/.local/bin}"
lock() { "$here/lock-value.sh" "$1" "$repo/tools.lock"; }

if [[ "$(uname -s)-$(uname -m)" != "Linux-x86_64" ]]; then
  echo "FAIL  install-tools.sh supports Linux x86_64 only; install the tools in tools.lock by hand" >&2
  exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
mkdir -p "$bin_dir"

# fetch downloads URL to the file NAME in the work directory and checks its SHA-256.
fetch() {
  local url="$1" name="$2" want="$3"
  curl -fsSL --retry 3 -o "$work/$name" "$url"
  echo "$want  $work/$name" | sha256sum -c --quiet - || {
    echo "FAIL  checksum of $name does not match tools.lock" >&2
    exit 1
  }
}

# put copies the file SRC to the bin directory as NAME with mode 0755.
put() {
  install -m 0755 "$1" "$bin_dir/$2"
  echo "Installed $2 in $bin_dir"
}

gh_dl="https://github.com"

v="$(lock GOLANGCI_LINT_VERSION)"
fetch "$gh_dl/golangci/golangci-lint/releases/download/v$v/golangci-lint-$v-linux-amd64.tar.gz" golangci.tgz "$(lock GOLANGCI_LINT_SHA256)"
tar -xzf "$work/golangci.tgz" -C "$work"
put "$work/golangci-lint-$v-linux-amd64/golangci-lint" golangci-lint

v="$(lock SHELLCHECK_VERSION)"
fetch "$gh_dl/koalaman/shellcheck/releases/download/$v/shellcheck-$v.linux.x86_64.tar.gz" shellcheck.tgz "$(lock SHELLCHECK_SHA256)"
tar -xzf "$work/shellcheck.tgz" -C "$work"
put "$work/shellcheck-$v/shellcheck" shellcheck

v="$(lock ZMAKE_VERSION)"
fetch "$gh_dl/infrashift/zmake/releases/download/$v/zmake-$v-linux-amd64.tar.gz" zmake.tgz "$(lock ZMAKE_SHA256)"
tar -xzf "$work/zmake.tgz" -C "$work"
put "$work/zmake-$v-linux-amd64/bin/zmake" zmake

v="$(lock OKFW_VERSION)"
fetch "$gh_dl/infrashift/okf-wiki/releases/download/$v/okfw-$v-linux-amd64.tar.gz" okfw.tgz "$(lock OKFW_SHA256)"
tar -xzf "$work/okfw.tgz" -C "$work"
put "$work/okfw-$v-linux-amd64/bin/okfw" okfw

v="$(lock SEMSCOPE_VERSION)"
fetch "$gh_dl/infrashift/semscope/releases/download/$v/semscope-linux-amd64" semscope "$(lock SEMSCOPE_SHA256)"
put "$work/semscope" semscope

v="$(lock LEXISCOPE_VERSION)"
fetch "$gh_dl/infrashift/lexiscope/releases/download/$v/lexiscope-linux-amd64" lexiscope "$(lock LEXISCOPE_SHA256)"
put "$work/lexiscope" lexiscope

v="$(lock WHAC_VERSION)"
fetch "$gh_dl/infrashift/whac-a-leak/releases/download/$v/whac_${v#v}_linux_amd64.tar.gz" whac.tgz "$(lock WHAC_SHA256)"
tar -xzf "$work/whac.tgz" -C "$work"
put "$work/whac_${v#v}_linux_amd64/whac" whac

echo "PASS  tools from tools.lock are in $bin_dir"
