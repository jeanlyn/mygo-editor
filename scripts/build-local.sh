#!/usr/bin/env bash
# Local desktop build helper for MyGo Editor (native MyGo bundle or bare binary).
#
# Usage:
#   ./scripts/build-local.sh                    # build native package for current OS/arch via mygo CLI
#   ./scripts/build-local.sh --skip-dmg         # build macOS .app bundle without creating .dmg
#   ./scripts/build-local.sh darwin/arm64       # build native package for specific platform
#   ./scripts/build-local.sh --bare             # fast bare binary via go build

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

MYGO_VERSION="v1.0.0-beta.13"
PLATFORM=""
EXTRA_FLAGS=()

for arg in "$@"; do
  case "$arg" in
    --bare)
      mkdir -p build
      OUT="build/mygo-editor"
      LDFLAGS="-s -w"
      if [[ "$(go env GOOS)" = "windows" ]]; then
        OUT="build/mygo-editor.exe"
        LDFLAGS="-H=windowsgui -s -w"
      fi
      echo "==> Building bare binary to ${OUT}"
      CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags mygo_noinspector -ldflags "$LDFLAGS" -o "$OUT" .
      ls -lh "$OUT"
      exit 0
      ;;
    --skip-dmg|-skip-dmg)
      EXTRA_FLAGS+=("-skip-dmg")
      ;;
    --skip-installer|-skip-installer)
      EXTRA_FLAGS+=("-skip-installer")
      ;;
    *)
      PLATFORM="$arg"
      ;;
  esac
done

if [ ! -f resources/icon.png ]; then
  echo "==> Generating resources/icon.png"
  go run ./scripts/genicon -out resources/icon.png
fi

PLATFORM="${PLATFORM:-$(go env GOOS)/$(go env GOARCH)}"
echo "==> Packaging MyGo Editor for ${PLATFORM} using mygo@${MYGO_VERSION}"
CGO_ENABLED=0 GOFLAGS="-tags=mygo_noinspector" \
  go run "github.com/egoist/mygo/cmd/mygo@${MYGO_VERSION}" build -platform "$PLATFORM" "${EXTRA_FLAGS[@]}"

echo "==> Built outputs:"
find build -maxdepth 3 -ls 2>/dev/null || true
