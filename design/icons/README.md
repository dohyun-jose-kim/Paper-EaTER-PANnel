# Replaceable Application Icons (#42)

Temporary placeholder icon assets derived from `design/mascot/peter-pan/` without modifying the original master files.

## Asset Locations

| Target | File | Notes |
|---|---|---|
| macOS app & Dock icon | `build/macos/launcher/AppIcon.icns` | Referenced by `CFBundleIconFile` in `build/macos/launcher/Info.plist` and packaged by `build/macos/build-app.sh` into `Contents/Resources/AppIcon.icns`. |
| macOS menu bar icon | `build/macos/launcher/MenuBarIcon.png`, `MenuBarIcon@2x.png` | 18 × 18 pt monochrome silhouette loaded as `isTemplate = true` in `build/macos/launcher/main.swift` so Light and Dark appearances tint automatically. Falls back to SF Symbol if absent. |
| Chrome favicon | `web/src/assets/favicon.png` | Referenced by `web/index.html` and bundled by Vite into `/ui/assets/favicon-<hash>.png` (served locally under the existing CSP). |
| Optional Profile cover mascot | `web/src/assets/mascot.svg` | Imported by `web/src/screens/Profiles.tsx` for the optional cover artwork toggle on `Profile cover` (#37). |

## Replacement Procedure

Replacing the temporary Peter Pan artwork requires no changes to application, progress, or navigation logic:

1. Replace the source artwork or directly overwrite the target files above with matching dimensions (`AppIcon.icns`, 18 × 18 / 36 × 36 template PNGs for menu bar, 64 × 64 PNG for favicon, SVG for optional cover art).
2. To regenerate all derived assets from `design/mascot/peter-pan/original-approved.png` and `mascot.svg`, run:

```sh
python3 design/icons/build-icons.py
```

3. Rebuild the web bundle (`cd web && npm run build`) so `internal/api/ui/dist` picks up the updated favicon and cover SVG.
4. Rebuild the macOS bundle (`build/macos/build-app.sh` or `--dev`) when ready to verify Finder, Dock, and menu bar appearance.
