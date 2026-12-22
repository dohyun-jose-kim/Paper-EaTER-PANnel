# Paper-EaTER-PANnel (AI DRIVEN README FOR NOW... WILL AND MUST BE AMENDED.)

A local macOS app that converts a scientific PDF into one Markdown file for use with an LLM. The app sends the paper to a model through a CLI on your Mac, checks the Markdown for omitted text and shows it beside the PDF for your approval.

**Status: pre-release**, tag [`pre-release-version(usable)`](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/tree/pre-release-version(usable)). Real calls were made with `codex` only. `claude` and `agy` are implemented but have made no real call with the app.

## Workflow

| Step | What happens |
|---|---|
| Import | You drop one or more PDFs. The app copies each PDF into its data folder. |
| Plan | You choose one route (CLI, model, effort) for the paper. Default: `codex`, `gpt-6.3-astra`, `medium`. |
| Run | The app makes one call for the whole paper. `codex` receives every page as a 130 dpi image plus the PDF text layer; `claude` and `agy` receive the PDF file. |
| Check | Without an LLM, the app compares the Markdown with the PDF text. It warns when text or references appear to be missing. It never blocks approval. |
| Review | The PDF (left) scrolls beside the Markdown (right). A red box marks each figure, table and equation region that the Markdown references. |
| Confirm | You edit the proposed file name and click Yes. The app writes `paper.md`, `figures/<id>.png` and `provenance.json`. |
| Export | The app copies the result to `exports/<name>/`. |

The Markdown has one title and ten fixed sections: `01. Bibliographic Metadata`, `02. Abstract`, `03. Figures & Tables`, `04. Main Text`, `05. Conclusion`, `06. Resources`, `07. Declarations`, `08. References`, `09. Supplementary Materials`, `10. VERBATIM-NOISE`. The app stores a result without them as invalid, with the reason.

## Data

All data stays in `~/Library/Application Support/Paper-EaTER-PANnel`: profiles, imported PDFs, results and exports. The only data that leaves your Mac is the paper input of a call, sent by the CLI to its model service under your own account.

## Requirements

| Tool | Purpose |
|---|---|
| macOS on Apple silicon | Platform |
| Google Chrome | The app UI opens in Chrome |
| `codex`, `claude` or `agy`, signed in | Model calls; at least one |
| Poppler: `pdfinfo`, `pdftotext`, `pdftoppm` | Page count, text layer, page images |
| Go 1.27.5, Node 22+ with npm, Swift 6 Command Line Tools | Build only |

## Build and run

```sh
build/macos/build-app.sh                       # builds build/macos/out/Paper-EaTER-PANnel.app
open build/macos/out/Paper-EaTER-PANnel.app    # adds a menu bar item; it opens the UI in Chrome
```

Development, with fake CLIs and data under `.tmp/` (no model calls):

```sh
scripts/dev            # run the app and open Chrome
scripts/dev --app      # run it through the dev app bundle
scripts/test           # import-to-export flow in headless Chrome
scripts/test-outline   # Review PDF box positions on 4 page-geometry fixtures
```

## Repository

| Path | Contents |
|---|---|
| `cmd/paper-eater-pannel/` | App entry point and command-line flags |
| `internal/` | Go backend: HTTP API, SQLite workspace, run lifecycle, scheduler, CLI adapters, Poppler access |
| `web/` | React/TypeScript UI; the build goes to `internal/api/ui/dist` and is embedded in the Go binary |
| `build/macos/` | Menu bar launcher (Swift) and the bundle script |
| `docs/` | Decisions, open work, design language, system design |
| `00_Bechmarking-History--putative/` | Model prompt, Markdown format and parser experiment records |

## Documentation

- [Development README](readme-dev-v0.1.md): toolchain versions, flags and design history.
- [Design status](docs/design-status.md): every decision with its status (Confirmed, LLM-Confirmed, LLM-Proposed, Unresolved).
- [Open design](docs/open-design.md): current handoff and open work.
- [Design language](docs/design-language.md): visual rules for all screens.
- [Parser decisions and experiments](00_Bechmarking-History--putative/LLM-parser-decisions-and-experiments-history.md).
