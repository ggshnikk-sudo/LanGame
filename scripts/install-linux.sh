#!/usr/bin/env sh
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
BIN_SRC="$ROOT_DIR/dist/langame-linux-amd64"
if [ ! -f "$BIN_SRC" ]; then
  BIN_SRC="$ROOT_DIR/langame"
fi
if [ ! -f "$BIN_SRC" ]; then
  echo "Binary not found. Build first: go build -o langame ./cmd/langame" >&2
  exit 1
fi

PREFIX="${HOME}/.local"
BIN_DIR="$PREFIX/bin"
APP_DIR="$PREFIX/share/langame"
DESKTOP_DIR="$PREFIX/share/applications"

mkdir -p "$BIN_DIR" "$APP_DIR/mods" "$DESKTOP_DIR"
cp "$BIN_SRC" "$BIN_DIR/langame"
chmod +x "$BIN_DIR/langame"
cp -r "$ROOT_DIR/mods/." "$APP_DIR/mods/" 2>/dev/null || true
cp "$ROOT_DIR/packaging/linux/langame.desktop" "$DESKTOP_DIR/langame.desktop"

echo "Installed LanGame for current user."
echo "Binary: $BIN_DIR/langame"
echo "Mods:   $APP_DIR/mods"
echo "Launcher entry: $DESKTOP_DIR/langame.desktop"
