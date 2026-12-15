# Track E screen variants

Open `compare.html` directly in a browser. Choose Library, Plan, Review, Confirm or Result to load the same example in all three panes. Each pane is interactive and has its own in-memory session. Choosing another screen resets the panes. On narrow displays, scroll the comparison horizontally.

For the full-width prototype, open `index.html?v=1`, `index.html?v=2` or `index.html?v=3`. Opening `index.html` directly defaults to V1. No server, build or network connection is required.

| Variant | Presentation axis | Trade-off |
| --- | --- | --- |
| V1 Dense list | 14 px body, short metadata lines, 4 px row padding | More titles and decisions fit in view. Adjacent entries have less separation. |
| V2 Workbench table | Paper status and page counts, candidate votes, and current/proposed changes in columns | Values align across rows. Long text wraps earlier in narrow panes. |
| V3 Calm reading | 16 px body, narrower text pages, 16 px row padding, stacked plan and result sections | More room for passages and individual decisions. Lists and forms take more scrolling. |

## Review and run flows

- Open the Kiilu paper to compare layouts A (queue, page and candidates), B (queue in a drawer) and C (source crop and candidates in one card). Changing layout keeps the current item and its responses. On narrow screens the full-page layouts stack.
- Select or edit a candidate and inspect the change set. No returns to review with selections intact. Yes applies content and naming changes together. Unresolved items require the checkbox. Expand **Mock Apply scenario** to simulate a failed write.
- Open the quantum paper for a seeded result, dated history and downloadable JSON handoff. The geolocation paper starts with 3 of 12 calls complete.
- Use **Import paper** to choose a sample or drop a matching PDF. Set scope, call kinds, repeats, routes and concurrency. Approve the estimate, then start and complete the simulated run. Requesting a rerun retains the paper’s selections. Quit offers simulated stop and background choices.

## Design checklist

Pass means the rejection condition is absent. The comparison remains open for a design decision.

| Rejection condition | V1 | V2 | V3 |
| --- | --- | --- | --- |
| Gradient, glass, glow or decorative illustration | Pass | Pass | Pass |
| Cream/beige background, display serif or italic accent | Pass | Pass | Pass |
| Small uppercase label above every heading | Pass | Pass | Pass |
| Identical shadowed cards in a grid | Pass | Pass | Pass |
| Emoji or decorative icons | Pass | Pass | Pass |
| Fade-in or typing animation | Pass | Pass | Pass |
| Marketing or vague copy | Pass | Pass | Pass |
| Multiple primary buttons on one screen | Pass | Pass | Pass |

## Fixtures

All variants read the same embedded copy of `mock.json` in `index.html` for local-file compatibility. Keep the copies synchronized when editing data. Reloading restores the three original papers. Estimates use synthetic timings and round batch durations up to minutes. Votes, responses, writes and history are simulated.

The two source images reproduce pages 1–2 of *A standardized schema for automated meta-analysis of white-matter tracts literature* by Stephen Kiilu, Kimberly L. Ray, Austin J. Leigh and Franco Pestilli (arXiv 2612.13658v1, CC BY 4.0 per fixture manifest). The outline marks the review region. Other fixture papers use a labelled placeholder.
