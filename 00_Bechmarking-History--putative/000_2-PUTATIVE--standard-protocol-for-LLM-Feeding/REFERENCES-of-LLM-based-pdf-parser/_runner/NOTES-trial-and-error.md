# Trial-and-error notes: isolated Codex survey runs

Date: 2026-12-14. Environment: macOS (Darwin 27.2.0), codex-cli 0.177.3, `/usr/bin/sandbox-exec`.

These notes record what failed, why, and the fix. They apply to the runner in this directory. Category runs cannot read this file (it is outside their workspace).

## Goal

Run five independent web surveys (categories A–E) with Codex `gpt-6.3-astra`, effort medium. Each run must read and write only its own category directory.

## 1. Model and flag discovery

| Finding | How it was found |
|---|---|
| `codex debug models` prints the model catalog as JSON (slug, reasoning efforts, visibility, web-search support). | `codex debug --help` |
| `gpt-6.3-astra` is listed, default effort `medium`, web search `text_and_image`. It is already the default in `~/.codex/config.toml`. | catalog + config |
| Live web search is the **top-level** flag `--search`. `codex --search exec ...` parses; `codex exec --search ...` fails (exit 2). | direct test |
| `-c model_reasoning_effort=medium` still works, but `-c` is marked deprecated. | `codex exec --help` |
| `codex exec` has `-C/--cd`, `--add-dir` (extra writable dirs), `--skip-git-repo-check`, `--json`, `--ephemeral`. | `codex exec --help` |

## 2. Why Codex's own sandbox was not used for read isolation

- `-s workspace-write` restricts **writes**. It does not restrict **reads** outside the workspace.
- Codex has named permission profiles (`-P/--permission-profile`, `[permissions.<name>.filesystem]`, `deny_read`, `default_permissions`). The exact TOML schema is not documented in `--help`; only fragments are visible in the binary strings. Writing a profile would have been guesswork.
- Decision: wrap the whole Codex process in an outer macOS Seatbelt profile (`survey.sb`) and pass `--dangerously-bypass-approvals-and-sandbox` to Codex. The flag's help text names this case ("environments that are externally sandboxed"). Nested Seatbelt sandboxes are not used.

## 3. Seatbelt rule precedence (first failure)

First profile:

```scheme
(deny  file-read-data (subpath HOME))
(allow file-read* file-write* (subpath WS))       ; intended override
```

Result: reads inside `WS` and `~/.codex` were **blocked**. Writes worked.

Cause: in Seatbelt, a later rule overrides an earlier one only for the **same operation name**. `allow file-read*` does not override a more specific `deny file-read-data`.

Fix: use identical operation names in deny and allow rules:

```scheme
(deny  file-read-data (subpath HOME))
(allow file-read-data (subpath WS))
```

`file-write*` rules were already symmetric, so writes were unaffected.

Why `file-read-data` and not `file-read*` for the deny: denying all of `file-read*` also blocks `stat`/metadata on ancestor directories, which breaks path resolution. With `file-read-data` denied, contents and directory listings are blocked, but `stat` works. Residual leak: a run can test whether a path exists if it already knows the exact path.

## 4. Codex config loading fails outside the workspace (second failure)

`sandbox-exec ... codex login status` run from the parent directory failed:

```
Error loading configuration: Operation not permitted (os error 1)
```

The same command run with the process cwd inside `WS` printed `Logged in using ChatGPT`.

Cause: Codex resolves project-level configuration from the **process cwd** at startup. `-C` sets the agent's working root, but it is applied after config loading. When the cwd is unreadable under the sandbox, config loading fails.

Fix: `run_survey.sh` runs `cd "$WS"` before `sandbox-exec`.

Note: `log show --predicate 'sender == "Sandbox"'` returned no denial lines in this environment, so the cause was found by changing the cwd, not from the sandbox log.

## 5. Protecting the instruction files

- `setup_workspaces.py` writes `SURVEY-INSTRUCTIONS.md` and `ENTRY-TEMPLATE.md` with mode `444`.
- Mode `444` alone is not enough: the owner can `chmod` it back. `survey.sb` therefore adds a `deny file-write*` rule on both literal paths. Under the sandbox, write, delete, and `chmod` on these files all fail (tested).
- `setup_workspaces.py --force` restores write permission before regenerating, outside the sandbox.

## 6. Instructions as files, not prompt text

The prompt is one line that points to the two files. Reasons:

- Reads outside `WS` are blocked, so every reference document must be inside `WS`.
- The instruction that produced a result stays next to that result.
- One template in `_runner/` renders all five categories, so only the scope text differs.

## 7. Logs written by the runner, not by Codex

`-o/--output-last-message` would make Codex write into `_runs/`, which is outside `WS` and blocked. The runner shell opens `_runs/<ID>-<ts>.{jsonl,stderr,meta}` before starting `sandbox-exec`, so Codex only writes to inherited stdout/stderr.

