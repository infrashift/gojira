#!/usr/bin/env bash
# Build the release archives of gojira and their SHA256SUMS file into dist/.
#
# Usage: VERSION=vX.Y.Z [GO=go] [PLATFORMS="linux/amd64 linux/arm64"] scripts/package.sh
#
# Each archive gojira_<version>_<os>_<arch>.tar.gz holds one directory of the
# same name, with the gojira binary, LICENSE, README.md and CHANGELOG.md.
# The script starts from an empty dist/, so SHA256SUMS lists only the archives
# of this run. The release workflow publishes dist/ as a GitHub release.
#
# The build turns off the Go workspace. Thus the binary uses the jiraclient
# module at the tag that go.mod requires, as `go install` does. CGO is off, so
# one machine builds each architecture. The commit time sets the file times in
# each archive, and tar sets the owner and the file modes. So two builds of one
# commit give the same archives on each machine with the same Go.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
cd "$repo"

: "${VERSION:?set VERSION, for example VERSION=v0.1.0}"
if ! [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "FAIL  VERSION=$VERSION is not vMAJOR.MINOR.PATCH[-PRERELEASE]" >&2
  exit 1
fi
GO="${GO:-go}"
PLATFORMS="${PLATFORMS:-linux/amd64 linux/arm64}"
ldflags="-s -w -X github.com/infrashift/gojira/internal/version.Version=${VERSION}"
epoch="$(git log -1 --format=%ct)"

rm -rf dist
mkdir -p dist
for platform in $PLATFORMS; do
  os="${platform%/*}"
  arch="${platform#*/}"
  name="gojira_${VERSION}_${os}_${arch}"
  echo "-> ${os}/${arch}"
  mkdir -p "dist/${name}"
  GOWORK=off GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 \
    "$GO" build -trimpath -ldflags "$ldflags" -o "dist/${name}/gojira" ./cmd/gojira
  cp LICENSE README.md CHANGELOG.md "dist/${name}/"
  tar --sort=name --mtime="@${epoch}" --owner=0 --group=0 --numeric-owner --mode=u+rwX,go+rX,go-w \
    -C dist -cf - "$name" | gzip -n >"dist/${name}.tar.gz"
  rm -rf "dist/${name}"
done
(cd dist && sha256sum -- *.tar.gz >SHA256SUMS)
cat dist/SHA256SUMS
