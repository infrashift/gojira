#!/usr/bin/env bash
# Build a module outside this repository that imports jiraclient and
# jiraclient/markup (ADR-0015). It proves that the packages are public and
# that the module needs only the standard library.
set -euo pipefail

tools="${TOOLS:-$(cd "$(dirname "$0")/.." && pwd)/.tools}"

repo="$(cd "$(dirname "$0")/.." && pwd)"
go_cmd="${GO:-$tools/go/bin/go}"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

cat > "$work/go.mod" <<MOD
module example.com/jiraclient-consumer

go 1.26.0

require github.com/infrashift/gojira/jiraclient v0.0.0

replace github.com/infrashift/gojira/jiraclient => $repo/jiraclient
MOD

cat > "$work/main.go" <<'GO'
package main

import (
	"fmt"

	"github.com/infrashift/gojira/jiraclient"
	"github.com/infrashift/gojira/jiraclient/markup"
)

func main() {
	c, err := jiraclient.New(jiraclient.Config{BaseURL: "https://example.atlassian.net", Email: "a@example.com", APIToken: "x"})
	fmt.Println(c != nil, err, len(markup.NewDocument(nil).Content))
}
GO

(cd "$work" && GOWORK=off GOFLAGS=-mod=mod "$go_cmd" build -o /dev/null .)
deps="$(cd "$work" && GOWORK=off GOFLAGS=-mod=mod "$go_cmd" list -deps -f '{{if not .Standard}}{{.ImportPath}}{{end}}' .)"
extra="$(grep -v -e '^example.com/jiraclient-consumer$' -e '^github.com/infrashift/gojira/jiraclient' <<<"$deps" || true)"
if [[ -n "$extra" ]]; then
  echo "FAIL  jiraclient pulls in packages outside the standard library:"
  echo "$extra"
  exit 1
fi
echo "PASS  a module outside the repository imports jiraclient with only the standard library"
