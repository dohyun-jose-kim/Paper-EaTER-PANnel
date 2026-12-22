// LLM-Proposed Phase A wire contract. Existing snapshot fields retain their spelling.
package api

import (
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/cli"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/naming"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/pipeline"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/scheduler"
	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/workspace"
)

type AvailableRoute struct {
	CLI       cli.Name `json:"cli"`
	Model     string   `json:"model"`
	Effort    string   `json:"effort"`
	Available bool     `json:"available"`
	Reason    string   `json:"reason,omitempty"`
}
type RouteChoice struct {
	cli.Profile
}

// PlanRequest always covers the whole paper. Repeats is calls per route; 0 means 1.
type PlanRequest struct {
	Paper   string        `json:"paper"`
	Routes  []RouteChoice `json:"routes"`
	Repeats int           `json:"repeats,omitempty"`
	Prompt  *PromptChoice `json:"prompt,omitempty"`
}

// PromptChoice selects a custom prompt: inline Mode and Text, or the ID of a
// saved prompt of the active profile. Saved excludes Mode and Text.
type PromptChoice struct {
	Mode  string `json:"mode,omitempty"` // "add" | "replace"
	Text  string `json:"text,omitempty"`
	Saved string `json:"saved,omitempty"`
}

// DraftPrompt tells the Plan screen which prompt the draft uses.
type DraftPrompt struct {
	Mode        string `json:"mode"`
	Name        string `json:"name,omitempty"`
	BaseVersion string `json:"baseVersion"`
	Warning     string `json:"warning,omitempty"`
}
type DraftResponse struct {
	RunID     string          `json:"runId"`
	Digest    string          `json:"digest"`
	CallCount int             `json:"callCount"`
	Calls     []RouteCount    `json:"calls"`
	Benchmark []PlanBenchmark `json:"benchmark"`
	Prompt    *DraftPrompt    `json:"prompt,omitempty"`
}
type RouteCount struct {
	Kind string `json:"kind"`
	cli.Profile
	Count          int    `json:"count"`
	AccountVersion string `json:"accountVersion"`
}

// ChangePause is an open pause after a detected CLI change (Confirmed
// 2026-12-13, decision A: pause and ask).
type ChangePause = scheduler.Pause

// PauseResolveRequest answers one pause: "continue" accepts the CLI state
// the pause shows as the run's new baseline; "cancel" records the paused
// calls as cancelled (missing outputs).
type PauseResolveRequest struct {
	ID       int64  `json:"id"`
	Decision string `json:"decision"`
}

// PauseDecision is the paper-local record of a pause decision.
type PauseDecision struct {
	PauseResolveRequest
	Run     string   `json:"run"`
	CLI     cli.Name `json:"cli"`
	Reasons []string `json:"reasons"`
}

type ApproveRequest struct {
	DisplayedDigest string `json:"displayedDigest"`
}
type RunState struct {
	RunID  string `json:"runId"`
	State  string `json:"state"`
	Digest string `json:"digest"`
}
type PaperRecord struct {
	CatalogID    string              `json:"catalogId,omitempty"`
	SourceDigest string              `json:"sourceDigest,omitempty"`
	Role         string              `json:"role,omitempty"`
	Metadata     *workspace.Metadata `json:"metadata,omitempty"`
	Digest       string              `json:"digest"`
	Filename     string              `json:"filename"`
	Title        string              `json:"title"`
	Pages        int                 `json:"pages"`
	LatestRun    *RunState           `json:"latestRun"`
	// DocumentStatus is the status of the latest run's Markdown result.
	// It is empty when that run has no Markdown call.
	DocumentStatus string         `json:"documentStatus,omitempty"`
	ReviewCounts   map[string]int `json:"reviewCounts"`
	// LLM-Proposed: lifecycle summary so aggregate screens need one request.
	Stage     string        `json:"stage"`  // "import" | "plan" | "run" | "review" | "finalize" | "done"
	Status    string        `json:"status"` // "running" | "waiting" | "error" | "done"
	Confirmed bool          `json:"confirmed"`
	Finalize  *FinalizeInfo `json:"finalize,omitempty"`
	Current   *CurrentInfo  `json:"current,omitempty"`
}

// PaperPage is one page of the paper list, returned when GET /api/papers has a limit.
// Total counts the papers that match q, before paging.
type PaperPage struct {
	Items []PaperRecord `json:"items"`
	Total int           `json:"total"`
}

// FinalizeInfo describes an approval whose Apply has not finished.
type FinalizeInfo struct {
	PreviewID string `json:"previewId"`
	Remaining int    `json:"remaining"`
	Blocked   string `json:"blocked,omitempty"`
	Error     string `json:"error,omitempty"` // last Apply error sentence
}

// CurrentInfo names the revision that current.json points to.
type CurrentInfo struct {
	Revision string `json:"revision"`
	Run      string `json:"run"`
}
type PaperDetail struct {
	PaperRecord
	Runs   []RunState `json:"runs"`
	Review string     `json:"review"`
}
type ResponseRequest struct {
	RequestID              string  `json:"requestId"`
	Paper                  string  `json:"paper"`
	Run                    string  `json:"run"`
	Item                   string  `json:"item"`
	Kind                   string  `json:"kind"`
	Candidate              string  `json:"candidate,omitempty"`
	Text                   *string `json:"text,omitempty"`
	Judgment               string  `json:"judgment,omitempty"`
	BaseResponseVersion    *int    `json:"baseResponseVersion"`
	BaseEligibilityVersion *int    `json:"baseEligibilityVersion"`
}
type Versions struct {
	ResponseVersion    int `json:"responseVersion"`
	EligibilityVersion int `json:"eligibilityVersion"`
}
type ReviewSnapshot struct {
	pipeline.Snapshot
	Versions
	Responses  map[string]ResponseRequest `json:"responses"`
	ItemStates map[string]string          `json:"itemStates"`
}
type SavedResponse struct {
	RequestID string `json:"requestId"`
	Versions
}
type PreviewRequest struct {
	Override bool   `json:"override,omitempty"`
	Paper    string `json:"paper"`
	Run      string `json:"run"`
	// NameFields are typed name values. frozenPreview embeds this struct and
	// PreviewContent, so the JSON key must differ from PreviewContent's "name".
	NameFields *NameInput `json:"nameFields,omitempty"`
}

