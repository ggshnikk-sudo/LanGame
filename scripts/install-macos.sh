#!/usr/bin/env sh
set -eu

ROOT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
BIN_SRC="$ROOT_DIR/dist/langame-darwin-universal"
if [ ! -f "$BIN_SRC" ]; then
  BIN_SRC="$ROOT_DIR/dist/langame-darwin-arm64"
fi
if [ ! -f "$BIN_SRC" ]; then
  BIN_SRC="$ROOT_DIR/langame"
fi
if [ ! -f "$BIN_SRC" ]; then
  echo "Binary not found. Build first: go build -o langame ./cmd/langame" >&2
  exit 1
fi

TARGET="${HOME}/Applications/LanGame.app"
CONTENTS="$TARGET/Contents"
MACOS="$CONTENTS/MacOS"
RES="$CONTENTS/Resources"

mkdir -p "$MACOS" "$RES/mods"
cp "$BIN_SRC" "$MACOS/langame"
chmod +x "$MACOS/langame"
cp -r "$ROOT_DIR/mods/." "$RES/mods/" 2>/dev/null || true

cat > "$MACOS/langame-launch" <<'SH'
#!/usr/bin/env sh
DIR="$(cd "$(dirname "$0")" && pwd)"
exec /usr/bin/open -a Terminal "$DIR/langame"
SH
chmod +x "$MACOS/langame-launch"

cat > "$CONTENTS/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>LanGame</string>
  <key>CFBundleDisplayName</key><string>LanGame</string>
  <key>CFBundleIdentifier</key><string>dev.langame.langame</string>
  <key>CFBundleVersion</key><string>1.0.0</string>
  <key>CFBundleShortVersionString</key><string>1.0.0</string>
  <key>CFBundleExecutable</key><string>langame-launch</string>
  <key>CFBundlePackageType</key><string>APPL</string>
</dict>
</plist>
PLIST

echo "Installed LanGame.app to $TARGET"
