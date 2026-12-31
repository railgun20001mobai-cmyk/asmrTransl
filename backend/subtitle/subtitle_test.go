package subtitle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sample = `1
00:00:01,000 --> 00:00:02,500
こんにちは

2
00:00:03,000 --> 00:00:04,000
世界
`

func TestParseSRT(t *testing.T) {
	cues, err := ParseSRT(sample)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 {
		t.Fatalf("parsed %d cues, want 2", len(cues))
	}
	if cues[0].Start != time.Second || cues[0].End != 2500*time.Millisecond {
		t.Fatalf("first cue times %v %v", cues[0].Start, cues[0].End)
	}
	if cues[0].Text != "こんにちは" || cues[1].Index != 2 {
		t.Fatalf("cues %+v", cues)
	}
}

func TestParseSRTWithoutIndex(t *testing.T) {
	cues, err := ParseSRT("00:00:01,000 --> 00:00:02,000\n你好\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 1 || cues[0].Text != "你好" || cues[0].Index != 1 {
		t.Fatalf("cues %+v", cues)
	}
}

func TestParseSRTRejectsBadTime(t *testing.T) {
	if _, err := ParseSRT("1\nnot a time --> 00:00:02,000\ntext\n"); err == nil {
		t.Fatal("a broken timestamp must be reported")
	}
}

func TestWriteSRTRoundTrip(t *testing.T) {
	cues, err := ParseSRT(sample)
	if err != nil {
		t.Fatal(err)
	}
	cues[0].Translation = "你好"
	cues[1].Translation = "世界"

	original := WriteSRT(cues, ContentOriginal)
	if want := "1\n00:00:01,000 --> 00:00:02,500\nこんにちは\n\n"; original[:len(want)] != want {
		t.Fatalf("original output %q", original)
	}
	translated := WriteSRT(cues, ContentTranslated)
	if !strings.Contains(translated, "你好") || strings.Contains(translated, "こんにちは") {
		t.Fatalf("translated output %q", translated)
	}
	bilingual := WriteSRT(cues, ContentBilingual)
	if !strings.Contains(bilingual, "こんにちは\n你好") {
		t.Fatalf("bilingual output %q", bilingual)
	}

	again, err := ParseSRT(bilingual)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 2 || again[0].Text != "こんにちは\n你好" {
		t.Fatalf("round trip gave %+v", again)
	}
}

func TestWriteLRC(t *testing.T) {
	cues := []Cue{
		{Start: 90*time.Second + 500*time.Millisecond, Text: "原文", Translation: "译文"},
	}
	if got := WriteLRC(cues, ContentOriginal); got != "[01:30.500] 原文\n" {
		t.Fatalf("original LRC %q", got)
	}
	if got := WriteLRC(cues, ContentTranslated); got != "[01:30.500] 译文\n" {
		t.Fatalf("translated LRC %q", got)
	}
	want := "[01:30.500] 原文\n[01:30.500] 译文\n"
	if got := WriteLRC(cues, ContentBilingual); got != want {
		t.Fatalf("bilingual LRC %q, want %q", got, want)
	}
}

func TestParseVTT(t *testing.T) {
	cues, err := ParseVTT("WEBVTT\n\n00:00:01.000 --> 00:00:02.000\n你好\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 1 || cues[0].Text != "你好" {
		t.Fatalf("cues %+v", cues)
	}
}

func TestParseLRC(t *testing.T) {
	cues, err := ParseLRC("[00:01.000] 一\n[00:03.500] 二\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || cues[0].Start != time.Second || cues[0].End != 3500*time.Millisecond {
		t.Fatalf("cues %+v", cues)
	}
}

func TestReadFileKinds(t *testing.T) {
	dir := t.TempDir()
	srt := filepath.Join(dir, "a.srt")
	if err := os.WriteFile(srt, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	if cues, err := ReadFile(srt); err != nil || len(cues) != 2 {
		t.Fatalf("srt read gave %d cues, %v", len(cues), err)
	}
	txt := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(txt, []byte("一\n\n二\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cues, err := ReadFile(txt)
	if err != nil || len(cues) != 2 || cues[1].Text != "二" {
		t.Fatalf("text read gave %+v, %v", cues, err)
	}
}

func TestTimestamps(t *testing.T) {
	d, err := ParseSRTTimestamp("01:02:03,004")
	if err != nil {
		t.Fatal(err)
	}
	if d != time.Hour+2*time.Minute+3*time.Second+4*time.Millisecond {
		t.Fatalf("parsed %v", d)
	}
	if got := FormatSRTTimestamp(d); got != "01:02:03,004" {
		t.Fatalf("formatted %q", got)
	}
	if got := FormatLRCTimestamp(90*time.Second + 500*time.Millisecond); got != "01:30.500" {
		t.Fatalf("lrc formatted %q", got)
	}
	if _, err := ParseSRTTimestamp("nope"); err == nil {
		t.Fatal("a broken timestamp must be reported")
	}
}

func TestShiftAndRenumber(t *testing.T) {
	cues := []Cue{{Start: time.Second, End: 2 * time.Second, Text: "a"}}
	Shift(cues, time.Second)
	Renumber(cues)
	if cues[0].Start != 2*time.Second || cues[0].Index != 1 {
		t.Fatalf("cue %+v", cues[0])
	}
}

func TestParseContent(t *testing.T) {
	if ParseContent("translated") != ContentTranslated || ParseContent("bilingual") != ContentBilingual {
		t.Fatal("content names are not read")
	}
	if ParseContent("anything else") != ContentOriginal {
		t.Fatal("an unknown name must read as the original")
	}
}

func TestSaveWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.srt")
	cues := []Cue{{Start: time.Second, End: 2 * time.Second, Text: "你好"}}
	if err := Save(path, "srt", cues, ContentOriginal); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "你好") {
		t.Fatalf("file %q", data)
	}
}
