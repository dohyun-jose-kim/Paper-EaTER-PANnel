// Package appsettings stores the settings that apply to the whole app,
// across all profiles. The file is <data root>/settings.json.
package appsettings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"

	"github.com/dohyun-jose-kim/Paper-EaTER-PANnel/internal/store/paperfs"
)

const (
	Schema = 1
	// MaxConcurrency is the highest accepted number of simultaneous model
	// calls. LLM-Proposed: the supported maximum is undecided (issue 4).
	MaxConcurrency = 8
	// The trash period is in whole days (LLM-Confirmed, issue 22).
	DefaultTrashRetentionDays = 30
	MinTrashRetentionDays     = 1
	MaxTrashRetentionDays     = 365
	// legacyMaxTrashRetentionDays is the earlier bound. A file can still hold
	// a period up to this value.
	legacyMaxTrashRetentionDays = 3650
)

// Values are the settings. A missing field takes its default.
type Values struct {
	Concurrency        int `json:"concurrency"`
	TrashRetentionDays int `json:"trashRetentionDays"`
}

func Defaults() Values {
	return Values{Concurrency: 1, TrashRetentionDays: DefaultTrashRetentionDays}
}

// ErrInvalid reports a value outside its range.
var ErrInvalid = errors.New("invalid setting")

// ErrBroken reports that the settings file could not be read. The file is
// left as it is. The store works with defaults until the user repairs it.
var ErrBroken = errors.New("settings file is broken")

func (v Values) Validate() error {
	if v.Concurrency < 1 || v.Concurrency > MaxConcurrency {
		return fmt.Errorf("%w: concurrency must be 1 to %d", ErrInvalid, MaxConcurrency)
	}
	if v.TrashRetentionDays < MinTrashRetentionDays || v.TrashRetentionDays > MaxTrashRetentionDays {
		return fmt.Errorf("%w: trashRetentionDays must be %d to %d", ErrInvalid, MinTrashRetentionDays, MaxTrashRetentionDays)
	}
	return nil
}

// Store holds the current values. It is safe for concurrent use.
type Store struct {
	path string
	mu   sync.Mutex
	vals Values
	raw  map[string]json.RawMessage // every field of the file, to keep unknown ones
	bad  error
}

// validateKeeping is Validate, but it accepts a trash period over the bound
// when it equals kept, the value already in use from an earlier file.
func (v Values) validateKeeping(kept int) error {
	if v.TrashRetentionDays == kept && kept > MaxTrashRetentionDays && kept <= legacyMaxTrashRetentionDays {
		v.TrashRetentionDays = MaxTrashRetentionDays
	}
	return v.Validate()
}

// Open reads path. An absent file gives the defaults. A broken file gives
// the defaults, a store that refuses to save, and a non-nil Problem.
func Open(path string) *Store {
	s := &Store{path: path, vals: Defaults(), raw: map[string]json.RawMessage{}}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s
	}
	if err != nil {
		s.bad = err
		return s
	}
	if err := s.parse(b); err != nil {
		s.vals, s.raw, s.bad = Defaults(), map[string]json.RawMessage{}, err
	}
	return s
}

func (s *Store) parse(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	if v, ok := raw["schema"]; ok {
		var n int
		if json.Unmarshal(v, &n) != nil || n < 1 || n > Schema {
			return fmt.Errorf("unsupported schema %s", v)
		}
	}
	vals := Defaults()
	for name, dst := range map[string]*int{"concurrency": &vals.Concurrency, "trashRetentionDays": &vals.TrashRetentionDays} {
		if v, ok := raw[name]; ok && json.Unmarshal(v, dst) != nil {
			return fmt.Errorf("field %s is not an integer", name)
		}
	}
	// Load rule for earlier files. A change here must never delete trash
	// sooner than before. 0 meant "delete at the next start" and loads as the
	// default. A period over the bound, up to the earlier bound, stays in use
	// until the user sets a new one. Other values make the file broken, and
	// then nothing expires.
	if vals.TrashRetentionDays == 0 {
		vals.TrashRetentionDays = DefaultTrashRetentionDays
	}
	if err := vals.validateKeeping(vals.TrashRetentionDays); err != nil {
		return err
	}
	s.vals, s.raw = vals, raw
	return nil
}

// Problem returns the reason the file could not be used, or nil.
func (s *Store) Problem() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bad
}

func (s *Store) Get() Values {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.vals
}

// Set validates and saves v. Unknown fields of the file stay. A broken
// file is never overwritten.
func (s *Store) Set(v Values) error {
	// Set writes every field, so an earlier over-range period is not kept.
	if err := v.Validate(); err != nil {
		return err
	}
	_, err := s.Update(func(cur *Values) { *cur = v })
	return err
}

// Update changes the current values with change, then validates and saves
// them in one step. A field that change does not touch keeps its value. It
// returns the saved values.
func (s *Store) Update(change func(*Values)) (Values, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v := s.vals
	change(&v)
	if err := v.validateKeeping(s.vals.TrashRetentionDays); err != nil {
		return s.vals, err
	}
	if s.bad != nil {
		return s.vals, fmt.Errorf("%w: %v", ErrBroken, s.bad)
	}
	out := make(map[string]json.RawMessage, len(s.raw)+3)
	for k, r := range s.raw {
		out[k] = r
	}
	out["schema"], _ = json.Marshal(Schema)
	out["concurrency"], _ = json.Marshal(v.Concurrency)
	out["trashRetentionDays"], _ = json.Marshal(v.TrashRetentionDays)
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return s.vals, err
	}
	if err := paperfs.WriteAtomic(s.path, append(b, '\n'), 0600); err != nil {
		return s.vals, err
	}
	s.vals, s.raw = v, out
	return v, nil
}
