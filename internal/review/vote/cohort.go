package vote

import (
	"errors"
	"fmt"
)

// CallStatus is the observed state of one planned call for one review item.
// The caller classifies observations; this package does not infer causes.
type CallStatus string

const (
	// StatusUsable: a structurally valid candidate exists for the item.
	StatusUsable CallStatus = "usable"
	// StatusAbsent: the call is terminal and has no candidate for the item.
	StatusAbsent CallStatus = "absent"
	// StatusInvalid: the call is terminal and its output is structurally invalid.
	StatusInvalid CallStatus = "invalid"
	// StatusRunning: the call has not reached a terminal observation.
	StatusRunning CallStatus = "running"
	// StatusExecutionUnknown: dispatch or completion cannot be established.
	StatusExecutionUnknown CallStatus = "execution_unknown"
)

func (s CallStatus) valid() bool {
	switch s {
	case StatusUsable, StatusAbsent, StatusInvalid, StatusRunning, StatusExecutionUnknown:
		return true
	}
	return false
}

// Terminal reports whether the status is a terminal observation.
// Running and execution_unknown calls are never relabeled as failed.
func (s CallStatus) Terminal() bool {
	return s == StatusUsable || s == StatusAbsent || s == StatusInvalid
}

// CallObservation is one planned call's observation for one aligned item.
type CallObservation struct {
	CallKind    string     `json:"callKind,omitempty"`
	CallID      string     `json:"callId"`
	Order       int        `json:"order"` // original 1-based planned order, not completion order
	Status      CallStatus `json:"status"`
	CandidateID string     `json:"candidateId,omitempty"`
	// Projection is the versioned value projection compared for equivalence.
	// It excludes generation metadata such as call IDs and timestamps.
	Projection []byte `json:"projection,omitempty"`
}

// Cohort is one approved run's planned calls for one aligned review item.
type Cohort struct {
	RunID        string            `json:"runId"`
	PlannedCalls int               `json:"plannedCalls"`
	Calls        []CallObservation `json:"calls"`
}

// ErrInvalidCohort marks a structurally invalid cohort or selection.
var ErrInvalidCohort = errors.New("invalid cohort")

func invalidf(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidCohort, fmt.Sprintf(format, args...))
}

// Validate checks the cohort's structural invariants.
func (c Cohort) Validate() error {
	if c.RunID == "" {
		return invalidf("empty run ID")
	}
	if !ValidCount(c.PlannedCalls) {
		return invalidf("invalid planned count %d", c.PlannedCalls)
	}
	if len(c.Calls) != c.PlannedCalls {
		return invalidf("%d observations for %d planned calls", len(c.Calls), c.PlannedCalls)
	}
	seenOrder := make(map[int]bool, len(c.Calls))
	seenCall := make(map[string]bool, len(c.Calls))
	seenCandidate := make(map[string]bool, len(c.Calls))
	for _, o := range c.Calls {
		if o.CallKind != c.Calls[0].CallKind {
			return invalidf("mixed call kinds")
		}
		if o.CallID == "" {
			return invalidf("empty call ID at order %d", o.Order)
		}
		if seenCall[o.CallID] {
			return invalidf("duplicate call ID %q", o.CallID)
		}
		seenCall[o.CallID] = true
		if o.Order < 1 || o.Order > c.PlannedCalls {
			return invalidf("call %q order %d outside 1..%d", o.CallID, o.Order, c.PlannedCalls)
		}
		if seenOrder[o.Order] {
			return invalidf("duplicate order %d", o.Order)
		}
		seenOrder[o.Order] = true
		if !o.Status.valid() {
			return invalidf("call %q has unknown status %q", o.CallID, o.Status)
		}
		if o.Status == StatusUsable {
			if o.CandidateID == "" {
				return invalidf("usable call %q has no candidate ID", o.CallID)
			}
			if seenCandidate[o.CandidateID] {
				return invalidf("duplicate candidate ID %q", o.CandidateID)
			}
			seenCandidate[o.CandidateID] = true
		} else if o.CandidateID != "" {
			return invalidf("call %q with status %q carries candidate %q", o.CallID, o.Status, o.CandidateID)
		}
	}
	return nil
}

// ValidCount reports whether a single method may have this many voters.
func ValidCount(n int) bool { return n == 1 || n == 3 || n == 5 }
