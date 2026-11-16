# System design — draft 0.1

Status: a concrete design proposal for review. The user authorized system design on 2026-11-16. The proposed stack and mechanisms are not yet approved. No application implementation or model evaluation is included.

Updated: 2026-11-16.

Start with the [system connection diagram — HTML](diagrams/system-connections.html) / [SVG](diagrams/system-connections.svg). It separates existing product constraints, proposed components and connections, and unresolved implementation boundaries. The [V2.3 application flow and review wireframe](../diagrams/app-data-flow-v2.3.html) remains the frontend planning baseline. Detailed screen design is deferred. The [companion review flow](../diagrams/review-workflow.html) remains the reference for review, override, and termination.

## How to read the status

| Status | Meaning in this draft |
|---|---|
| **Confirmed** | An existing user decision. Follow its link to the decision record. A technology's documented capability is not a confirmed product decision. |
| **Proposed** | A concrete answer supplied by the assistant for review. The proposed design can be assessed now, although feasibility evidence may still be incomplete. |
| **Unresolved** | A required part of the design does not yet have an adequate answer. Each entry states what is missing, why it is missing, and what would resolve it. This is distinct from a complete proposal awaiting approval. |
| **Provisionally accepted / Deferred** | Preserve these existing statuses where applicable. Do not turn a provisional dependency group or a postponed screen decision into a confirmed requirement. |

## Confirmed — constraints carried into this design

