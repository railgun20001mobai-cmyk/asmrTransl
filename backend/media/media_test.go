package media

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// recordingRunner remembers the command it was asked to run.
type recordingRunner struct {
	name string
	args []string
}

func (r *recordingRunner) Run(ctx context.Context, name string, args []string, dir string, onLine func(string)) error {
	r.name = name
	r.args = args
	return nil
}

func argValue(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func TestParseTimecode(t *testing.T) {
	d, err := ParseTimecode("00:01:02.500")
	if err != nil {
		t.Fatal(err)
	}
	if d != time.Minute+2*time.Second+500*time.Millisecond {
		t.Fatalf("parsed %v", d)
	}
	if _, err := ParseTimecode("01:02"); err == nil {
		t.Fatal("a short time must be refused")
	}
	if _, err := ParseTimecode(""); err == nil {
		t.Fatal("an empty time must be refused")
	}
	if d, err := ParseTimecode("12.5"); err != nil || d != 12500*time.Millisecond {
		t.Fatalf("plain seconds gave %v, %v", d, err)
	}
}

func TestClipChecksTheRange(t *testing.T) {
	r := &recordingRunner{}
	if err := Clip(context.Background(), r, "ffmpeg", "in.mp4", "00:00:10.000", "00:00:05.000", "out.mp4", nil); err == nil {
		t.Fatal("an end before the start must be refused")
	}
	if err := Clip(context.Background(), r, "ffmpeg", "in.mp4", "bad", "00:00:05.000", "out.mp4", nil); err == nil {
		t.Fatal("a broken start must be refused")
	}
}

func TestClipBuildsTheCommand(t *testing.T) {
	r := &recordingRunner{}
	out := filepath.Join(t.TempDir(), "clip.mp4")
	if err := Clip(context.Background(), r, "ffmpeg", "in.mp4", "00:00:01.000", "00:00:02.000", out, nil); err != nil {
		t.Fatal(err)
	}
	if r.name != "ffmpeg" {
		t.Fatalf("ran %q", r.name)
	}
	if argValue(r.args, "-ss") != "00:00:01.000" || argValue(r.args, "-to") != "00:00:02.000" {
		t.Fatalf("args %q", r.args)
	}
	if r.args[len(r.args)-1] != out {
		t.Fatalf("output %q", r.args[len(r.args)-1])
	}
}

func TestOutputPaths(t *testing.T) {
	if got := ClipOutputPath(filepath.Join("dir", "a.mp4")); got != filepath.Join("dir", "a_clip.mp4") {
		t.Fatalf("clip output %q", got)
	}
	if got := SynthOutputPath(filepath.Join("dir", "a.mp4")); got != filepath.Join("dir", "a.mp4_synth.mp4") {
		t.Fatalf("synth output %q", got)
	}
	if got := AudioSynthOutputPath(filepath.Join("dir", "a.wav")); got != filepath.Join("dir", "a.wav_synth.mp4") {
		t.Fatalf("audio output %q", got)
	}
}

func TestSubtitleFilterEscapesThePath(t *testing.T) {
	got := SubtitleFilter(`C:\videos\a.srt`, "")
	if !strings.Contains(got, `C\:/videos/a.srt`) {
		t.Fatalf("filter %q", got)
	}
}

func TestSubtitleFilterWithFontName(t *testing.T) {
	got := SubtitleFilter("a.srt", "Noto Sans CJK")
	if !strings.Contains(got, "force_style='FontName=Noto Sans CJK'") {
		t.Fatalf("filter %q", got)
	}
}

func TestSubtitleFilterWithFontFile(t *testing.T) {
	dir := t.TempDir()
	font := filepath.Join(dir, "my font.ttf")
	if err := os.WriteFile(font, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := SubtitleFilter("a.srt", font)
	if !strings.Contains(got, "fontsdir=") || !strings.Contains(got, "my font.ttf") {
		t.Fatalf("filter %q", got)
	}
}

func TestSynthCommands(t *testing.T) {
	r := &recordingRunner{}
	if err := SynthHard(context.Background(), r, "ffmpeg", "v.mp4", "s.srt", "", "out.mp4", nil); err != nil {
		t.Fatal(err)
	}
	if argValue(r.args, "-vf") == "" || argValue(r.args, "-vcodec") != "libx264" {
		t.Fatalf("hard args %q", r.args)
	}
	if err := SynthSoft(context.Background(), r, "ffmpeg", "v.mp4", "s.srt", "out.mp4", nil); err != nil {
		t.Fatal(err)
	}
	if argValue(r.args, "-c:s") != "mov_text" {
		t.Fatalf("soft args %q", r.args)
	}
	if err := AudioImage(context.Background(), r, "ffmpeg", "a.wav", "p.png", "out.mp4", nil); err != nil {
		t.Fatal(err)
	}
	if argValue(r.args, "-loop") != "1" || argValue(r.args, "-shortest") == "" && !contains(r.args, "-shortest") {
		t.Fatalf("audio args %q", r.args)
	}
}

func contains(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}

func TestExtractAudioBuildsTheCommand(t *testing.T) {
	r := &recordingRunner{}
	wav := filepath.Join(t.TempDir(), "sub", "a.wav")
	if err := ExtractAudio(context.Background(), r, "ffmpeg", "in.mp4", wav, nil); err != nil {
		t.Fatal(err)
	}
	if argValue(r.args, "-ar") != "16000" || argValue(r.args, "-ac") != "1" {
		t.Fatalf("args %q", r.args)
	}
	if _, err := os.Stat(filepath.Dir(wav)); err != nil {
		t.Fatalf("the output folder must exist: %v", err)
	}
}

func TestBuildSeparateCommand(t *testing.T) {
	command, err := BuildSeparateCommand(SeparateOptions{
		Executable: "separate",
		Model:      filepath.Join("separate", "m.onnx"),
		Template:   "$separate_executable -m $model_file $input_file",
		Input:      "a.wav",
	})
	if err != nil {
		t.Fatal(err)
	}
	if command[0] != "separate" {
		t.Fatalf("executable %q", command[0])
	}
	joined := strings.Join(command, " ")
	if strings.Contains(joined, "$") || !strings.Contains(joined, "m.onnx") || !strings.Contains(joined, "a.wav") {
		t.Fatalf("command %q", joined)
	}
}

func TestBuildSeparateCommandNeedsParts(t *testing.T) {
	if _, err := BuildSeparateCommand(SeparateOptions{Model: "m", Template: "t", Input: "i"}); err == nil {
		t.Fatal("a missing program must be reported")
	}
	if _, err := BuildSeparateCommand(SeparateOptions{Executable: "e", Template: "t", Input: "i"}); err == nil {
		t.Fatal("a missing model must be reported")
	}
	if _, err := BuildSeparateCommand(SeparateOptions{Executable: "e", Model: "m", Input: "i"}); err == nil {
		t.Fatal("an empty template must be reported")
	}
}

func TestKindHelpers(t *testing.T) {
	if !IsAudio("a.WAV") || IsAudio("a.mp4") {
		t.Fatal("audio detection is wrong")
	}
	if !IsVideo("a.MKV") || IsVideo("a.mp3") {
		t.Fatal("video detection is wrong")
	}
	if !IsImage("a.JPG") || IsImage("a.mp4") {
		t.Fatal("image detection is wrong")
	}
	if !IsSubtitle("a.SRT") || !IsSubtitle("a.txt") || IsSubtitle("a.mp4") {
		t.Fatal("subtitle detection is wrong")
	}
}
