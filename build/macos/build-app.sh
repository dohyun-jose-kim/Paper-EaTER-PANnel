#!/bin/sh
# Build an ad-hoc signed Paper-EaTER-PANnel.app for local testing (EV-06).
# Output: build/macos/out/Paper-EaTER-PANnel.app (gitignored).
# --dev adds cmd/fakecli under Contents/Resources/fakecli/ and the Info.plist
# key PEPDevFakeCLI; the launcher then runs the backend with -dev-fake-cli and
# its separate -dev data root. A release build has neither.
set -eu
dev=false
if [ "$#" -eq 1 ] && [ "$1" = "--dev" ]; then
  dev=true
elif [ "$#" -ne 0 ]; then
  echo "usage: $0 [--dev]" >&2
  exit 2
fi
here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/../.." && pwd)
out="${PEP_BUILD_OUT:-$here/out}"
app="$out/Paper-EaTER-PANnel.app"
cd "$repo"
export GOCACHE="$PWD/.gocache" GOTMPDIR="$PWD/.tmp" TMPDIR="$PWD/.tmp" GOFLAGS=-mod=readonly GOPROXY=off
mkdir -p "$TMPDIR"
version=$(git -C "$repo" describe --always --dirty)
rm -rf "$app"
mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
# The React UI is built first; go build embeds internal/api/ui/dist.
# Node and npm are build-time only (web/package-lock.json pins every package).
(cd "$repo/web" && npm ci --prefer-offline --no-audit --no-fund --loglevel=error && npm run --silent build)
(cd "$repo" && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -buildvcs=false -trimpath \
  -ldflags "-s -w" -o "$app/Contents/MacOS/paper-eater-pannel" ./cmd/paper-eater-pannel)
cp "$here/launcher/Info.plist" "$app/Contents/Info.plist"
cp "$here/launcher/AppIcon.icns" "$app/Contents/Resources/AppIcon.icns"
cp "$here/launcher/MenuBarIcon.png" "$app/Contents/Resources/MenuBarIcon.png"
cp "$here/launcher/MenuBarIcon@2x.png" "$app/Contents/Resources/MenuBarIcon@2x.png"
plutil -replace CFBundleVersion -string "$version" "$app/Contents/Info.plist"
if $dev; then
  if [ -n "${PEP_TEST_BUNDLE_ID:-}" ]; then plutil -replace CFBundleIdentifier -string "$PEP_TEST_BUNDLE_ID" "$app/Contents/Info.plist"; fi
  mkdir -p "$app/Contents/Resources/fakecli"
  (cd "$repo" && CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -buildvcs=false -trimpath \
    -ldflags "-s -w" -o "$app/Contents/Resources/fakecli/fakecli" ./cmd/fakecli)
  plutil -insert PEPDevFakeCLI -bool true "$app/Contents/Info.plist"
fi
swiftc -O -swift-version 6 -warnings-as-errors -module-cache-path "$TMPDIR/swift-modules" \
  -o "$app/Contents/MacOS/Launcher" "$here/launcher/main.swift" "$here/launcher/dashboard.swift"
first() { "$@" 2>&1 | head -1 | tr -d '"\\'; }
cat > "$app/Contents/Resources/support-manifest.json" <<JSON
{
  "build": "$version",
  "dev": $dev,
  "builtAt": "$(date -u +%Y-%m-%dT%H:%M:%SZ)",
  "macOS": "$(sw_vers -productVersion) ($(sw_vers -buildVersion))",
  "arch": "$(uname -m)",
  "go": "$(go version | awk '{print $3}')",
  "node": "$(first node --version)",
  "npm": "$(first npm --version)",
  "swift": "$(first swiftc --version)",
  "chrome": "$(first "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --version)",
  "poppler": "$(first pdfinfo -v)",
  "tesseract": "$(first tesseract --version)",
  "claude": "$(first claude --version)",
  "codex": "$(first codex --version)",
  "agy": "$(first agy --version)"
}
JSON
if $dev; then codesign --force --sign - "$app/Contents/Resources/fakecli/fakecli"; fi
codesign --force --sign - "$app/Contents/MacOS/paper-eater-pannel"
codesign --force --sign - "$app/Contents/MacOS/Launcher"
codesign --force --sign - "$app"
echo "$app"
