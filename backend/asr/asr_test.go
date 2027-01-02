package asr

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// fakeRunner writes the SRT a real program would write and records the
// command it was asked to run.
type fakeRunner struct {
	name string
	args []string
	srt  string
}

func (f *fakeRunner) Run(ctx context.Context, name string, args []string, dir string, onLine func(string)) error {
	f.name = name
	f.args = args
	out := argValue(args, "--output-file")
	if out == "" {
		out = argValue(args, "-of")
	}
	if out != "" && f.srt != "" {
		// CrispASR adds .srt to the extension-less --output-file path.
		if filepath.Ext(out) == "" {
			out += ".srt"
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(out, []byte(f.srt), 0o644); err != nil {
			return err
		}
	}
	if onLine != nil {
		onLine("working")
	}
	return nil
}

func argValue(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, name+"=") {
			return strings.TrimPrefix(a, name+"=")
		}
	}
	return ""
}

func baseOptions(t *testing.T) LocalOptions {
	t.Helper()
	dir := t.TempDir()
	return LocalOptions{
		Executable: "crispasr",
		Input:      filepath.Join(dir, "audio.wav"),
		OutputSRT:  filepath.Join(dir, "out", "transcript.srt"),
		Model:      filepath.Join(dir, "model.gguf"),
		Aligner:    filepath.Join(dir, "aligner.gguf"),
		Backend:    "qwen3-1.7b",
		Language:   "ja",
		Template:   "$crispasr_executable --model $model_file --aligner-model $aligner_file --language $language --output-srt --output-file $output_file --file $input_file",
	}
}

func TestBuildLocalCommandFillsPlaceholders(t *testing.T) {
	o := baseOptions(t)
	command, err := BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(command, " ")
	if strings.Contains(joined, "$") {
		t.Fatalf("placeholders left in %q", joined)
	}
	if command[0] != o.Executable {
		t.Fatalf("executable %q", command[0])
	}
	if argValue(command, "--backend") != "qwen3-1.7b" {
		t.Fatalf("backend missing in %q", joined)
	}
	if argValue(command, "--aligner-model") != o.Aligner {
		t.Fatalf("aligner missing in %q", joined)
	}
	if argValue(command, "--file") != o.Input {
		t.Fatalf("input missing in %q", joined)
	}
	if out := argValue(command, "--output-file"); out != strings.TrimSuffix(o.OutputSRT, filepath.Ext(o.OutputSRT)) {
		t.Fatalf("--output-file must be the extension-less base path, got %q", out)
	}
}

func TestBuildLocalCommandAddsMaxLenInBytes(t *testing.T) {
	o := baseOptions(t)
	o.MaxChars = 10
	o.Language = "ja"
	command, err := BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := argValue(command, "--max-len"); got != "30" {
		t.Fatalf("max-len %q, want 30 bytes for Japanese", got)
	}

	o.Language = "en"
	command, err = BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := argValue(command, "--max-len"); got != "10" {
		t.Fatalf("max-len %q, want 10 for English", got)
	}
}

func TestBuildLocalCommandDropsTemplateMaxLen(t *testing.T) {
	o := baseOptions(t)
	o.Template += " --max-len 999"
	o.MaxChars = 5
	o.Language = "en"
	command, err := BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if got := argValue(command, "--max-len"); got != "5" {
		t.Fatalf("max-len %q, want the slider's value", got)
	}
	if strings.Contains(strings.Join(command, " "), "999") {
		t.Fatalf("the template's own limit must be gone: %q", command)
	}
}

func TestBuildLocalCommandAddsCacheDir(t *testing.T) {
	o := baseOptions(t)
	o.CacheDir = filepath.Join(t.TempDir(), "cache")
	command, err := BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if argValue(command, "--cache-dir") != o.CacheDir {
		t.Fatalf("cache dir missing in %q", command)
	}
}

func TestBuildLocalCommandNeedsParts(t *testing.T) {
	o := baseOptions(t)
	o.Executable = ""
	if _, err := BuildLocalCommand(o); err == nil {
		t.Fatal("a missing program must be reported")
	}
	o = baseOptions(t)
	o.Model = ""
	if _, err := BuildLocalCommand(o); err == nil {
		t.Fatal("a missing model must be reported")
	}
	o = baseOptions(t)
	o.Aligner = ""
	if _, err := BuildLocalCommand(o); err == nil {
		t.Fatal("a missing aligner must be reported")
	}
	o = baseOptions(t)
	o.Template = "   "
	if _, err := BuildLocalCommand(o); err == nil {
		t.Fatal("an empty template must be reported")
	}
}

func TestRunLocalReadsTheSubtitles(t *testing.T) {
	o := baseOptions(t)
	runner := &fakeRunner{srt: "1\n00:00:01,000 --> 00:00:02,000\nこんにちは\n\n"}
	cues, err := RunLocal(context.Background(), runner, o, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 1 || cues[0].Text != "こんにちは" {
		t.Fatalf("cues %+v", cues)
	}
	if runner.name != o.Executable {
		t.Fatalf("ran %q", runner.name)
	}
}

func TestRunLocalReportsEmptyResult(t *testing.T) {
	o := baseOptions(t)
	runner := &fakeRunner{srt: ""}
	if _, err := RunLocal(context.Background(), runner, o, nil); err == nil {
		t.Fatal("a program that writes no subtitles must be reported")
	}
}

func TestRunOnlineNeedsSegments(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.wav")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := RunOnline(context.Background(), OnlineOptions{BaseURL: "", Model: "m", File: file}, nil); err == nil {
		t.Fatal("a missing address must be reported")
	}
	if _, err := RunOnline(context.Background(), OnlineOptions{BaseURL: "http://x", Model: "", File: file}, nil); err == nil {
		t.Fatal("a missing model must be reported")
	}
	if _, err := RunOnline(context.Background(), OnlineOptions{BaseURL: "http://x", Model: "m", File: filepath.Join(dir, "none.wav")}, nil); err == nil {
		t.Fatal("a missing file must be reported")
	}
}

func TestRunOnlineReadsSegments(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.wav")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := newTranscriptionServer(t, `{"segments":[{"start":1,"end":2,"text":"你好"}]}`)
	cues, err := RunOnline(context.Background(), OnlineOptions{BaseURL: server, APIKey: "k", Model: "m", Language: "ja", File: file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 1 || cues[0].Text != "你好" || cues[0].Index != 1 {
		t.Fatalf("cues %+v", cues)
	}
}

func TestRunOnlineRefusesPlainText(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.wav")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	server := newTranscriptionServer(t, `{"text":"你好"}`)
	if _, err := RunOnline(context.Background(), OnlineOptions{BaseURL: server, Model: "m", File: file}, nil); err == nil {
		t.Fatal("a reply without segments must be refused")
	}
}

func TestRunnerInterfaceIsSatisfied(t *testing.T) {
	var _ tools.Runner = &fakeRunner{}
}
