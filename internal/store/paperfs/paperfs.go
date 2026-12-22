// Package paperfs holds the durable file primitives for paper-local
// authority: atomic file replacement, an append-only JSONL event log with
// torn-tail detection, and fingerprint-checked publication.
//
// Durability: (*os.File).Sync uses F_FULLFSYNC on darwin. After a rename or a
// file creation the parent directory is synced as well. A record counts as
// acknowledged only after its bytes and fsync return without error.
// EV-04 evidence for this package is recorded in docs/evidence/ev-04.md.
package paperfs

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// crashPoint is a test hook. Production code leaves it nil.
var crashPoint func(name string)

func hit(name string) {
	if crashPoint != nil {
		crashPoint(name)
	}
}

// SyncDir fsyncs a directory so that entry creation and renames persist.
func SyncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(d.Sync(), d.Close())
}

// WriteAtomic replaces path with data: write a unique temporary file in the
// same directory, fsync it, rename it over path, then fsync the directory.
// On any error the previous content of path is unchanged and the temporary
// file is removed.
func WriteAtomic(path string, data []byte, perm os.FileMode) (err error) {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer func() {
		if err != nil {
			f.Close()
			os.Remove(tmp)
		}
	}()
	if err = f.Chmod(perm); err != nil {
		return err
	}
	if _, err = f.Write(data); err != nil {
		return err
	}
	hit("atomic:before-sync")
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	hit("atomic:before-rename")
	if err = os.Rename(tmp, path); err != nil {
		return err
	}
	hit("atomic:before-dirsync")
	return SyncDir(dir)
}

