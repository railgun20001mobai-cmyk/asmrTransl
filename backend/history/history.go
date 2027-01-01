// Package history keeps the runs that finished: what was processed,
// where the output went and how long it took. The record survives
// restarts in one JSON file.
package history

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Entry is one finished run.
type Entry struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Input     string `json:"input"`
	State     string `json:"state"`
	Outputs   []string `json:"outputs,omitempty"`
	Error     string `json:"error,omitempty"`
	Mode      string `json:"mode,omitempty"`
	Source    string `json:"sourceLanguage,omitempty"`
	Target    string `json:"targetLanguage,omitempty"`
	Content   string `json:"outputContent,omitempty"`
	Format    string `json:"subtitleFormat,omitempty"`
	StartedAt time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
}

// Duration is how long the run took.
func (e Entry) Duration() time.Duration { return e.FinishedAt.Sub(e.StartedAt) }

// Log is the record of finished runs, newest last.
type Log struct {
	path    string
	limit   int
	mu      sync.Mutex
	entries []Entry
	seq     int
	subs    map[int]func([]Entry)
	nextSub int
}

// Open reads the log kept at path, keeping at most limit entries. An
// empty path keeps the entries in memory only.
func Open(path string, limit int) (*Log, error) {
	if limit < 1 {
		limit = 200
	}
	l := &Log{path: path, limit: limit, subs: map[int]func([]Entry){}}
	if path == "" {
		return l, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return l, nil
		}
		return l, fmt.Errorf("history: read %s: %w", path, err)
	}
	if len(data) == 0 {
		return l, nil
	}
	if err := json.Unmarshal(data, &l.entries); err != nil {
		l.entries = nil
		return l, fmt.Errorf("history: parse %s: %w", path, err)
	}
	if len(l.entries) > limit {
		l.entries = append([]Entry(nil), l.entries[len(l.entries)-limit:]...)
	}
	l.seq = len(l.entries)
	return l, nil
}

// Path is the file the log is kept in, empty when it is in memory only.
func (l *Log) Path() string { return l.path }

// Add appends a run, filling its ID and time, and writes the file.
func (l *Log) Add(e Entry) Entry {
	l.mu.Lock()
	l.seq++
	if e.ID == "" {
		e.ID = fmt.Sprintf("h%d", l.seq)
	}
	if e.FinishedAt.IsZero() {
		e.FinishedAt = time.Now()
	}
	l.entries = append(l.entries, e)
	if len(l.entries) > l.limit {
		l.entries = append([]Entry(nil), l.entries[len(l.entries)-l.limit:]...)
	}
	_ = l.saveLocked()
	snapshot := append([]Entry(nil), l.entries...)
	subs := l.subsLocked()
	l.mu.Unlock()
	for _, fn := range subs {
		fn(snapshot)
	}
	return e
}

// Entries returns the runs, oldest first.
func (l *Log) Entries() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]Entry(nil), l.entries...)
}

// Clear drops every run and rewrites the file.
func (l *Log) Clear() {
	l.mu.Lock()
	l.entries = nil
	l.seq = 0
	_ = l.saveLocked()
	l.mu.Unlock()
	l.notify()
}

// Subscribe calls fn with the whole record whenever it changes, and
// returns the function that stops it.
func (l *Log) Subscribe(fn func([]Entry)) func() {
	l.mu.Lock()
	id := l.nextSub
	l.nextSub++
	l.subs[id] = fn
	snapshot := append([]Entry(nil), l.entries...)
	l.mu.Unlock()
	fn(snapshot)
	return func() {
		l.mu.Lock()
		delete(l.subs, id)
		l.mu.Unlock()
	}
}

func (l *Log) subsLocked() []func([]Entry) {
	out := make([]func([]Entry), 0, len(l.subs))
	for _, fn := range l.subs {
		out = append(out, fn)
	}
	return out
}

func (l *Log) notify() {
	l.mu.Lock()
	snapshot := append([]Entry(nil), l.entries...)
	subs := l.subsLocked()
	l.mu.Unlock()
	for _, fn := range subs {
		fn(snapshot)
	}
}

func (l *Log) saveLocked() error {
	if l.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(l.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(l.entries, "", "  ")
	if err != nil {
		return err
	}
	tmp := l.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, l.path)
}
