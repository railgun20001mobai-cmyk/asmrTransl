package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSplitTemplate(t *testing.T) {
	got := SplitTemplate(`prog --model "my model.gguf" --flag 'a b' plain`)
	want := []string{"prog", "--model", "my model.gguf", "--flag", "a b", "plain"}
	if len(got) != len(want) {
		t.Fatalf("split %q", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("token %d = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSplitTemplateKeepsWindowsPaths(t *testing.T) {
	got := SplitTemplate(`C:\tools\prog.exe -m C:\models\a.gguf`)
	if len(got) != 3 || got[0] != `C:\tools\prog.exe` || got[2] != `C:\models\a.gguf` {
		t.Fatalf("split %q", got)
	}
}

func TestSetOption(t *testing.T) {
	command := []string{"prog", "--model", "old", "--port", "1"}
	command = SetOption(command, []string{"--model", "-m"}, "--model", "new")
	if command[2] != "new" {
		t.Fatalf("replacing a value gave %q", command)
	}
	command = SetOption(command, []string{"--port"}, "--port", "2")
	if command[4] != "2" {
		t.Fatalf("replacing the port gave %q", command)
	}
	command = SetOption(command, []string{"--threads"}, "--threads", "8")
	if command[len(command)-2] != "--threads" || command[len(command)-1] != "8" {
		t.Fatalf("appending gave %q", command)
	}
	equals := SetOption([]string{"prog", "--model=old"}, []string{"--model"}, "--model", "new")
	if equals[1] != "--model=new" {
		t.Fatalf("replacing an = form gave %q", equals)
	}
}

func TestHasOption(t *testing.T) {
	if !HasOption([]string{"prog", "--cache-dir", "x"}, "--cache-dir") {
		t.Fatal("a plain option must be found")
	}
	if !HasOption([]string{"prog", "--cache-dir=x"}, "--cache-dir") {
		t.Fatal("an = form must be found")
	}
	if HasOption([]string{"prog"}, "--cache-dir") {
		t.Fatal("a missing option must not be found")
	}
}

func TestFormatCommand(t *testing.T) {
	got := FormatCommand("prog", []string{"--model", "my model.gguf"})
	if !strings.Contains(got, `"my model.gguf"`) {
		t.Fatalf("formatted %q", got)
	}
}

func TestResolverFindsInAppDir(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "crispasr")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "crispasr"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(sub, name)
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(dir, nil)
	got, err := r.Find(ASR)
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Fatalf("found %q, want %q", got, path)
	}
	if !r.Available(ASR) {
		t.Fatal("ASR must be available")
	}
}

func TestResolverPrefersConfiguredPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom-ffmpeg")
	if err := os.WriteFile(path, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	r := NewResolver(dir, map[Kind]string{FFmpeg: path})
	got, err := r.Find(FFmpeg)
	if err != nil {
		t.Fatal(err)
	}
	if got != path {
		t.Fatalf("found %q, want %q", got, path)
	}
}

func TestResolverReportsMissingConfiguredPath(t *testing.T) {
	r := NewResolver(t.TempDir(), map[Kind]string{FFmpeg: filepath.Join(t.TempDir(), "nope")})
	if _, err := r.Find(FFmpeg); err == nil {
		t.Fatal("a configured path that does not exist must be reported")
	}
}

func TestResolverFindsOnPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the test binary's folder is not on PATH here")
	}
	r := NewResolver(t.TempDir(), nil)
	if _, err := r.Find(Kind("go")); err != nil {
		t.Skipf("go is not on PATH: %v", err)
	}
}

func TestExecRunnerStreamsLines(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell used here is not on Windows")
	}
	var lines []string
	err := ExecRunner{}.Run(context.Background(), "sh", []string{"-c", "echo one; echo two"}, "", func(line string) {
		lines = append(lines, line)
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 || lines[0] != "one" || lines[1] != "two" {
		t.Fatalf("lines %q", lines)
	}
}

func TestExecRunnerReportsFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell used here is not on Windows")
	}
	err := ExecRunner{}.Run(context.Background(), "sh", []string{"-c", "exit 3"}, "", nil)
	if err == nil {
		t.Fatal("a failing program must be reported")
	}
}

func TestExecRunnerStopsOnCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the shell used here is not on Windows")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := (ExecRunner{}).Run(ctx, "sh", []string{"-c", "sleep 5"}, "", nil); err == nil {
		t.Fatal("a cancelled run must be reported")
	}
}

func TestExecRunnerNeedsAProgram(t *testing.T) {
	if err := (ExecRunner{}).Run(context.Background(), "", nil, "", nil); err == nil {
		t.Fatal("an empty program name must be reported")
	}
}
