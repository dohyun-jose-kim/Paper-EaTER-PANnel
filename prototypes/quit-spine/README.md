# Quit-spine decision prototype

Status: decision artifact for H-03 (quit route). Not product code. Fake processing only; no provider call.

It tests one structure: the dashboard stays in a Chrome tab, and a small native launcher adds a menu bar spine panel and handles quit events.

```text
Chrome tab (dashboard, Quit… dialog, beforeunload guard)
   │  fetch-SSE + POST, token header, 127.0.0.1
fake backend (Go)  ◄── spawned by ──  QuitSpine launcher (Swift: menu bar spine, Apple Event quit, notification)
```

## Run

```bash
./build.sh          # menu bar only
./build.sh --dock   # also a Dock icon with a progress badge
```

`build.sh` needs Go and the Xcode Command Line Tools. Output goes to `out/` (gitignored), with `launcher.log` and `backend.log`.

## What to try

1. Click the menu bar icon to open the spine panel. Drag the panel away to detach it.
2. Close the dashboard tab. Chrome asks Leave / Cancel. After Leave, a notification (or the spine panel, if notifications are off) appears after 5 s.
3. Press Quit… in the tab, in the spine panel, or (with `--dock`) quit from the Dock. Each path offers the same three choices.
4. After "Keep running in background", closing the tab gives no prompt and no notice.

The fake run makes call 3 last 35 s, which shows the long-call notice after 20 s.