## 8. Verification performed before launch

- Shell tests under the profile: 16/16 as expected (own workspace read/list/write allowed; instruction write/delete/chmod blocked; parent, sibling category, `_runner/`, repository `AGENTS.md`, `001` outputs, `~/.zshrc`, `~/Documents` blocked; sibling write blocked; `~/.codex` read and `/tmp` write allowed).
- One real `codex exec` smoke test (gpt-6.3-astra, effort low, `--ephemeral`, about 6.7k tokens): own file readable; `ls ..`, sibling read, `~/.zshrc`, and `touch` on the instruction file all returned `Operation not permitted`. No files were created.
- Not tested before launch: web search inside the sandbox. Network is not restricted by `survey.sb`.

## 9. Known limits

- Network is open. The ban on downloading PDFs or cloning repositories is an instruction, not a sandbox rule.
- Paths outside `$HOME` (for example `/tmp`, `/opt/homebrew`, system paths) stay readable. They hold no project data.
- `~/.codex` is readable and writable, so a run can see other Codex sessions stored there. Concurrent runs share it.

## 10. Launch record

- 2026-12-14: `_runner/run_all.sh` started A–E in parallel (gpt-6.3-astra, medium, `--search`). Results: see `../_runs/` and the section below.

## 11. Startup observations (first minute of the 2026-12-14 runs)

- Web search works inside the sandbox: each of A–E logged two `web_search` items within the first minute.
- Each run read `SURVEY-INSTRUCTIONS.md` and `ENTRY-TEMPLATE.md` first, as the prompt asked.
- Non-fatal error 1 (stderr, all runs): `codex_core::agents_md: error trying to find AGENTS.md docs: Operation not permitted`. Codex searches parent directories for `AGENTS.md`; the sandbox blocks this. Intended effect: the repository `AGENTS.md` does not reach the survey runs.
- Non-fatal error 2 (JSONL `error` item, all runs): `Codex could not update marketplace obsidian-skills: ... unable to access '~/.gitconfig': Operation not permitted`. Codex's plugin marketplace update runs `git ls-remote`, which reads `~/.gitconfig`. Harmless for the survey. Option for later runs: allow read of `~/.gitconfig` only, or run with `--ignore-user-config` (this also drops the user's plugins and project trust settings; not tested).
- stderr shows `Reading additional input from stdin...`. The runs continued, so stdin did not block. For unattended runs, `< /dev/null` in `run_survey.sh` would make this explicit (not applied yet).

## 12. Post-run observations (2026-12-14 runs)

| ID | Duration | Entries | Web searches | Shell commands | Input tokens (cached) | Output tokens | Exit |
|---|---|---:|---:|---:|---|---:|---:|
| A | 5 m 35 s | 15 | 53 | 22 | 817k (779k) | 8.7k | 0 |
| B | 7 m 10 s | 14 | 36 | 4 | 1,209k (1,165k) | 10.5k | 0 |
| C | 5 m 47 s | 16 | 47 | 3 | 983k (933k) | 10.0k | 0 |
| D | 6 m 25 s | 22 | 35 | 4 | 1,143k (1,085k) | 10.1k | 0 |
| E | 6 m 53 s | 20 | 49 | 27 | 1,287k (1,252k) | 10.6k | 0 |

Checks after the runs (scripted):

- Format: all 87 entries have every frontmatter field and all four body sections; `slug` equals the file name; `category` matches the directory; `verification: not-verified` everywhere. `INDEX.md` row counts equal entry counts. `SUMMARY.md` and `RUN-NOTES.md` have all required sections.
- Instruction integrity: `SURVEY-INSTRUCTIONS.md` and `ENTRY-TEMPLATE.md` in all five directories are byte-identical to a fresh render of the templates.
- Sandbox: one denial in all runs: A ran `git status --short -- .`, which needs the parent `.git`. No command used `curl`, `wget`, `git clone`, package managers, `..`, or `~/`.
- Repository: `git status` shows no changes outside the untracked benchmark folders.

Observations for the next protocol version:

- C quoted `primary_url` values (`"https://..."`); the other categories did not. YAML accepts both, but a strict parser or a naive validator may not. Option: state "unquoted URL" in the template.
- Relevance is skewed to `high` (A 12/15, B 11/14, E 17/20). The template gives no calibration rule. Option: define `high` as "directly answers Q1–Q4 for scientific PDFs".
- D wrote 22 entries with no `file_change` events, so it wrote files through shell commands. This is allowed; it only changes how the log must be read.
- E overlaps A–C (olmOCR, OmniDocBench, MinerU2.5, Nougat, GROBID, Docling, Marker, and others), as expected.
- Several items carry 2025–2026 dates. Their existence and the reported numbers are not verified. Source URLs were not re-opened after the runs.
