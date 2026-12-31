// Package logging keeps the app's log lines: in memory for the log page,
// on disk for later, and pushed to whoever subscribes.
package logging

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Level is how important a log line is.
type Level uint8

// The four levels, from the most to the least verbose.
const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

// String names the level.
func (l Level) String() string {
	switch l {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARNING"
	default:
		return "ERROR"
	}
}

// Passes reports whether a line of this level passes a filter, which is
// "ALL" or the name of the least important level to show.
func (l Level) Passes(filter string) bool {
	switch filter {
	case "INFO":
		return l >= LevelInfo
	case "WARNING":
		return l >= LevelWarn
	case "ERROR":
		return l >= LevelError
	default:
		return true
	}
}

// Entry is one log line.
type Entry struct {
	ID     string
	Level  Level
	Time   time.Time
	Source string
	Text   string
}

// Bus collects log lines and hands them to its subscribers.
type Bus struct {
	mu      sync.Mutex
	entries []Entry
	limit   int
	seq     uint64
	verbose bool
	subs    map[int]func(Entry)
	nextSub int
	file    *os.File
	path    string
}

// New returns a bus that keeps the last limit lines and appends them to
// the file at path. An empty path keeps the lines in memory only.
func New(path string, limit int) *Bus {
	if limit < 1 {
		limit = 2000
	}
	b := &Bus{limit: limit, subs: map[int]func(Entry){}, path: path}
	if path != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
			if f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644); err == nil {
				b.file = f
			}
		}
	}
	return b
}

// Path is the log file's path, empty when the bus keeps no file.
func (b *Bus) Path() string { return b.path }

// SetVerbose turns debug lines on or off.
func (b *Bus) SetVerbose(v bool) {
	b.mu.Lock()
	b.verbose = v
	b.mu.Unlock()
}

// Verbose reports whether debug lines are kept.
func (b *Bus) Verbose() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.verbose
}

// Log adds a line. Debug lines are dropped unless verbose is on.
func (b *Bus) Log(level Level, source, format string, args ...any) {
	b.mu.Lock()
	if level == LevelDebug && !b.verbose {
		b.mu.Unlock()
		return
	}
	b.seq++
	e := Entry{
		ID:     fmt.Sprintf("%d", b.seq),
		Level:  level,
		Time:   time.Now(),
		Source: source,
		Text:   fmt.Sprintf(format, args...),
	}
	b.entries = append(b.entries, e)
	if len(b.entries) > b.limit {
		b.entries = append([]Entry(nil), b.entries[len(b.entries)-b.limit:]...)
	}
	if b.file != nil {
		fmt.Fprintf(b.file, "%s [%s] %s: %s\n", e.Time.Format("2006-01-02 15:04:05"), e.Level, e.Source, e.Text)
	}
	subs := make([]func(Entry), 0, len(b.subs))
	for _, fn := range b.subs {
		subs = append(subs, fn)
	}
	b.mu.Unlock()
	for _, fn := range subs {
		fn(e)
	}
}

// Debugf logs a debug line.
func (b *Bus) Debugf(source, format string, args ...any) { b.Log(LevelDebug, source, format, args...) }

// Infof logs an info line.
func (b *Bus) Infof(source, format string, args ...any) { b.Log(LevelInfo, source, format, args...) }

// Warnf logs a warning line.
func (b *Bus) Warnf(source, format string, args ...any) { b.Log(LevelWarn, source, format, args...) }

// Errorf logs an error line.
func (b *Bus) Errorf(source, format string, args ...any) { b.Log(LevelError, source, format, args...) }

// Entries returns the lines kept, oldest first.
func (b *Bus) Entries() []Entry {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]Entry(nil), b.entries...)
}

// Subscribe calls fn with every line added from now on, and returns the
// function that stops it.
func (b *Bus) Subscribe(fn func(Entry)) func() {
	b.mu.Lock()
	id := b.nextSub
	b.nextSub++
	b.subs[id] = fn
	b.mu.Unlock()
	return func() {
		b.mu.Lock()
		delete(b.subs, id)
		b.mu.Unlock()
	}
}

// Clear drops the lines kept in memory. The file keeps them.
func (b *Bus) Clear() {
	b.mu.Lock()
	b.entries = nil
	b.mu.Unlock()
}

// Close closes the log file.
func (b *Bus) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.file == nil {
		return nil
	}
	err := b.file.Close()
	b.file = nil
	return err
}