// NameInput holds the five plain name field values typed by the user.
type NameInput struct {
	Year         string `json:"year"`
	Journal      string `json:"journal"`
	ShortName    string `json:"short_name"`
	Title        string `json:"title"`
	OtherDetails string `json:"other_details"`
}

// NameProposal is the proposed export name of one paper and its checks.
type NameProposal struct {
	Fields        naming.Fields   `json:"fields"`
	DisplayName   string          `json:"displayName"`
	Changes       []naming.Change `json:"changes"`
	Missing       []string        `json:"missing"`
	Problem       string          `json:"problem,omitempty"`
	OriginalTitle string          `json:"originalTitle,omitempty"`
	Expected      string          `json:"expected"`
}

// NameState is returned by GET /api/name and POST /api/name.
type NameState struct {
	Current  *workspace.PaperName `json:"current"`
	Proposal NameProposal         `json:"proposal"`
}

type ExportState struct {
	Folder       string `json:"folder,omitempty"`
	Name         string `json:"name,omitempty"`
	Revision     string `json:"revision,omitempty"`
	NameRevision string `json:"nameRevision,omitempty"`
	Images       int    `json:"images"`
	Exported     bool   `json:"exported"`
	Blocked      string `json:"blocked,omitempty"`
}

type ExportRequest struct {
	Paper        string `json:"paper"`
	Name         string `json:"name"`
	Revision     string `json:"revision"`
	NameRevision string `json:"nameRevision"`
}
type PreviewRef struct {
	PreviewID string `json:"previewId"`
	Digest    string `json:"digest"`
}
type Change struct {
	Item     string   `json:"item"`
	Items    []string `json:"items"`
	Run      string   `json:"run"`
	Page     int      `json:"page"`
	CallKind string   `json:"callKind"`
	Kind     string   `json:"kind"`
	Basis    string   `json:"basis"`
	Current  *string  `json:"current,omitempty"`
	Proposed *string  `json:"proposed"`
	Warnings []string `json:"warnings,omitempty"`
}
type Unresolved struct {
	Item   string `json:"item"`
	Page   int    `json:"page"`
	Reason string `json:"reason"`
}

// DocumentChange proposes one whole Markdown result for approval.
type DocumentChange struct {
	CallID string `json:"callId"`
	Digest string `json:"digest"` // SHA-256 of the Markdown text
}
type PreviewContent struct {
	Bibliography *workspace.Metadata `json:"bibliography,omitempty"`
	Changes      []Change            `json:"changes"`
	Unresolved   []Unresolved        `json:"unresolved"`
	Document     *DocumentChange     `json:"document,omitempty"`
	Name         *NameProposal       `json:"name,omitempty"`
	Warnings     []string            `json:"warnings"`
}

// PreviewResponse adds hints that are not part of the approved content.
type PreviewResponse struct {
	PreviewRef
	PreviewContent
	Similar []workspace.Similar `json:"similar,omitempty"`
}
type ConfirmRequest struct {
	PreviewRef
	Decision string `json:"decision"`
}
type ChangeDecision struct {
	ConfirmRequest
	Override bool `json:"override,omitempty"`
	*PreviewContent
}
type Conflict struct {
	Error  string `json:"error"`
	Latest string `json:"latest,omitempty"`
	Digest string `json:"digest,omitempty"`
}
type Notification struct {
	Paper           string `json:"paper,omitempty"`
	Run             string `json:"run,omitempty"`
	SnapshotVersion int64  `json:"snapshotVersion"`
}

// PlanBenchmark uses the Phase A spelling. GET /api/benchmark retains its
// existing keys for clients already consuming that endpoint.
type PlanBenchmark struct {
	Kind                 string             `json:"kind"`
	CLI                  cli.Name           `json:"cli"`
	Model                string             `json:"model"`
	CallCount            int                `json:"callCount"`
	OutcomeRates         map[string]float64 `json:"outcomeRates"`
	WallMSP50            float64            `json:"wallMsP50"`
	WallMSP90            float64            `json:"wallMsP90"`
	WallMSMax            float64            `json:"wallMsMax"`
	TokenUsage           map[string]int64   `json:"tokenUsage"`
	UsageSource          string             `json:"usageSource"`
	CallsWithTokenUsage  int                `json:"callsWithTokenUsage"`
	CompletedPageCohorts int                `json:"completedPageCohorts"`
	Agreement            *float64           `json:"agreement"`
	ReferencedCallPages  int                `json:"referencedCallPages"`
	Accuracy             *float64           `json:"accuracy"`
}
type NoticeAck struct {
	ID string `json:"id"`
}
type FileVaultNotice struct {
	ID      string `json:"id"`
	Off     bool   `json:"off"`
	Warning string `json:"warning,omitempty"`
}
