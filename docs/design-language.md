# Design language — plain research tool

Status: the **direction** is Confirmed by the user (2026-12-12): mix the arXiv listing pages and sourcehut, and remove the generated "AI look". The numerical values and example styling rules are LLM-Proposed unless marked otherwise. Use this file for the React UI and native views. Update it instead of restating rules elsewhere.

## Shared layout and navigation

**Confirmed direction, 2026-12-17.** See the [decision record](design-status.md#frontend-and-launcher-decisions).

- Align the header, navigation, compact pipeline diagram, title, content origin and primary action area on one responsive grid. Allow the Review panes to span the workspace. Avoid independent pixel offsets for each screen.
- Start with profile selection and creation on a cover page. Show the chosen profile’s Dashboard after activation. Peter Pan artwork on the cover is optional.
- Keep pipeline progress visible throughout the workflow. Open the Dashboard directly or expand a stage in context. Show the unit beside each count. Distinguish ongoing work, user confirmation and persistence, including unsaved changes after navigation.
- Use the project mascot temporarily on the app and Dock. Simplify the menu bar icon and Chrome favicon. These placements are exceptions to the default rules for decoration.

**Design checks.** Compare the same content across screens and at different widths. Check long titles, queue responses, benchmark columns, zoom and keyboard focus. Preserve the PDF aspect ratio and the alignment of source outlines. Use text in addition to any color or motion cue. See [#25](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/25), [#26](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/26), [#27](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/27), [#36](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/36), [#37](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/37), [#39](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/39), [#42](https://github.com/dohyun-jose-kim/Paper-EaTER-PANnel/issues/42).

## Content limits for every screen

**Confirmed (user), 2026-12-20.** Check each design against the [screen consequences](design-status.md#screen-consequences) before comparing layouts. They list what a screen must not show.

## Why

A generic generated interface comes from choices that nobody made: default fonts, default palettes, decorative cards and stock phrases. Requests such as "less AI-like" do not fix this. Fixed, checkable rules do. This file holds those rules.

## How to use the references

The arXiv and sourcehut values below are **reference observations only** (Confirmed by the user, 2026-12-12). They explain why those pages read as plain and human-made. Do not copy their values, layouts or look. Over-imitation is a failure mode of its own: this product is an application with its own tasks, not a listing page or a forge. Take the principle (hierarchy from type and spacing, flat elements, function first) and decide the product's own values.

## Design process: show alternatives

When a design choice is open, present **comparable alternatives** whenever possible: two or three variants of the same screen or component, side by side, with the same data, plus a short note on the trade-off. The user chooses. Do not present a single finished design as the only option. Record the chosen variant and the rejected ones in `design-status.md`.

## What the references show (observed 2026-12-12)

| Reference | Observed values | Lesson |
|---|---|---|
| arXiv listing (`/list/cs.LG/new`) | White page, black text. One sans family (Lucida Grande / Helvetica stack) for content. Title 18 px bold, authors 14 px, subjects 11.7 px. List as `dt`/`dd` with a 40 px indent and about 13 px between entries. Default blue links (`#0000ee`). One dark header strip (`#1c1a17`) with plain text links. Inputs: 1 px grey border, square corners. | Density and hierarchy come from size, weight and indentation, not from boxes. The identifier line, the bold title and the metadata lines are enough. |
| sourcehut (`sourcehut.org`) | Generic `sans-serif`, 16 px, text `#212529`. Content width 960 px. Headings 19–21 px bold with a 1 px rule under them. Buttons: 1 px dark border, 0 radius, no shadow, 14.4 px text; primary is flat blue. Flat tinted notice boxes. | Every element is a rule, a border or plain text. No radius, no shadow, no gradient. Function first. |

Not measured: sourcehut application pages returned a bot check and were not inspected further.

## Rules (LLM-Proposed)

These values are the product's own starting point. They follow the principles above, not the reference values. Change them through compared alternatives.

**Type**
- One family: the system UI sans stack (`-apple-system, "Segoe UI", Helvetica, Arial, sans-serif`). One monospace stack for identifiers, digests, page numbers and timings.
- Sizes: 12, 13, 14, 16, 18, 20 px only. Body 14 px in dense views, 16 px in reading views. Titles bold, not larger than 20 px.
- No italic accent words, no display serif, no letter-spaced uppercase labels above headings.

**Color** — seven roles, flat only

| Role | Value | Use |
|---|---|---|
| Ink | `#1c1a17` | Text, header strip background |
| Muted | `#6b6760` | Metadata lines, secondary text |
| Rule | `#d9d6d0` | 1 px borders and separators |
| Link / primary | `#1a4fd6` | Links and the one primary action per screen |
| Attention | `#9a5b00` on `#fff6e0` | Waiting reviews, long calls, holds |
| Error | `#b3261e` on `#fdecea` | Failed or invalid calls, blocked actions |
| Region | `#e0201b` | Box over each region that a result crops as an image, in the Review PDF (user, 2026-12-22) |

Background is white. No gradients, no glass, no glow, no colored shadows. Status colors carry meaning only; never use them as decoration.

**Shape and space**
- Corners 0–2 px. Borders 1 px. No box shadows.
- Spacing scale 4, 8, 12, 16, 24 px. Use 960 px as a proposed reading measure within the grid. Let data tables and Review use the available width.
- Lists before cards. A paper is a list entry (identifier line, bold title, metadata line), like an arXiv listing. Use a table when the user compares values.

**Components**
- Header: one dark strip with the product name as plain text, text links, and the global run status (calls, reviews waiting, Quit…).
- Tabs: text with a 2 px underline on the active tab.
- Buttons: flat, 1 px border, square. One primary button per screen.
- Notices: flat tinted box with a 1 px left or full border and one sentence.
- Icons: none by default. Use text labels. No emoji. Keep the confirmed identity placements above.
- Motion: none, except an immediate state change. No fade-in on sections, no typing effect.

**Copy**
- Plain and specific: "3 of 12 calls done", not "Your insights are on the way".
- Name the actor and the action. No marketing tone, no taglines, no decorative headings.
- Numbers, IDs and digests in monospace.

## Chosen base

V2 Workbench table (Confirmed by the user, 2026-12-12, from three compared variants): tables and rule-separated sections; status, counts, votes and changes in aligned columns. Long titles wrap inside their column. V1 Dense list and V3 Calm reading were not chosen.

Review layout: A 3-pane (Confirmed by the user, 2026-12-12): item queue | source page with region highlight | candidates with vote counts, full width. B drawer and C single card were not chosen.

## Screen mapping

| Screen | Pattern |
|---|---|
| Library | arXiv-style list: identifier (monospace) · status · bold title · authors/pages line |
| Plan | Form in sections with rule headings; a plain table for call counts, estimated time and benchmark records |
| Review | Full-width workspace; source page and candidates side by side; vote counts as plain numbers |
| Confirm | Change set as a table or a diff list; Yes / No as two flat buttons, neither preselected |
| Result | Definition list of outcome fields; history as a dated list |

## Review checklist

Apply the confirmed placement exceptions above when reviewing these defaults.

- Gradient, glass, glow or decorative illustration
- Cream or beige page background, display serif headline, italic accent word
- Small uppercase label above every heading
- Identical cards with the same shadow in a grid
- Emoji or decorative icons
- Fade-in or typing animation
- Marketing or vague copy
- More than one primary button on a screen

## Sources

- arXiv listing and sourcehut home page, computed styles read in a browser on 2026-12-12.
- [Anti AI slop ban list](https://github.com/Laith0003/ux-skill/wiki/Anti-AI-slop-ban-list); [How to fix the AI-generated look](https://dev.to/alanwest/how-to-fix-the-ai-generated-look-in-your-frontend-1ahh); [How to Fix AI Slop in Web Design](https://capitalandcompute.net/blog/fix-ai-slop-design/)
- [「AI가 만든 것 같다」는 인상은 어디서 오는가](https://braindetox.kr/posts/ai_design_tell_detection.html); [AI 홈페이지 디자인이 어색할 때](https://tilnote.io/pages/6b11f7339ce5bbb9505b84eb)
- [NN/g: Handmade designs](https://nngroup.com/articles/handmade-designs); [CodeZine](https://codezine.jp/article/detail/23015)
- [kopfundstift: KI-Slop](https://kopfundstift.de/ki-slop/); [drweb: KI-Ästhetik](https://www.drweb.de/ki-aesthetik-generischer-look/)
