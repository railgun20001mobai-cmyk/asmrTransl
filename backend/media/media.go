// Package media runs the ffmpeg and separation commands the app needs:
// extracting audio, cutting video, burning or muxing subtitles, making a
// video out of audio and a picture, and splitting vocals.
package media

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// Runner runs an external program; tools.ExecRunner does it for real.
type Runner interface {
	Run(ctx context.Context, name string, args []string, dir string, onLine func(string)) error
}

// ExtractAudio writes a 16 kHz mono WAV of input to wav.
func ExtractAudio(ctx context.Context, r Runner, ffmpeg, input, wav string, onLine func(string)) error {
	if err := os.MkdirAll(filepath.Dir(wav), 0o755); err != nil {
		return fmt.Errorf("media: 创建目录失败：%w", err)
	}
	args := []string{"-y", "-i", input, "-acodec", "pcm_s16le", "-ac", "1", "-ar", "16000", wav}
	return r.Run(ctx, ffmpeg, args, "", onLine)
}

var timecode = regexp.MustCompile(`^(\d+):([0-5]?\d):([0-5]?\d)(?:[.,](\d{1,3}))?$`)

// ParseTimecode reads a time as 时:分:秒.毫秒, with the hours optional.
func ParseTimecode(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("media: 时间不能为空")
	}
	if m := timecode.FindStringSubmatch(s); m != nil {
		h, _ := strconv.Atoi(m[1])
		mi, _ := strconv.Atoi(m[2])
		se, _ := strconv.Atoi(m[3])
		ms := 0
		if m[4] != "" {
			frac := m[4]
			for len(frac) < 3 {
				frac += "0"
			}
			ms, _ = strconv.Atoi(frac)
		}
		return time.Duration(h)*time.Hour + time.Duration(mi)*time.Minute +
			time.Duration(se)*time.Second + time.Duration(ms)*time.Millisecond, nil
	}
	// Plain seconds, as "12.5".
	if secs, err := strconv.ParseFloat(s, 64); err == nil {
		return time.Duration(secs * float64(time.Second)), nil
	}
	return 0, fmt.Errorf("media: 时间格式应为 时:分:秒.毫秒，收到 %q", s)
}

// ClipOutputPath is where a cut of input is written.
func ClipOutputPath(input string) string {
	ext := filepath.Ext(input)
	return filepath.Join(filepath.Dir(input), strings.TrimSuffix(filepath.Base(input), ext)+"_clip"+ext)
}

// Clip cuts input from start to end.
func Clip(ctx context.Context, r Runner, ffmpeg, input, start, end, output string, onLine func(string)) error {
	from, err := ParseTimecode(start)
	if err != nil {
		return err
	}
	to, err := ParseTimecode(end)
	if err != nil {
		return err
	}
	if to <= from {
		return fmt.Errorf("media: 结束时间需要晚于开始时间")
	}
	args := []string{"-y", "-i", input, "-ss", formatTimecode(from), "-to", formatTimecode(to),
		"-vcodec", "libx264", "-acodec", "aac", output}
	return r.Run(ctx, ffmpeg, args, "", onLine)
}

func formatTimecode(d time.Duration) string {
	total := d.Milliseconds()
	ms := total % 1000
	total /= 1000
	s := total % 60
	total /= 60
	m := total % 60
	h := total / 60
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}

