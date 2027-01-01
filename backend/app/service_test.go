package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// fakeDesktop records what the app asked of the system.
type fakeDesktop struct {
	opened  []string
	reveal  []string
	notes   []string
	files   []string
	dir     string
	failAll bool
}

func (d *fakeDesktop) OpenFiles(title string, filters []FileFilter, multiple bool) ([]string, error) {
	if d.failAll {
		return nil, os.ErrPermission
	}
	return d.files, nil
}

func (d *fakeDesktop) OpenDir(title string) (string, error) {
	if d.failAll {
		return "", os.ErrPermission
	}
	return d.dir, nil
}

func (d *fakeDesktop) Open(path string) error {
	d.opened = append(d.opened, path)
	return nil
}

func (d *fakeDesktop) Reveal(path string) error {
	d.reveal = append(d.reveal, path)
	return nil
}

func (d *fakeDesktop) Notify(title, body string) { d.notes = append(d.notes, title) }

func newService(t *testing.T) (*Service, *fakeDesktop, string) {
	t.Helper()
	dir := t.TempDir()
	desktop := &fakeDesktop{}
	svc, err := New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), desktop)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	// Point the model folders at empty ones under the test directory, so
	// the tests never read the models installed on the machine.
	cfg := svc.Config()
	cfg.ModelDirs = config.ModelDirs{
		FFmpeg:   filepath.Join(dir, "app", "ffmpeg"),
		ASR:      filepath.Join(dir, "app", "crispasr"),
		Llama:    filepath.Join(dir, "app", "llama"),
		Separate: filepath.Join(dir, "app", "separate"),
	}
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return svc, desktop, dir
}

func TestNewServiceStartsWithDefaults(t *testing.T) {
	svc, _, dir := newService(t)
	cfg := svc.Config()
	if cfg.ProcessMode != "both" {
		t.Fatalf("config %+v", cfg)
	}
	if svc.DataDir() != filepath.Join(dir, "data") {
		t.Fatalf("data dir %q", svc.DataDir())
	}
	if svc.OutputDir() != filepath.Join(dir, "output") {
		t.Fatalf("output dir %q", svc.OutputDir())
	}
}

func TestSaveConfigAppliesIt(t *testing.T) {
	svc, _, _ := newService(t)
	cfg := svc.Config()
	cfg.Concurrency = 4
	cfg.VerboseLog = true
	cfg.OutputDir = "C:/out"
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if svc.Queue().Concurrency() != 4 {
		t.Fatalf("queue concurrency %d", svc.Queue().Concurrency())
	}
	if !svc.Log().Verbose() {
		t.Fatal("verbose logging must follow the settings")
	}
	if svc.OutputDir() != "C:/out" {
		t.Fatalf("output dir %q", svc.OutputDir())
	}
}

func TestSaveDictAndReadItBack(t *testing.T) {
	svc, _, _ := newService(t)
	set := dict.Set{
		Glossary: []dict.Rule{{From: "a", To: "b"}},
		Prompt:   "口语化",
	}
	if err := svc.SaveDict(set); err != nil {
		t.Fatal(err)
	}
	got := svc.Dict()
	if len(got.Glossary) != 1 || got.Prompt != "口语化" {
		t.Fatalf("dict %+v", got)
	}
	if _, err := os.Stat(filepath.Join(svc.DictDir(), "glossary.txt")); err != nil {
		t.Fatalf("the dictionary file must exist: %v", err)
	}
}

func TestModelListsAreEmptyWithoutModels(t *testing.T) {
	svc, _, _ := newService(t)
	if len(svc.ASRModels()) != 0 || len(svc.ASRAligners()) != 0 {
		t.Fatal("an app folder without models must list none")
	}
	if len(svc.LlamaModels()) != 0 || len(svc.SeparateModels()) != 0 {
		t.Fatal("an app folder without models must list none")
	}
	if len(svc.ASRBackends()) == 0 {
		t.Fatal("the app must fall back to the backends it knows")
	}
}

