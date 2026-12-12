// Package vote tallies one review item's candidates within one run cohort and
// resolves the explicit pending-override route.
//
// Trace:
//   - SR-06 (Confirmed): missing outputs stay in the planned-call denominator;
//     A / A / missing / missing / missing is a disclosed 2/5 failed outcome.
//   - SR-17 (Confirmed): explicit human selection first; otherwise strict
//     majority; otherwise original-order query 1 with an arbitrary-fallback
//     warning.
//   - H-01 (Confirmed 2026-12-12): if query 1 has no usable candidate at the
//     query-1 fallback, select the first usable candidate in original call
//     order.
//   - Failure boundary (Confirmed 2026-12-12): an item has an overall failed
//     outcome when usable candidates are at most half of the planned calls.
//     The override route then requires a user decision instead of an
//     automatic selection.
//   - docs/system-design/contracts.md, "Voting and late candidates"
//     (LLM-Confirmed mechanics).
//
// LLM-Proposed parts: the exact-bytes equivalence profile (H-01 equivalence
// remains open) and the conservative awaiting_calls result when non-terminal
// calls leave the outcome undetermined.
//
// Not covered: dispatch, CLI output classification, alignment, cross-run
// pooling, cohort snapshot timing, persistence, notification and Apply. The
// package performs no I/O; callers persist the returned values.
package vote