// EscapeSubtitlePath makes a path safe inside an ffmpeg filter.
func EscapeSubtitlePath(path string) string {
	p := strings.ReplaceAll(path, `\`, "/")
	p = strings.ReplaceAll(p, ":", `\:`)
	return strings.ReplaceAll(p, "'", `\'`)
}

// SubtitleFilter builds the ffmpeg filter that burns subtitles into the
// picture. An empty font leaves the player's default.
func SubtitleFilter(srt, font string) string {
	parts := []string{"subtitles='" + EscapeSubtitlePath(srt) + "'"}
	if font != "" {
		if info, err := os.Stat(font); err == nil && !info.IsDir() {
			parts = append(parts, "fontsdir='"+EscapeSubtitlePath(filepath.Dir(font))+"'")
			parts = append(parts, "force_style='FontName="+strings.ReplaceAll(filepath.Base(font), "'", `\'`)+"'")
		} else {
			parts = append(parts, "force_style='FontName="+strings.ReplaceAll(font, "'", `\'`)+"'")
		}
	}
	return strings.Join(parts, ":")
}

// SynthOutputPath is where the subtitled copy of video is written.
func SynthOutputPath(video string) string { return video + "_synth.mp4" }

// SynthHard burns subtitles into the picture.
func SynthHard(ctx context.Context, r Runner, ffmpeg, video, srt, font, output string, onLine func(string)) error {
	args := []string{"-y", "-i", video, "-vf", SubtitleFilter(srt, font), "-vcodec", "libx264", "-acodec", "aac", output}
	return r.Run(ctx, ffmpeg, args, "", onLine)
}

// SynthSoft adds subtitles as a stream the player can switch on and off.
func SynthSoft(ctx context.Context, r Runner, ffmpeg, video, srt, output string, onLine func(string)) error {
	args := []string{"-y", "-i", video, "-i", srt, "-c:v", "copy", "-c:a", "copy", "-c:s", "mov_text", output}
	return r.Run(ctx, ffmpeg, args, "", onLine)
}

// AudioSynthOutputPath is where the video made of audio and a picture is
// written.
func AudioSynthOutputPath(audio string) string { return audio + "_synth.mp4" }

// AudioImage makes a video of a still picture and an audio file.
func AudioImage(ctx context.Context, r Runner, ffmpeg, audio, image, output string, onLine func(string)) error {
	args := []string{"-y", "-loop", "1", "-r", "1", "-f", "image2", "-i", image, "-i", audio,
		"-shortest", "-vcodec", "libx264", "-acodec", "aac", output}
	return r.Run(ctx, ffmpeg, args, "", onLine)
}

// SeparateOptions describes a vocal separation run.
type SeparateOptions struct {
	// Executable is the separation program.
	Executable string
	// Model is the model file.
	Model string
	// Template is the command template.
	Template string
	// Input is the audio or video file.
	Input string
	// Dir is the working directory of the program.
	Dir string
}

// BuildSeparateCommand turns the template into the separation command.
func BuildSeparateCommand(o SeparateOptions) ([]string, error) {
	if o.Executable == "" {
		return nil, fmt.Errorf("media: 未找到人声分离程序")
	}
	if o.Model == "" {
		return nil, fmt.Errorf("media: 未选择分离模型")
	}
	command := tools.SplitTemplate(o.Template)
	if len(command) == 0 {
		return nil, fmt.Errorf("media: 分离参数模板为空")
	}
	replacements := map[string]string{
		"$separate_executable": o.Executable,
		"$model_file":          o.Model,
		"$input_file":          o.Input,
	}
	for i, token := range command {
		for placeholder, value := range replacements {
			token = strings.ReplaceAll(token, placeholder, value)
		}
		command[i] = token
	}
	command[0] = o.Executable
	return command, nil
}

// Separate splits vocals from accompaniment.
func Separate(ctx context.Context, r Runner, o SeparateOptions, onLine func(string)) error {
	command, err := BuildSeparateCommand(o)
	if err != nil {
		return err
	}
	return r.Run(ctx, command[0], command[1:], o.Dir, onLine)
}

// IsAudio reports whether a file is audio by its extension.
func IsAudio(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav", ".mp3", ".flac", ".m4a", ".aac", ".ogg", ".opus":
		return true
	default:
		return false
	}
}

// IsVideo reports whether a file is video by its extension.
func IsVideo(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp4", ".mkv", ".mov", ".avi", ".flv", ".webm", ".ts", ".m4v":
		return true
	default:
		return false
	}
}

// IsImage reports whether a file is a picture by its extension.
func IsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".bmp", ".webp":
		return true
	default:
		return false
	}
}

// IsSubtitle reports whether a file is a subtitle or text file.
func IsSubtitle(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".srt", ".vtt", ".lrc", ".ass", ".txt":
		return true
	default:
		return false
	}
}
