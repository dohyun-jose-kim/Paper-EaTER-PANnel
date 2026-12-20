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
	// DefaultTrashRetentionDays is read by the trash code. The UI does not show it.
	DefaultTrashRetentionDays = 30
	// MaxTrashRetentionDays is an LLM-Proposed sanity bound.
	MaxTrashRetentionDays = 3650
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
	if v.TrashRetentionDays < 0 || v.TrashRetentionDays > MaxTrashRetentionDays {
		return fmt.Errorf("%w: trashRetentionDays must be 0 to %d", ErrInvalid, MaxTrashRetentionDays)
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
	if err := vals.Validate(); err != nil {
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
	if err := v.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bad != nil {
		return fmt.Errorf("%w: %v", ErrBroken, s.bad)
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
		return err
	}
	if err := paperfs.WriteAtomic(s.path, append(b, '\n'), 0600); err != nil {
		return err
	}
	s.vals, s.raw = v, out
	return nil
}
