package pipeline

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/logging"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

const sampleSRT = `1
00:00:01,000 --> 00:00:02,000
こんにちは

2
00:00:03,000 --> 00:00:04,000
世界
`

func TestIsRemote(t *testing.T) {
	if !IsRemote("https://example.com/a") || !IsRemote("BV1xx411c7mD") {
		t.Fatal("links and BV ids must count as remote")
	}
	if IsRemote("C:/videos/a.mp4") || IsRemote("a.mp4") {
		t.Fatal("local paths must not count as remote")
	}
}

func TestDownloadURL(t *testing.T) {
	if got := downloadURL("BV1xx411c7mD"); got != "https://www.bilibili.com/video/BV1xx411c7mD" {
		t.Fatalf("url %q", got)
	}
	if got := downloadURL("https://example.com/a"); got != "https://example.com/a" {
		t.Fatalf("url %q", got)
	}
}

func TestOutputPaths(t *testing.T) {
	dir := filepath.Join("out")
	cases := []struct {
		format  string
		content subtitle.Content
		want    []string
	}{
		{"srt", subtitle.ContentOriginal, []string{filepath.Join(dir, "a.srt")}},
		{"srt", subtitle.ContentTranslated, []string{filepath.Join(dir, "a.tg.srt")}},
		{"srt", subtitle.ContentBilingual, []string{
			filepath.Join(dir, "a.srt"),
			filepath.Join(dir, "a.tg.srt"),
			filepath.Join(dir, "a.combine.srt"),
		}},
		{"lrc", subtitle.ContentOriginal, []string{filepath.Join(dir, "a.lrc")}},
		{"lrc", subtitle.ContentTranslated, []string{filepath.Join(dir, "a.lrc")}},
		{"lrc", subtitle.ContentBilingual, []string{
			filepath.Join(dir, "a.orig.lrc"),
			filepath.Join(dir, "a.lrc"),
			filepath.Join(dir, "a.combine.lrc"),
		}},
	}
	for _, c := range cases {
		got := OutputPaths(dir, "a", c.format, c.content)
		if len(got) != len(c.want) {
			t.Fatalf("%s/%v gave %v", c.format, c.content, got)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%s/%v gave %v, want %v", c.format, c.content, got, c.want)
			}
		}
	}
}

