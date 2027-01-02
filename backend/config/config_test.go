package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	cfg.Normalize()
	if cfg.ProcessMode != "both" || cfg.OutputContent != "bilingual" || cfg.SubtitleFormat != "srt" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.ASRArgs == "" || cfg.LlamaArgs == "" {
		t.Fatal("default command templates are empty")
	}
}

func TestNormalizeClampsAndFills(t *testing.T) {
	cfg := Config{Concurrency: 99, BatchSize: 0, Temperature: 7, ProcessMode: "nope", OutputContent: "nope", SubtitleFormat: "nope", Theme: "nope", LogFilter: "nope"}
	cfg.Normalize()
	if cfg.Concurrency != 8 {
		t.Errorf("concurrency %d, want 8", cfg.Concurrency)
	}
	if cfg.BatchSize != Default().BatchSize {
		t.Errorf("batch size %d, want %d", cfg.BatchSize, Default().BatchSize)
	}
	if cfg.Temperature != 2 {
		t.Errorf("temperature %v, want 2", cfg.Temperature)
	}
	if cfg.ProcessMode != "both" || cfg.OutputContent != "bilingual" || cfg.SubtitleFormat != "srt" {
		t.Errorf("choices were not reset: %+v", cfg)
	}
	if cfg.Theme != "system" || cfg.LogFilter != "ALL" {
		t.Errorf("theme or filter was not reset: %+v", cfg)
	}
	if cfg.ASRArgs != DefaultASRArgs || cfg.LlamaArgs != DefaultLlamaArgs {
		t.Error("empty templates were not filled")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	cfg, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Version != Default().Version {
		t.Fatalf("a missing file must load the defaults, got %+v", cfg)
	}
	cfg.OutputDir = filepath.Join(dir, "out")
	cfg.Concurrency = 3
	cfg.Tools.FFmpeg = "C:/ffmpeg.exe"
	if err := store.Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.OutputDir != cfg.OutputDir || got.Concurrency != 3 || got.Tools.FFmpeg != "C:/ffmpeg.exe" {
		t.Fatalf("loaded %+v, want %+v", got, cfg)
	}
}

func TestStoreReportsBrokenFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(dir).Load(); err == nil {
		t.Fatal("a broken config file must be reported")
	}
}

func TestModeHelpers(t *testing.T) {
	cfg := Default()
	cfg.ProcessMode = "transcribe"
	if !cfg.NeedsTranscription() || cfg.NeedsTranslation() {
		t.Error("transcribe mode must transcribe only")
	}
	cfg.ProcessMode = "translate"
	if cfg.NeedsTranscription() || !cfg.NeedsTranslation() {
		t.Error("translate mode must translate only")
	}
}

func TestLegacySmallSentenceLengthIsReset(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"asrSentenceLength": 3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := NewStore(dir).Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ASRSentenceLength != 0 {
		t.Fatalf("legacy length 3 must load as 0, got %d", cfg.ASRSentenceLength)
	}
	if !cfg.DiscardOriginalSubtitle {
		t.Fatal("discardOriginalSubtitle must default to true for old files")
	}
	cfg.ASRSentenceLength = 20
	cfg.DiscardOriginalSubtitle = false
	cfg.NameByTargetLang = true
	if err := NewStore(dir).Save(cfg); err != nil {
		t.Fatal(err)
	}
	got, err := NewStore(dir).Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.ASRSentenceLength != 20 || got.DiscardOriginalSubtitle || !got.NameByTargetLang {
		t.Fatalf("round trip lost values: %+v", got)
	}
}
