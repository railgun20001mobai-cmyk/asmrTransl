package history

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenMissingFileStartsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	log, err := Open(path, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Entries()) != 0 {
		t.Fatalf("entries %+v", log.Entries())
	}
	if log.Path() != path {
		t.Fatalf("path %q", log.Path())
	}
}

func TestAddKeepsNewestLastAndWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	log, err := Open(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		e := log.Add(Entry{Kind: "task", Title: "a", Input: "in.srt", State: "done"})
		if e.ID == "" {
			t.Fatal("Add must give the entry an ID")
		}
	}
	entries := log.Entries()
	if len(entries) != 2 {
		t.Fatalf("kept %d entries, want the newest 2", len(entries))
	}
	again, err := Open(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Entries()) != 2 {
		t.Fatalf("reopened with %d entries", len(again.Entries()))
	}
	if again.Entries()[1].State != "done" {
		t.Fatalf("entry %+v", again.Entries()[1])
	}
}

func TestAddFillsFinishedAt(t *testing.T) {
	log, _ := Open("", 5)
	e := log.Add(Entry{State: "failed", Title: "a"})
	if e.FinishedAt.IsZero() {
		t.Fatal("Add must fill the finishing time")
	}
}

func TestSubscribeSeesAddAndClear(t *testing.T) {
	log, _ := Open("", 5)
	seen := 0
	off := log.Subscribe(func([]Entry) { seen++ })
	log.Add(Entry{Title: "a", State: "done"})
	log.Clear()
	off()
	log.Add(Entry{Title: "b", State: "done"})
	if seen < 3 {
		t.Fatalf("subscriber saw %d updates, want at least 3", seen)
	}
	if len(log.Entries()) != 1 {
		t.Fatalf("entries after clear and add: %+v", log.Entries())
	}
}

func TestOpenReportsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path, 5); err == nil {
		t.Fatal("a broken file must be reported")
	}
}

func TestDuration(t *testing.T) {
	start := time.Now()
	e := Entry{StartedAt: start, FinishedAt: start.Add(2 * time.Second)}
	if e.Duration() != 2*time.Second {
		t.Fatalf("duration %v", e.Duration())
	}
}