func TestRunTranslatesAnSRTInput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 你好\n2. 世界\n"}}},
		})
	}))
	defer server.Close()

	dir := t.TempDir()
	input := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(input, []byte(sampleSRT), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	cfg := config.Default()
	cfg.APIBaseURL = server.URL
	cfg.APIModel = "test"
	cfg.TranslatorMode = "online"
	cfg.OutputContent = "bilingual"
	cfg.SubtitleFormat = "srt"
	cfg.BatchSize = 2

	var stages []string
	result, err := Run(context.Background(), Request{
		Config:    cfg,
		Dict:      dict.Set{Post: []dict.Rule{{From: "你好", To: "您好"}}},
		Input:     input,
		OutputDir: out,
		WorkDir:   filepath.Join(dir, "cache"),
		Resolver:  tools.NewResolver(dir, nil),
		Runner:    tools.ExecRunner{},
		Log: func(level logging.Level, format string, args ...any) {
			t.Logf("%s %s", level, format)
		},
		Progress: func(stage Stage, fraction float64, message string) {
			stages = append(stages, string(stage))
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 3 {
		t.Fatalf("outputs %v", result.Outputs)
	}
	if result.Cues[0].Translation != "您好" {
		t.Fatalf("the correction rule must apply, got %q", result.Cues[0].Translation)
	}
	combined, err := os.ReadFile(filepath.Join(out, "a.combine.srt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(combined), "こんにちは\n您好") {
		t.Fatalf("combined file %q", combined)
	}
	if len(stages) == 0 || stages[len(stages)-1] != string(StageWrite) {
		t.Fatalf("stages %v", stages)
	}
}

func TestRunWithoutTranslationWritesTheOriginal(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(input, []byte(sampleSRT), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	cfg := config.Default()
	cfg.ProcessMode = "transcribe"
	cfg.OutputContent = "original"
	cfg.SubtitleFormat = "lrc"

	result, err := Run(context.Background(), Request{
		Config:    cfg,
		Input:     input,
		OutputDir: out,
		WorkDir:   filepath.Join(dir, "cache"),
		Resolver:  tools.NewResolver(dir, nil),
		Runner:    tools.ExecRunner{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Outputs) != 1 || filepath.Base(result.Outputs[0]) != "a.lrc" {
		t.Fatalf("outputs %v", result.Outputs)
	}
	data, err := os.ReadFile(result.Outputs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "[00:01.000] こんにちは") {
		t.Fatalf("lrc %q", data)
	}
}

func TestRunRefusesAMissingFile(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	_, err := Run(context.Background(), Request{
		Config:    cfg,
		Input:     filepath.Join(dir, "none.srt"),
		OutputDir: filepath.Join(dir, "out"),
		WorkDir:   filepath.Join(dir, "cache"),
		Resolver:  tools.NewResolver(dir, nil),
		Runner:    tools.ExecRunner{},
	})
	if err == nil {
		t.Fatal("a missing file must be reported")
	}
}

func TestRunNeedsInputAndOutput(t *testing.T) {
	if _, err := Run(context.Background(), Request{OutputDir: "out"}); err == nil {
		t.Fatal("a missing input must be reported")
	}
	if _, err := Run(context.Background(), Request{Input: "a.srt"}); err == nil {
		t.Fatal("a missing output folder must be reported")
	}
}

func TestRunRefusesTranslateOnlyWithoutSubtitles(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "a.mp4")
	if err := os.WriteFile(input, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.ProcessMode = "translate"
	_, err := Run(context.Background(), Request{
		Config:    cfg,
		Input:     input,
		OutputDir: filepath.Join(dir, "out"),
		WorkDir:   filepath.Join(dir, "cache"),
		Resolver:  tools.NewResolver(dir, nil),
		Runner:    tools.ExecRunner{},
	})
	if err == nil {
		t.Fatal("translate-only mode needs a subtitle or a transcribed file")
	}
}

func TestRunCleansTheCache(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(input, []byte(sampleSRT), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(dir, "cache")
	cfg := config.Default()
	cfg.ProcessMode = "transcribe"
	cfg.CleanIntermediate = true
	if _, err := Run(context.Background(), Request{
		Config:    cfg,
		Input:     input,
		OutputDir: filepath.Join(dir, "out"),
		WorkDir:   cache,
		Resolver:  tools.NewResolver(dir, nil),
		Runner:    tools.ExecRunner{},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cache); !os.IsNotExist(err) {
		t.Fatalf("the cache must be removed, stat gave %v", err)
	}
}

func TestStageLabels(t *testing.T) {
	if StageTranscribe.Label() != "听写" || StageWrite.Label() != "写出字幕" {
		t.Fatal("stage labels are wrong")
	}
}

func TestOutputPathsNamedByTargetLanguage(t *testing.T) {
	dir := "out"
	cases := []struct {
		format, lang string
		content      subtitle.Content
		want         []string
	}{
		{"srt", "zh-cn", subtitle.ContentTranslated, []string{filepath.Join(dir, "a.zh.srt")}},
		{"srt", "zh-tw", subtitle.ContentTranslated, []string{filepath.Join(dir, "a.zh-tw.srt")}},
		{"srt", "ja", subtitle.ContentBilingual, []string{
			filepath.Join(dir, "a.srt"), filepath.Join(dir, "a.ja.srt"), filepath.Join(dir, "a.combine.srt"),
		}},
		{"lrc", "en", subtitle.ContentTranslated, []string{filepath.Join(dir, "a.en.lrc")}},
		{"lrc", "zh-cn", subtitle.ContentBilingual, []string{
			filepath.Join(dir, "a.orig.lrc"), filepath.Join(dir, "a.zh.lrc"), filepath.Join(dir, "a.combine.lrc"),
		}},
	}
	for _, c := range cases {
		got := OutputPathsNamed(dir, "a", c.format, c.content, c.lang, true)
		if strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("%s/%s/%v = %v, want %v", c.format, c.lang, c.content, got, c.want)
		}
	}
	if got := OutputPathsNamed(dir, "a", "srt", subtitle.ContentTranslated, "zh-cn", false); got[0] != filepath.Join(dir, "a.tg.srt") {
		t.Fatalf("default naming changed: %v", got)
	}
}

func TestRunNamesTargetLanguageOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 你好\n2. 世界\n"}}},
		})
	}))
	defer server.Close()
	dir := t.TempDir()
	input := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(input, []byte(sampleSRT), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	cfg := config.Default()
	cfg.APIBaseURL = server.URL
	cfg.APIModel = "test"
	cfg.TranslatorMode = "online"
	cfg.OutputContent = "bilingual"
	cfg.NameByTargetLang = true
	cfg.TargetLanguage = "zh-cn"
	cfg.BatchSize = 2
	result, err := Run(context.Background(), Request{
		Config: cfg, Input: input, OutputDir: out, WorkDir: filepath.Join(dir, "cache"),
		Resolver: tools.NewResolver(dir, nil), Runner: tools.ExecRunner{},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.srt", "a.zh.srt", "a.combine.srt"}
	if len(result.Outputs) != len(want) {
		t.Fatalf("outputs %v", result.Outputs)
	}
	for i, name := range want {
		if filepath.Base(result.Outputs[i]) != name {
			t.Errorf("output %d = %s, want %s", i, result.Outputs[i], name)
		}
	}
}

func TestCleanupOutputsDiscardsTranscribedOriginal(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "a.srt")
	target := filepath.Join(dir, "a.tg.srt")
	combine := filepath.Join(dir, "a.combine.srt")
	for _, p := range []string{original, target, combine} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := config.Default()
	cfg.OutputContent = "bilingual"
	cfg.DiscardOriginalSubtitle = true
	got := cleanupOutputs(cfg, true, []string{original, target, combine}, nil)
	if len(got) != 2 || got[0] != target {
		t.Fatalf("got %v", got)
	}
	if _, err := os.Stat(original); !os.IsNotExist(err) {
		t.Fatal("the transcribed original should be removed")
	}
	// User-supplied input (fromASR false) is never removed.
	if err := os.WriteFile(original, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got = cleanupOutputs(cfg, false, []string{original, target, combine}, nil)
	if len(got) != 3 {
		t.Fatalf("user subtitle removed: %v", got)
	}
	// Original-only output keeps the file because it is the result.
	cfg.OutputContent = "original"
	got = cleanupOutputs(cfg, true, []string{original}, nil)
	if len(got) != 1 {
		t.Fatalf("transcription-only output removed: %v", got)
	}
}
