#!/usr/bin/env bash
# Check CHANGELOG.md against Keep a Changelog 1.1.0.
#
# Usage:
#   scripts/check-changelog.sh                        check the format
#   scripts/check-changelog.sh --require-entry BASE   also require a change to
#                                                     CHANGELOG.md when the
#                                                     branch changes other files
# SKIP_CHANGELOG=1 skips the entry check, for a change with no visible effect.
#
# Format rules (https://keepachangelog.com/en/1.1.0/):
#   - The title is "# Changelog".
#   - The first release section is "## [Unreleased]".
#   - Each other release section is "## [X.Y.Z] - YYYY-MM-DD", with an
#     optional " [YANKED]". Releases go from new to old, and dates do too.
#   - Change types are "### Added", "Changed", "Deprecated", "Removed",
#     "Fixed", or "Security". Each type shows once at most in a release, only
#     under a release, and holds one list item or more. Each list item of a
#     release is under a change type.
#   - Each release name has a link definition, such as "[unreleased]: URL".
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
file="${CHANGELOG:-$repo/CHANGELOG.md}"

fail=0
bad() { printf 'FAIL  %s\n' "$1" >&2; fail=1; }

[[ -r "$file" ]] || { echo "FAIL  $file is missing" >&2; exit 1; }

# The awk program prints one "FAIL ..." line for each rule that a line breaks,
# and one "REL name date" line for each release, for the order checks below.
report="$(awk '
  function finish_type() {
    if (type != "" && items == 0) print "FAIL line " type_line ": \"### " type "\" holds no list item"
    type = ""; items = 0
  }
  BEGIN { n = 0; type = ""; items = 0; in_code = 0 }
  /^```/ { in_code = !in_code; next }
  in_code { next }
  NR == 1 && $0 != "# Changelog" { print "FAIL line 1: the title must be \"# Changelog\"" }
  /^## / {
    finish_type(); delete seen; n++
    if ($0 == "## [Unreleased]") {
      if (n != 1) print "FAIL line " NR ": \"## [Unreleased]\" must be the first release section"
      print "REL unreleased -"; next
    }
    if (match($0, /^## \[[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?\] - [0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]( \[YANKED\])?$/)) {
      if (n == 1) print "FAIL line " NR ": the first release section must be \"## [Unreleased]\""
      split($0, a, /[][]/); split($0, d, / - /)
      print "REL " a[2] " " substr(d[2], 1, 10); next
    }
    print "FAIL line " NR ": bad release heading \"" $0 "\" (want \"## [X.Y.Z] - YYYY-MM-DD\")"; next
  }
  /^### / {
    finish_type()
    t = substr($0, 5)
    if (n == 0) print "FAIL line " NR ": \"" $0 "\" is not under a release"
    if (t !~ /^(Added|Changed|Deprecated|Removed|Fixed|Security)$/) print "FAIL line " NR ": unknown change type \"" t "\""
    if (t in seen) print "FAIL line " NR ": \"### " t "\" shows twice in one release"
    seen[t] = 1; type = t; type_line = NR; next
  }
  /^#/ { finish_type(); next }
  /^[-*] / {
    if (type != "") { items++; next }
    if (n > 0) print "FAIL line " NR ": a list item must be under a change type such as \"### Added\""
    next
  }
  /^\[[^]]+\]: / { split($0, a, /[][]/); print "LINK " tolower(a[2]); next }
  END {
    finish_type()
    if (n == 0) print "FAIL: no release section; add \"## [Unreleased]\""
  }
' "$file")"

while IFS= read -r line; do
  [[ "$line" == FAIL* ]] && bad "CHANGELOG.md ${line#FAIL }"
done <<<"$report"

# Each release needs a link definition.
releases="$(awk '$1 == "REL" { print $2 }' <<<"$report")"
links="$(awk '$1 == "LINK" { print $2 }' <<<"$report")"
while IFS= read -r rel; do
  [[ -z "$rel" ]] && continue
  grep -qxF "$(tr '[:upper:]' '[:lower:]' <<<"$rel")" <<<"$links" || bad "CHANGELOG.md: no link definition for [$rel]"
done <<<"$releases"

# Releases go from new to old: versions and dates must not go up.
versions="$(awk '$1 == "REL" && $2 != "unreleased" { print $2 }' <<<"$report")"
if [[ -n "$versions" && "$versions" != "$(sort -r -V <<<"$versions")" ]]; then
  bad "CHANGELOG.md: the releases are not in order from new to old"
fi
dates="$(awk '$1 == "REL" && $3 != "-" { print $3 }' <<<"$report")"
if [[ -n "$dates" && "$dates" != "$(sort -r <<<"$dates")" ]]; then
  bad "CHANGELOG.md: the release dates are not in order from new to old"
fi

# --require-entry BASE: a branch that changes files other than the wiki must
# also change CHANGELOG.md.
if [[ "${1:-}" == "--require-entry" && "${SKIP_CHANGELOG:-0}" == "1" ]]; then
  echo "SKIP  the changelog entry check (SKIP_CHANGELOG=1)"
elif [[ "${1:-}" == "--require-entry" ]]; then
  base="${2:-}"
  [[ -n "$base" ]] || { echo "FAIL  set BASE to the branch that the change goes into, such as origin/main" >&2; exit 2; }
  changed="$(git -C "$repo" diff --name-only "$base...HEAD")"
  others="$(grep -v -e '^\.okfw/' -e '^CHANGELOG\.md$' <<<"$changed" || true)"
  if [[ -n "$others" ]] && ! grep -qxF CHANGELOG.md <<<"$changed"; then
    bad "the branch changes $(wc -l <<<"$others") file(s) but not CHANGELOG.md; add an entry under [Unreleased]"
  fi
fi

[[ "$fail" == 0 ]] || exit 1
echo "PASS  CHANGELOG.md follows Keep a Changelog 1.1.0"
