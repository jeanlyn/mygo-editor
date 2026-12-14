#!/usr/bin/env bash
# NebulaDesk-style tag-driven release preparation script for MyGo Editor.
# Validates tests/vet/changelog, syncs version into mygo.json, creates an
# annotated tag vX.Y.Z, and optionally pushes main + tag to trigger
# .github/workflows/release.yml across macOS, Windows, and Linux.
#
# Usage:
#   ./scripts/release.sh v0.2.0            # verify, bump mygo.json, commit & tag locally
#   ./scripts/release.sh v0.2.0 --dry-run  # run all validations without modifying git/files
#   ./scripts/release.sh v0.2.0 --push     # also push main and tag to origin

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

usage() {
  echo "Usage: $0 vX.Y.Z [--dry-run] [--push]" >&2
  exit 2
}

if [ $# -lt 1 ]; then
  usage
fi

TAG="$1"
shift
DRY_RUN=0
DO_PUSH=0

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --push)    DO_PUSH=1 ;;
    -h|--help) usage ;;
    *) echo "Unknown flag: $1" >&2; usage ;;
  esac
  shift
done

if ! [[ "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9.-]+)?$ ]]; then
  echo "Error: invalid version tag '$TAG' (expected format: v0.2.0)" >&2
  exit 1
fi
VERSION="${TAG#v}"

echo "==> Checking git state for release ${TAG}"
if [ "$DRY_RUN" -eq 0 ] && [ -n "$(git status --porcelain)" ]; then
  echo "Error: working tree is not clean. Commit or stash changes first." >&2
  exit 1
fi

if git rev-parse -q --verify "refs/tags/${TAG}" >/dev/null; then
  echo "Error: git tag '${TAG}' already exists locally." >&2
  exit 1
fi

if [ -f CHANGELOG.md ]; then
  if ! grep -Eq "^##[[:space:]]+\[?v?${VERSION//./\\.}\]?([[:space:]]|$)" CHANGELOG.md; then
    echo "Error: CHANGELOG.md is missing a '## ${VERSION}' section." >&2
    exit 1
  fi
fi

echo "==> Ensuring app icon exists"
if [ ! -f resources/icon.png ]; then
  go run ./scripts/genicon -out resources/icon.png
fi

echo "==> Running Go vet & unit/UI tests"
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go test -count=1 ./...

echo "==> Running release script unit tests"
python3 -m unittest discover -s scripts -p "test_*.py" -v

echo "==> Verifying 5-platform cross-compilation"
TMP_BUILD="$(mktemp -d "${TMPDIR:-/tmp}/mygo-release-check.XXXXXX")"
trap 'rm -rf "$TMP_BUILD"' EXIT
CGO_ENABLED=0 GOOS=darwin  GOARCH=arm64 go build -tags mygo_noinspector -ldflags="-s -w" -o "$TMP_BUILD/darwin-arm64" .
CGO_ENABLED=0 GOOS=darwin  GOARCH=amd64 go build -tags mygo_noinspector -ldflags="-s -w" -o "$TMP_BUILD/darwin-amd64" .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -tags "mygo_noinspector mygo_nowebview" -ldflags="-H=windowsgui -s -w" -o "$TMP_BUILD/windows-amd64.exe" .
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -tags mygo_noinspector -ldflags="-s -w" -o "$TMP_BUILD/linux-amd64" .
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -tags mygo_noinspector -ldflags="-s -w" -o "$TMP_BUILD/linux-arm64" .

if [ "$DRY_RUN" -eq 1 ]; then
  echo ""
  echo "Dry run passed for ${TAG}! No files or git refs were modified."
  exit 0
fi

echo "==> Syncing version ${VERSION} into mygo.json"
python3 - "$VERSION" <<'PY'
import json
import sys

ver = sys.argv[1]
with open("mygo.json", "r", encoding="utf-8") as f:
    cfg = json.load(f)
cfg["version"] = ver
with open("mygo.json", "w", encoding="utf-8") as f:
    json.dump(cfg, f, indent=2)
    f.write("\n")
PY

if [ -n "$(git status --porcelain mygo.json resources/icon.png)" ]; then
  git add mygo.json
  if [ -f resources/icon.png ]; then
    git add resources/icon.png
  fi
  git commit -m "chore: release ${TAG}"
fi

echo "==> Creating annotated tag ${TAG}"
git tag -a "$TAG" -m "Release ${TAG}"

if [ "$DO_PUSH" -eq 1 ]; then
  echo "==> Pushing main and ${TAG} to origin"
  git push origin HEAD "$TAG"
  echo "Release workflow triggered for ${TAG}!"
else
  echo ""
  echo "Created tag ${TAG} locally."
  echo "Run the following command when ready to trigger GitHub Release:"
  echo "  git push origin main ${TAG}"
fi
