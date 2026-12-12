#!/bin/bash
# Build and open the quit-spine decision prototype.
#   ./build.sh            build, then open (menu bar only)
#   ./build.sh --dock     build, then open with a Dock icon and badge
#   ./build.sh --no-open  build only
#   ./build.sh --check    automated checks: no browser, token written to out/token
set -euo pipefail
cd "$(dirname "$0")"
APP=out/QuitSpine.app
pkill -f "$APP/Contents/MacOS/" 2>/dev/null || true
rm -rf "$APP"; mkdir -p "$APP/Contents/MacOS"
go build -o "$APP/Contents/MacOS/quitspine-backend" ./backend
swiftc -O -swift-version 6 -o "$APP/Contents/MacOS/QuitSpine" launcher/main.swift
cp launcher/Info.plist "$APP/Contents/Info.plist"
codesign --force --sign - "$APP/Contents/MacOS/quitspine-backend"
codesign --force --sign - "$APP"
rm -f out/launcher.log out/backend.log out/token
echo "built $APP"
case "${1:-}" in
  --no-open) ;;
  --dock) open "$APP" --args --dock ;;
  --check) open "$APP" --args --no-browser --expose-token ;;
  *) open "$APP" ;;
esac