// Fingerprint identifies file content for freshness checks.
type Fingerprint struct {
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// FingerprintFile reads path and returns its fingerprint.
func FingerprintFile(path string) (Fingerprint, error) {
	f, err := os.Open(path)
	if err != nil {
		return Fingerprint{}, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return Fingerprint{}, err
	}
	return Fingerprint{Size: n, SHA256: hex.EncodeToString(h.Sum(nil))}, nil
}

// ErrExternalEdit reports that a file changed after its fingerprint was taken.
var ErrExternalEdit = errors.New("paperfs: file changed since its fingerprint was taken")

// PublishIfUnchanged replaces path with data only if path still has the
// expected fingerprint. The caller must hold the paper mutation gate; the
// check and the rename then form one serialized step for this process.
// An editor outside the app can still race between the check and the rename;
// the window is the duration of one rename.
func PublishIfUnchanged(path string, expected Fingerprint, data []byte, perm os.FileMode) error {
	cur, err := FingerprintFile(path)
	if err != nil {
		return err
	}
	if cur != expected {
		return fmt.Errorf("%w: %s", ErrExternalEdit, filepath.Base(path))
	}
	return WriteAtomic(path, data, perm)
}

// Event is one log record. Seq starts at 1 and increases by 1.
type Event struct {
	Seq     int64           `json:"seq"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Log is an append-only JSONL event log.
type Log struct {
	mu   sync.Mutex
	path string
	f    *os.File
	next int64
	size int64 // bytes through the last acknowledged record
}

// Errors returned by OpenLog and Replay.
var (
	ErrTornTail     = errors.New("paperfs: torn tail after last complete record")
	ErrCorruptLog   = errors.New("paperfs: corrupt record before the tail")
	ErrSeqViolation = errors.New("paperfs: sequence gap or duplicate")
)

// ReplayResult describes a log read.
type ReplayResult struct {
	Events   []Event
	GoodSize int64 // bytes through the last complete record
	TailSize int64 // bytes after GoodSize (0 if clean)
}

// Replay reads every complete record. A final segment without a newline, or a
// final line that does not decode, is a torn tail: it is reported, never
// silently dropped. A bad line followed by more lines is corruption.
func Replay(path string) (ReplayResult, error) {
	var res ReplayResult
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return res, nil
	}
	if err != nil {
		return res, err
	}
	off := int64(0)
	for len(data) > 0 {
		i := bytes.IndexByte(data, '\n')
		if i < 0 {
			res.TailSize = int64(len(data))
			return res, ErrTornTail
		}
		var e Event
		if derr := json.Unmarshal(data[:i], &e); derr != nil || e.Seq == 0 {
			if len(data) == i+1 {
				res.TailSize = int64(len(data))
				return res, ErrTornTail
			}
			return res, fmt.Errorf("%w at byte %d", ErrCorruptLog, off)
		}
		if e.Seq != int64(len(res.Events))+1 {
			return res, fmt.Errorf("%w: seq %d at byte %d", ErrSeqViolation, e.Seq, off)
		}
		res.Events = append(res.Events, e)
		off += int64(i + 1)
		res.GoodSize = off
		data = data[i+1:]
	}
	return res, nil
}

// QuarantineTail moves a torn tail into "<path>.torn-<offset>" and truncates
// the log to its last complete record. The tail bytes are preserved.
func QuarantineTail(path string) (string, error) {
	res, err := Replay(path)
	if !errors.Is(err, ErrTornTail) {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	q := path + ".torn-" + strconv.FormatInt(res.GoodSize, 10)
	if err := WriteAtomic(q, data[res.GoodSize:], 0o600); err != nil {
		return "", err
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return "", err
	}
	if err := errors.Join(f.Truncate(res.GoodSize), f.Sync(), f.Close()); err != nil {
		return "", err
	}
	return q, nil
}

// OpenLog opens or creates the log. It refuses a log with a torn tail or
// corruption; the caller must decide on QuarantineTail first.
func OpenLog(path string) (*Log, []Event, error) {
	res, err := Replay(path)
	if err != nil {
		return nil, nil, err
	}
	_, statErr := os.Stat(path)
	created := errors.Is(statErr, os.ErrNotExist)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o600)
	if err != nil {
		return nil, nil, err
	}
	if created {
		if err := errors.Join(f.Sync(), SyncDir(filepath.Dir(path))); err != nil {
			f.Close()
			return nil, nil, err
		}
	}
	return &Log{path: path, f: f, next: int64(len(res.Events)) + 1, size: res.GoodSize}, res.Events, nil
}

// Append writes one record and fsyncs. It returns the acknowledged sequence
// number. On error the record is not acknowledged and the log is closed for
// writing; reopen and replay before writing again.
func (l *Log) Append(typ string, payload any) (int64, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return 0, errors.New("paperfs: log closed after a failed append")
	}
	var raw json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return 0, err
		}
		raw = b
	}
	line, err := json.Marshal(Event{Seq: l.next, Type: typ, Payload: raw})
	if err != nil {
		return 0, err
	}
	line = append(line, '\n')
	n := len(line)
	w := bufio.NewWriterSize(l.f, len(line))
	hit("append:before-write")
	if crashPoint != nil {
		// Write half the record first so a crash here leaves a torn tail.
		half := len(line) / 2
		if _, err := w.Write(line[:half]); err == nil {
			w.Flush()
		}
		hit("append:mid-write")
		line = line[half:]
	}
	_, err = w.Write(line)
	if err == nil {
		err = w.Flush()
	}
	hit("append:before-sync")
	if err == nil {
		err = l.f.Sync()
	}
	if err != nil {
		// A failed write or fsync can leave visible but unacknowledged bytes
		// (observed on APFS: write succeeds, fsync returns ENOSPC). Truncate
		// back to the last acknowledged record so replay does not show them.
		rb := errors.Join(l.f.Truncate(l.size), l.f.Sync())
		l.f.Close()
		l.f = nil
		if rb != nil {
			return 0, fmt.Errorf("%w; rollback to %d bytes failed: %v", err, l.size, rb)
		}
		return 0, err
	}
	seq := l.next
	l.next++
	l.size += int64(n)
	hit("append:after-sync")
	return seq, nil
}

// Close closes the log.
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

// WriteImmutable publishes synced bytes once. Concurrent identical publications
// and retries are idempotent. LLM-Proposed storage primitive for pipeline records.
func WriteImmutable(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".publish-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err = errors.Join(err, tmp.Sync(), tmp.Close()); err != nil {
		return err
	}
	if err = os.Link(tmp.Name(), path); errors.Is(err, os.ErrExist) {
		old, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(old, data) {
			return fmt.Errorf("immutable record differs: %s", path)
		}
	} else if err != nil {
		return err
	}
	return SyncDir(dir)
}

func Digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func WriteRecord(path string, value any) error {
	b, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return WriteImmutable(path, b)
}
