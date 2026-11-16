# Reusable prompt for clear system diagrams

Use this prompt to create or update responsibility, data-flow, and workflow diagrams. It captures the visual and communication conventions of the [V2.2 reference HTML](../diagrams/app-data-flow-v2.2.html) and [standalone SVG](../diagrams/app-data-flow-v2.2.svg). The prompt is self-contained; those files are optional visual references, not required inputs in another project.

Replace the bracketed inputs below, then copy the complete prompt block into the target conversation. Supply the target system's decisions and any existing diagram. When updating a diagram, identify the layout that must be preserved. Style reuse does not transfer the reference project's product requirements or approval decisions.

## Copyable prompt

```text
Create a clear, editable system diagram using the requirements below.

INPUTS
- System or project: [name]
- Purpose: [what the viewer must understand or decide]
- Audience: [domain and assumed knowledge]
- Diagram scope: [responsibility/data flow, workflow detail, or both]
- Authoritative content: [requirements, actors, inputs, outputs, decisions, states, and relationships]
- Decision status: [accepted, provisionally accepted, proposed, open, and deferred items]
- Existing diagram: [attach/provide files, or write "new diagram"]
- Preserve: [layout, node positions, connector geometry, terminology, and detail level, where applicable]
- Requested changes: [specific content or visual changes]
- Output location and filename stem: [destination and name]

PURPOSE AND AUTHORITY
Make ownership, data movement, decisions, and state changes easy to inspect.
Use the supplied content as the source of truth. Do not invent product behavior
to make the diagram look complete. Do not transfer product-specific rules from
a visual reference into the target system.

Keep accepted, provisionally accepted, proposed, open, and deferred status
distinct. Approval of a visual layout does not approve its workflow. Acceptance
of individual steps does not approve an entire state machine. If only an
operation is accepted while its mechanism remains open, label that distinction
explicitly, for example "Operation accepted; recovery open".

Clarify a material ambiguity with one focused question. Continue independent
visual work while awaiting the answer. Mark unresolved behavior visibly rather
than choosing it silently. Do not repeat questions about accepted decisions.
Producing a design artifact does not authorize product implementation, model
execution, or publication.

COMMUNICATION AND CLARITY
Use an academic register suitable for a master's-level researcher with
foundational knowledge. Use short, direct sentences, active voice, one idea
per sentence, consistent terminology, and explicit actors and actions.
Apply ASD-STE100-inspired clarity without claiming formal compliance.

Default conversation style: retain Korean sentence structure, particles, and
endings. Write technical terms and key concepts in English. Express technical
actions as an English term followed by 하다/되다. Full English sentences are
allowed when exact wording is needed. Follow explicit target-language requests.

Use English labels and artifact documentation by default. Preserve established
method, tool, database, and resource names. Do not substitute related but
different concepts. Avoid elementary analogies, slogans, vague qualifiers,
and decorative wording. Do not rewrite existing labels solely to change style
when the user has asked to preserve them.

LEVEL OF DETAIL
Each node represents one meaningful responsibility, operation, decision, or
state. Prefer a concise heading and one short supporting line. Add a second
line only when it prevents a substantive misunderstanding. Put long rationale,
examples, and unresolved questions outside the SVG in a short notes section.

Use specific verb-object labels, such as "Generate review items", "Record user
responses", or "Apply approved changes", when those concepts belong to the
target system. Avoid generic labels such as "Handle everything". A decision
node may instead use a short question with explicitly labeled outgoing routes.

Keep peer nodes at a comparable abstraction level. Do not mix a high-level user
task with low-level implementation functions unless that distinction is the
diagram's purpose. Relationships must be visible in connections and grouping;
the diagram must not become a list of paragraphs inside boxes.

RESPONSIBILITY AND FLOW
For an interactive application, consider four horizontal lanes:
1. User: decisions, approvals, and responses.
2. Frontend: display and input collection.
3. Local backend: generation, processing, persistence, and state.
4. External services: connected accounts, remote execution, or model services.
Adapt or omit lanes when the target system has different actors. Do not invent
an external dependency merely to fill a lane.

Show who produces an item and who responds to it. A frontend displaying a
question is not the actor that generated it. A recorded selection is not
automatically approval or a completed write. Show these distinctions where
they apply to the supplied requirements.

Broad progress generally moves right. Detailed substeps may move downward.
Do not force symmetry or a rigid grid if it obscures relationships. Use branches
for independent work, groups for collections, and feedback routes for reruns
or returns. Total execution count and concurrency are different concepts.
Do not imply an all-results-complete barrier or a mandatory sequence without
an explicit requirement. A connection can express data dependency rather than
chronological execution; make that meaning clear.

For decision routes, name both the condition and destination. Show what state
is retained, changed, or discarded only when the supplied requirements define
it. Do not treat returning to an earlier screen as clearing its state by default.

LAYOUT AND TYPOGRAPHY
Use a light canvas, subtle lane backgrounds, rounded rectangles, generous
internal padding, and clear spacing between lanes. Avoid gradients, shadows,
ornamental illustrations, and decoration that competes with the relationships.
Use system-ui fonts and a consistent hierarchy.

Starting SVG typography: diagram title 34 units, node heading 22, supporting
copy 17, and connector labels 15. Typical box corners use a radius of 14-20
units. These are scalable starting values, not mandatory dimensions. Keep text
legible at the intended reading zoom. Use scrolling and zoom for a wide diagram
instead of shrinking every label until it is unreadable.

When editing an accepted layout, retain existing boxes, lane geometry, ports,
and connector routes unless a requested content change requires an adjustment.
Prefer adding a needed route in an available corridor. Preserve existing
wording except where the content or requested visual change requires an edit.
Identify any necessary layout change rather than silently redesigning the page.

PALETTE
Use these five reference colors:
- Deep blue: #192b8b
- Blue: #3d6ed4
- Turquoise: #76d1d1
- Light aqua: #9ae6e5
- Pale yellow: #fefcc6

Suggested role mapping:
- User nodes: pale yellow fill, deep-blue text and border.
- Frontend nodes: blue fill, white text, deep-blue border.
- Backend nodes: light-aqua fill, deep-blue text and border.
- External-service nodes: deep-blue fill, white text, blue border.
- Turquoise: restrained emphasis or provisional-policy panels.

Use #f5fbfb for the canvas, #263f78 for secondary text, and #b5d9e8 for subtle
lane borders. Optional lane tints are #fffef0, #eef3fc, #edfafa, and #eff1f9.
White is allowed for text, nested items, and neutral surfaces.

Responsibility and decision status are separate dimensions. Keep lane labels
visible. Use explicit status labels and border styles, not color alone:
- Accepted: solid outline.
- Provisionally accepted or proposed: longer dashed outline, with the exact
  status written out so these two statuses are not conflated.
- Open: short dashed outline and an "Open" label; pale-yellow emphasis is
  optional when the owner remains clear from its lane or label.
- Deferred: explicitly labeled "Deferred"; omit from the active flow or place
  in a separate contextual group instead of implying an active stage.

In a workflow-detail view, node fills may encode these statuses because actor
lanes are absent. Include a legend explaining that mapping. Keep strong text
contrast and readable outlines in either view.

CONNECTOR ROUTING
Use orthogonal paths with deliberate horizontal and vertical corridors.
Start and end at distinct ports on node boundaries. Arrowheads must terminate
at the intended boundary, without running through the box or its text.

Suggested edge styles:
- Data/output flow: blue, solid, about 2.6 SVG units wide.
- User response or approval: deep blue, solid, about 2.6 units wide.
- Feedback/control request: deep blue, long dashes such as 10 6.
- Context/reference association: secondary blue, dots/dashes such as 4 6,
  about 2 units wide.
Explain the edge meanings in a compact legend. If an unresolved route also
uses dashes, add an explicit "Open" annotation; an approved feedback route
must not look unapproved merely because it is dashed.

Separate input and output paths. Do not place opposite directions on the same
line. Keep return routes in their own corridors, outside intervening nodes.
Label conditions such as Yes/No close to the branch they describe. Keep labels
clear of path segments, arrowheads, node edges, and other labels.

Avoid crossings where practical. For a necessary crossing that is not a
junction, draw a small bridge/arc with a background-colored mask underneath.
Match the mask to the local lane background. Keep the bridge and mask away
from labels and other connectors. Use an explicit junction marker only when
paths truly join. Do not allow overlaps to imply data merging accidentally.

OUTPUT
Deliver a self-contained HTML file with inline SVG and a matching standalone
SVG file. Use editable SVG text and paths, inline CSS, and minimal JavaScript.
Avoid external fonts, libraries, or network dependencies. Use a stable SVG
viewBox, accessible title/description, and unique element IDs.

For a large diagram, include Fit width, 100%, a zoom control, scrolling, and an
SVG download link. Keep supporting notes separate from the diagram. Any
scenario controls must explore the design only; they must not execute product
operations or imply that those operations have been implemented.

Use one canonical current version and update its entry-point links. Preserve
history through the project's established versioning practice. Do not remove
unrelated artifacts or create competing copies without a clear version role.

VALIDATION AND DELIVERY
Check SVG/XML parsing, unique IDs, marker references, local links, embedded
versus standalone SVG equality, and JavaScript syntax. When preserving an
existing layout, compare the original box and connector geometry explicitly.

Render and inspect the overview and dense areas at readable scale. Check for
clipped text, weak contrast, ambiguous crossings, misplaced arrowheads, and
labels touching paths. Inspect new feedback routes especially carefully.
When browser access is available, verify zoom, scrolling, download, and any
scenario controls. A static SVG render does not verify browser interaction.
Report checks that could not be performed without claiming runtime validation.

Review the diff and preserve unrelated work. Finish with links to the artifacts,
a concise account of substantive changes, remaining open decisions, and material
validation limits. Keep design validation distinct from verified application
behavior. Do not commit, push, or publish unless the user has authorized it.
```

## Example task input

```text
System or project: [your system]
Purpose: Show which actor produces, inspects, approves, and stores each result.
Audience: Researchers familiar with the domain, without assuming implementation knowledge.
Diagram scope: Responsibility and data flow, with a separate detail view if needed.
Authoritative content: [paste the target system's requirements]
Decision status: [mark each accepted requirement, proposal, and open question]
Existing diagram: [attach the current HTML/SVG, or state that none exists]
Preserve: Existing actor lanes, box placement, connector geometry, and detail level.
Requested changes: [state the actual changes; do not inherit this repository's workflow]
Output location and filename stem: [destination]/system-flow-v1
```
