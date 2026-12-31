package logging

import (
	"path/filepath"
	"testing"
)

func TestBusKeepsLinesAndWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "app.log")
	b := New(path, 10)
	defer b.Close()

	b.Infof("test", "hello %s", "world")
	b.Warnf("test", "careful")
	if got := len(b.Entries()); got != 2 {
		t.Fatalf("kept %d lines, want 2", got)
	}
	if b.Entries()[0].Text != "hello world" {
		t.Fatalf("text %q", b.Entries()[0].Text)
	}
	if b.Path() != path {
		t.Fatalf("path %q, want %q", b.Path(), path)
	}
}

func TestDebugNeedsVerbose(t *testing.T) {
	b := New("", 10)
	b.Debugf("test", "hidden")
	if len(b.Entries()) != 0 {
		t.Fatal("a debug line must be dropped while verbose is off")
	}
	b.SetVerbose(true)
	b.Debugf("test", "shown")
	if len(b.Entries()) != 1 {
		t.Fatal("a debug line must be kept while verbose is on")
	}
}

func TestSubscribeAndUnsubscribe(t *testing.T) {
	b := New("", 10)
	seen := 0
	off := b.Subscribe(func(Entry) { seen++ })
	b.Infof("test", "one")
	off()
	b.Infof("test", "two")
	if seen != 1 {
		t.Fatalf("subscriber saw %d lines, want 1", seen)
	}
}

func TestLimitAndClear(t *testing.T) {
	b := New("", 3)
	for i := 0; i < 5; i++ {
		b.Infof("test", "line %d", i)
	}
	entries := b.Entries()
	if len(entries) != 3 || entries[0].Text != "line 2" {
		t.Fatalf("kept %d lines starting at %q", len(entries), entries[0].Text)
	}
	b.Clear()
	if len(b.Entries()) != 0 {
		t.Fatal("Clear must drop the lines kept in memory")
	}
}

func TestLevelPasses(t *testing.T) {
	cases := []struct {
		level  Level
		filter string
		want   bool
	}{
		{LevelDebug, "ALL", true},
		{LevelDebug, "INFO", false},
		{LevelInfo, "INFO", true},
		{LevelWarn, "INFO", true},
		{LevelWarn, "ERROR", false},
		{LevelError, "ERROR", true},
	}
	for _, c := range cases {
		if got := c.level.Passes(c.filter); got != c.want {
			t.Errorf("%s against %s = %v, want %v", c.level, c.filter, got, c.want)
		}
	}
}
