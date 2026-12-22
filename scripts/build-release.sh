#!/usr/bin/env sh
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
cd "$ROOT_DIR"
mkdir -p dist

build() {
  GOOS="$1" GOARCH="$2" CGO_ENABLED=0 go build -o "$3" ./cmd/langame
  echo "built $3"
}

build windows amd64 dist/langame-windows-amd64.exe
build linux amd64 dist/langame-linux-amd64
build linux arm64 dist/langame-linux-arm64
build darwin amd64 dist/langame-darwin-amd64
build darwin arm64 dist/langame-darwin-arm64
