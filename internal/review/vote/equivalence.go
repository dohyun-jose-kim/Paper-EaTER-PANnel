package vote

// Profile defines candidate equivalence for one review item. Two usable
// observations are equivalent when their keys are equal. A key-based profile
// keeps the relation transitive.
//
// Candidate equivalence remains an open human decision (H-01). Callers must
// record Profile.ID() with every tally so a later policy change is traceable.
type Profile interface {
	ID() string
	Key(CallObservation) string
}

// ExactProjection compares the exact projection bytes. It applies no
// whitespace, notation, Unicode or semantic normalization.
//
// Status: LLM-Proposed conservative profile (contracts.md, U-05/H-01). It may
// expose extra disagreements for human review; it never hides one.
type ExactProjection struct{}

// ExactProjectionID identifies the ExactProjection profile version.
const ExactProjectionID = "exact-projection/v0"

func (ExactProjection) ID() string { return ExactProjectionID }

func (ExactProjection) Key(o CallObservation) string { return string(o.Projection) }