func TestModelListsReadTheFolders(t *testing.T) {
	svc, _, dir := newService(t)
	crisp := filepath.Join(dir, "app", "crispasr")
	llama := filepath.Join(dir, "app", "llama")
	separate := filepath.Join(dir, "app", "separate")
	for _, d := range []string{crisp, llama, separate} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := map[string]string{
		filepath.Join(crisp, "qwen3.gguf"):         "x",
		filepath.Join(crisp, "qwen3-aligner.gguf"): "x",
		filepath.Join(crisp, "notes.txt"):          "x",
		filepath.Join(llama, "sakura.gguf"):         "x",
		filepath.Join(separate, "uvr.onnx"):         "x",
	}
	for path, body := range files {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := svc.ASRModels(); len(got) != 1 || got[0] != "qwen3.gguf" {
		t.Fatalf("speech models %v", got)
	}
	if got := svc.ASRAligners(); len(got) != 1 || got[0] != "qwen3-aligner.gguf" {
		t.Fatalf("aligners %v", got)
	}
	if got := svc.LlamaModels(); len(got) != 1 || got[0] != "sakura.gguf" {
		t.Fatalf("translation models %v", got)
	}
	if got := svc.SeparateModels(); len(got) != 1 || got[0] != "uvr.onnx" {
		t.Fatalf("separation models %v", got)
	}
}

func TestToolStatusesReportMissingPrograms(t *testing.T) {
	svc, _, _ := newService(t)
	statuses := svc.ToolStatuses()
	if len(statuses) != 6 {
		t.Fatalf("statuses %+v", statuses)
	}
	for _, s := range statuses {
		if s.Label == "" {
			t.Fatalf("status %+v has no label", s)
		}
		if !s.Available && s.Problem == "" {
			t.Fatalf("%s must say what is wrong", s.Label)
		}
		if s.Available && s.Path == "" {
			t.Fatalf("%s must give the path it found", s.Label)
		}
	}
}

func TestQueueRunsAnSRTInput(t *testing.T) {
	svc, _, dir := newService(t)
	input := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(input, []byte("1\n00:00:01,000 --> 00:00:02,000\nこんにちは\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := svc.Config()
	cfg.ProcessMode = "transcribe"
	cfg.OutputContent = "original"
	cfg.OutputDir = filepath.Join(dir, "out")
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	svc.Enqueue([]string{input, "   "})

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		tasks := svc.Queue().Tasks()
		if len(tasks) == 1 && tasks[0].State == task.Done {
			if len(tasks[0].Outputs) != 1 {
				t.Fatalf("outputs %v", tasks[0].Outputs)
			}
			if _, err := os.Stat(tasks[0].Outputs[0]); err != nil {
				t.Fatalf("the output file must exist: %v", err)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the task did not finish: %+v", svc.Queue().Tasks())
}

func TestToolJobsAreReported(t *testing.T) {
	svc, _, dir := newService(t)
	input := filepath.Join(dir, "a.wav")
	if err := os.WriteFile(input, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	var seen int
	off := svc.SubscribeTools(func([]ToolJob) { seen++ })
	defer off()

	if _, err := svc.StartTool(ToolClip, ToolRequest{Inputs: nil}); err == nil {
		t.Fatal("an empty request must be refused")
	}
	if _, err := svc.StartTool(ToolSynth, ToolRequest{Inputs: []string{input}}); err == nil {
		t.Fatal("a synthesis without subtitles must be refused")
	}
	if _, err := svc.StartTool(ToolAudio, ToolRequest{Inputs: []string{input}}); err == nil {
		t.Fatal("audio synthesis needs pictures too")
	}

	job, err := svc.StartTool(ToolClip, ToolRequest{
		Inputs: []string{input},
		Start:  "00:00:01.000",
		End:    "00:00:02.000",
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		for _, cur := range svc.ToolJobs() {
			if cur.ID == job.ID && cur.State == task.Failed {
				if !strings.Contains(cur.Error, "ffmpeg") {
					t.Fatalf("the failure must name ffmpeg, got %q", cur.Error)
				}
				if seen == 0 {
					t.Fatal("the subscriber must hear of the runs")
				}
				return
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("the tool run did not fail: %+v", svc.ToolJobs())
}

func TestToolValidation(t *testing.T) {
	if err := validateToolRequest(ToolClip, ToolRequest{Inputs: []string{"a.mp4"}}); err == nil {
		t.Fatal("a cut without times must be refused")
	}
	if err := validateToolRequest(ToolSynth, ToolRequest{Inputs: []string{"a.mp4"}, Subtitles: []string{"a.srt"}}); err != nil {
		t.Fatalf("a matched synthesis must pass: %v", err)
	}
	if err := validateToolRequest(ToolAudio, ToolRequest{Inputs: []string{"a.wav", "a.png"}}); err != nil {
		t.Fatalf("audio with a picture must pass: %v", err)
	}
}

func TestDesktopCalls(t *testing.T) {
	svc, desktop, dir := newService(t)
	desktop.files = []string{filepath.Join(dir, "a.mp4")}
	desktop.dir = dir

	files, err := svc.PickFiles("选择", nil, true)
	if err != nil || len(files) != 1 {
		t.Fatalf("files %v, %v", files, err)
	}
	if got, err := svc.PickDir("选择"); err != nil || got != dir {
		t.Fatalf("dir %q, %v", got, err)
	}
	if err := svc.OpenPath(dir); err != nil {
		t.Fatal(err)
	}
	if err := svc.RevealPath(dir); err != nil {
		t.Fatal(err)
	}
	svc.Notify("完成", "任务完成")
	if len(desktop.opened) != 1 || len(desktop.reveal) != 1 || len(desktop.notes) != 1 {
		t.Fatalf("desktop calls %+v", desktop)
	}
}

func TestTestTranslateNeedsASetting(t *testing.T) {
	svc, _, _ := newService(t)
	cfg := svc.Config()
	cfg.APIBaseURL = ""
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := svc.TestTranslate(ctx); err == nil {
		t.Fatal("a missing address must be reported")
	}
}

func TestCuesOfReadsASubtitle(t *testing.T) {
	svc, _, dir := newService(t)
	path := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(path, []byte("1\n00:00:01,000 --> 00:00:02,000\n你好\n\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cues, err := svc.CuesOf(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 1 || !strings.Contains(cues[0].Text, "你好") {
		t.Fatalf("cues %+v", cues)
	}
}

func TestServiceWithoutDesktop(t *testing.T) {
	dir := t.TempDir()
	svc, err := New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer svc.Close()
	if _, err := svc.PickFiles("x", nil, false); err == nil {
		t.Fatal("picking files without a desktop must be reported")
	}
	if err := svc.OpenPath("x"); err == nil {
		t.Fatal("opening without a desktop must be reported")
	}
	svc.Notify("x", "y")
}

func TestToolKindLabels(t *testing.T) {
	if ToolSeparate.Label() != "人声分离" || ToolSummarize.Label() != "字幕总结" {
		t.Fatal("tool labels are wrong")
	}
}

func TestResolverIsReachable(t *testing.T) {
	svc, _, _ := newService(t)
	if svc.Resolver() == nil {
		t.Fatal("the resolver must be there")
	}
	if _, err := svc.Resolver().Find(tools.FFmpeg); err == nil {
		t.Fatal("ffmpeg is not in an empty folder")
	}
}