| Existing decision | Consequence for system design |
|---|---|
| Local macOS browser application; English UI; Codex CLI and Claude Code as initial routes | Keep a local application boundary and route-specific adapters. See [confirmed requirements](../design-status.md#decisions-confirmed-on-2026-11-14). |
| Approved execution scope; 1/3/5 total calls; per-call route/model choices | Separate the execution plan from concurrent scheduling. A retry that creates another model call needs its own authorization. See [rerun decisions](../design-status.md#pending-rerun-options-clarified-on-2026-11-14). |
| Source fidelity, structured results, and separate retained candidates | Compare corresponding source elements; agreement is not source verification. See [representation](../design-status.md#accepted-internal-representation). |
| Item responses accumulate; final Yes approves the shown set for Apply; No returns with selections retained | Save review responses separately from approval and actual Apply outcomes. See [review transitions](../design-status.md#item-by-item-review-and-yesno-confirmation). |
| Rejection leaves an item unresolved; explicit selection may follow a disclosed 2/5 failure; missing-content decisions belong to the user | Preserve failure, agreement, human selection, override, and unresolved information separately. See [review policy](../design-status.md#review-policy-clarifications--2026-11-16). |
| Accepted per-paper files; manual output deletion; document summary and references with separate full history | Preserve portable paper records. A database must not silently replace them. See [workspace](../design-status.md#naming-convention-and-proposed-workspace-structure), [retention](../design-status.md#result-retention-clarified-on-2026-11-14), and [provenance](../design-status.md#initial-provenance-placement-and-next-scenario). |

These constraints do not approve the complete historical six-stage workflow. The full traceability table, including provisionally accepted linked changes, is in [requirements](requirements.md).

## Proposed — concrete design supplied in this draft

| ID | Proposed answer | Reason and detailed specification |
|---|---|---|
| P-01 | TypeScript + React frontend, built with Vite | Keep the V2.3 review views in an application-specific UI. Treat assistant-ui as an optional conversation component. LibreChat remains a comparison alternative, not a dependency of this proposal. See [local runtime](local-runtime-spec.md). |
| P-02 | One Go backend with internal modules and Go CLI adapters | Centralize scheduling, validation, review state, and canonical file publication. Separate CLI processes do the approved model work. No separate wrapper language or desktop shell is required by this proposal. See [architecture](architecture.md). |
| P-03 | Loopback HTTP JSON commands and SSE notifications | Use durable command acknowledgments, request identifiers, and authoritative snapshots on reconnect. SSE supplies notifications; it does not guarantee durable delivery. See [architecture](architecture.md). |
| P-04 | One independently configured provider session per approved call, with a dedicated staging area | Preserve call identity and candidate isolation. Validate outputs before publication. A working directory alone does not establish filesystem protection; U-01 remains a release blocker for execution. See [local runtime](local-runtime-spec.md). |
| P-05 | SQLite for operational state and derived indexes; per-paper files for domain history | Queue/lease/session records require DB recovery. Only derived indexes can be rebuilt from files. Serialize writes and propose explicit rollback-journal settings. See [local runtime](local-runtime-spec.md). |
| P-06 | Immutable approval snapshot, staged result revisions, and an Apply intent journal | Bind final approval to the exact displayed content and names. Retain prior results and record partial failures. This does not promise atomicity across all files and SQLite. See [architecture](architecture.md). |
| P-07 | Loopback-only server, per-launch session token, Origin/Host checks, scoped paths, and CLI-managed authentication | Limit local application commands and keep credentials out of paper provenance. Actual CLI permission isolation remains U-01. See [architecture](architecture.md). |
| P-08 | Embed built frontend assets in the Go application; use PDF.js for browser source display | Avoid a separate Node runtime for the application UI. Required CLI/PDF dependencies remain separate. PDF text extraction and OCR are not selected. See [local runtime](local-runtime-spec.md). |

The connection diagram visualizes these proposals. Component boundaries, API contracts, storage authority, and six end-to-end scenarios are specified in [architecture](architecture.md). Local paths, languages, formats, database roles, CLI evidence, and dependency boundaries are specified in [local runtime](local-runtime-spec.md).

## Unresolved — parts that are not yet adequately specified

| ID | Missing design answer | Why it is not filled in | Evidence or decision needed; affected area |
|---|---|---|---|
| U-01 | Exact CLI launch, input, permissions, cancellation, and resume profiles | Official documentation and local help show capabilities, but do not prove isolation or complete input delivery in this workflow. | Verify each route against controlled fixtures and forbidden paths. This gates CLI execution and current-document protection. |
| U-02 | Source-faithful PDF extraction, coordinate mapping, alignment, and OCR path | A PDF viewer or readable text output does not establish preservation of source order, line breaks, notation, figures, or captions. | Compare candidate tools against representative source fixtures and define fidelity checks. This gates source preparation and reliable comparison. |
| U-03 | Go SQLite driver, supported runtime versions, migration and build details | No driver/build combination has been selected or tested on the intended macOS architectures. | Check driver APIs, bundled SQLite version, build requirements, and backup support. This gates an installable persistence layer. |
| U-04 | Complete crash recovery, directory durability, partial rename, backup, and deletion rules | The draft supplies write ordering and recovery records, not verified filesystem guarantees or every user recovery action. | Trace crash points and external edits; define consistency watermarks and missing-file/deletion handling. This gates reliable Apply and restart. |
| U-05 | Cross-run voting eligibility and unavailable-query-1 automatic fallback | These are remaining product policies. The accepted planned-call denominator does not settle either case. | Review one concrete scenario at a time with the user. Explicit human selection and missing-content choice remain available under accepted rules. |
| U-06 | Distribution package, supported macOS/architectures, installation and update path | No support matrix, signed package, or dependency/license inventory has been chosen. | Review the intended user environment and packaging options, including signing/notarization. This gates distribution. |
| U-07 | Initial concurrency, timeout, usage/cost, and performance defaults | No project measurements or account-specific entitlement evidence support numerical defaults. | Gather authorized measurements and distinguish observed, estimated, and unknown usage. This gates operational defaults, not the accepted 1/3/5 call choices. |

U-05 needs product judgment. U-01–U-04 and U-06–U-07 primarily need engineering evidence; recovery behavior and distribution support can also require user choices. Listing a gap does not authorize model calls or implementation experiments.

## Document authority and next review

[Design status](../design-status.md#system-design-draft-01--2026-11-16) records the user's design authorization and the unapproved proposal boundary. [Open design](../open-design.md#system-design-draft-01--2026-11-16) tracks the next decisions and evidence. Detailed documents develop the design without duplicating the complete product specification.

Review P-01/P-02/P-08 as the proposed runtime boundary first. Then inspect P-05/P-06 through saved selection, final-confirmation No, Apply failure, and restart scenarios. Record any accepted subset explicitly. Do not use approval of the diagram's appearance as approval of every mechanism.

## Validation boundary

Primary technical documentation and local CLI version/help output inform this draft. No model calls, application implementation, database creation, or recovery experiments were performed. Local documentation checks and static diagram inspection validate the artifacts only. Browser interaction is unverified because local HTML navigation was blocked by browser URL policy. V2.3 remains the unchanged frontend baseline.
