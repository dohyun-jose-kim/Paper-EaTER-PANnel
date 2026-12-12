#!/bin/sh
# Build an unsigned Paper-EaTER-PANnel.app for local testing (EV-06).
# Output: build/macos/out/Paper-EaTER-PANnel.app (gitignored).
# Signing and notarization need an Apple Developer ID and are not done here.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
out="$here/out"
app="$out/Paper-EaTER-PANnel.app"
version=$(git -C "$repo" describe --always --dirty)
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
(cd "$repo" && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath \
  -ldflags "-s -w" -o "$app/Contents/MacOS/paper-eater-pannel" ./cmd/paper-eater-pannel)
cat > "$app/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleName</key><string>Paper-EaTER-PANnel</string>
  <key>CFBundleIdentifier</key><string>local.paper-eater-pannel.dev</string>
  <key>CFBundleExecutable</key><string>paper-eater-pannel</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>CFBundleShortVersionString</key><string>0.0.0</string>
  <key>CFBundleVersion</key><string>$version</string>
  <key>LSMinimumSystemVersion</key><string>27.0</string>
  <key>LSArchitecturePriority</key><array><string>arm64</string></array>
</dict>
</plist>
PLIST
first() { "$@" 2>&1 | head -1 | tr -d '"\\'; }
cat > "$app/Contents/Resources/support-manifest.json" <<JSON
{
  "build": "$version",
  "builtAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "macOS": "$(sw_vers -productVersion) ($(sw_vers -buildVersion))",
  "arch": "$(uname -m)",
  "go": "$(go version | awk '{print $3}')",
  "chrome": "$(first "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version)",
  "poppler": "$(first pdfinfo -v)",
  "tesseract": "$(first tesseract --version)",
  "claude": "$(first claude --version)",
  "codex": "$(first codex --version)",
  "agy": "$(first agy --version)"
}
JSON
echo "$app"
