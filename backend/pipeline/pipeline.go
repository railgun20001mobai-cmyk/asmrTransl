// Package pipeline runs one input through the app's stages: download,
// audio extraction, vocal separation, transcription, translation and the
// subtitle files that come out.
package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/asr"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/logging"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/media"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/translate"
)

// Stage names one step of a run.
type Stage string

// The stages a run goes through.
const (
	StagePrepare    Stage = "prepare"
	StageDownload   Stage = "download"
	StageExtract    Stage = "extract"
	StageSeparate   Stage = "separate"
	StageTranscribe Stage = "transcribe"
	StageTranslate  Stage = "translate"
	StageWrite      Stage = "write"
)

// Label names a stage for the user.
func (s Stage) Label() string {
	switch s {
	case StagePrepare:
		return "准备"
	case StageDownload:
		return "下载"
	case StageExtract:
		return "提取音频"
	case StageSeparate:
		return "人声分离"
	case StageTranscribe:
		return "听写"
	case StageTranslate:
		return "翻译"
	case StageWrite:
		return "写出字幕"
	default:
		return string(s)
	}
}

// Request is everything a run needs.
type Request struct {
	Config   config.Config
	Dict     dict.Set
	Input    string
	OutputDir string
	// WorkDir holds the files a run makes and removes again.
	WorkDir  string
	Resolver *tools.Resolver
	Runner   tools.Runner
	Log      func(level logging.Level, format string, args ...any)
	Progress func(stage Stage, fraction float64, message string)
}

// Result is what a run produced.
type Result struct {
	// Outputs are the subtitle files written.
	Outputs []string
	// Cues are the cues of the run, translated when it translated.
	Cues []subtitle.Cue
	// Source is the file the run worked on, after a download.
	Source string
}

func (r Request) log(level logging.Level, format string, args ...any) {
	if r.Log != nil {
		r.Log(level, format, args...)
	}
}

func (r Request) progress(stage Stage, fraction float64, message string) {
	if r.Progress != nil {
		r.Progress(stage, fraction, message)
	}
}

// IsRemote reports whether an input is a link or a Bilibili video id.
func IsRemote(input string) bool {
	s := strings.TrimSpace(input)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return true
	}
	return strings.HasPrefix(s, "BV") && len(s) >= 10 && !strings.ContainsAny(s, `\/`)
}

// downloadURL turns a remote input into a URL a downloader takes.
func downloadURL(input string) string {
	s := strings.TrimSpace(input)
	if strings.HasPrefix(s, "BV") && !strings.Contains(s, "/") {
		return "https://www.bilibili.com/video/" + s
	}
	return s
}

func download(ctx context.Context, req Request, input string) (string, error) {
	ytdlp, err := req.Resolver.Find(tools.YTDLP)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return "", fmt.Errorf("pipeline: 创建输出目录失败：%w", err)
	}
	template := filepath.Join(req.OutputDir, "%(title)s.%(ext)s")
	args := []string{"--no-playlist", "--print", "after_move:filepath", "-o", template}
	if p := strings.TrimSpace(req.Config.Proxy); p != "" {
		args = append(args, "--proxy", p)
	}
	args = append(args, downloadURL(input))
	var found string
	err = req.Runner.Run(ctx, ytdlp, args, "", func(line string) {
		req.log(logging.LevelDebug, "yt-dlp: %s", line)
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "[") {
			if _, statErr := os.Stat(strings.TrimSpace(line)); statErr == nil {
				found = strings.TrimSpace(line)
			}
		}
	})
	if err != nil {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("pipeline: 下载完成但没有找到文件")
	}
	return found, nil
}

// transcribe turns an audio or video file into cues.
func transcribe(ctx context.Context, req Request, source string) ([]subtitle.Cue, error) {
	cfg := req.Config
	wav := filepath.Join(req.WorkDir, "audio.16k.wav")
	req.progress(StageExtract, 0.1, "提取音频")
	ffmpeg, err := req.Resolver.Find(tools.FFmpeg)
	if err != nil {
		return nil, err
	}
	if err := media.ExtractAudio(ctx, req.Runner, ffmpeg, source, wav, func(line string) {
		req.log(logging.LevelDebug, "ffmpeg: %s", line)
	}); err != nil {
		return nil, err
	}

	if cfg.SeparateInPipeline && cfg.SeparateModel != "" {
		req.progress(StageSeparate, 0.2, "人声分离")
		executable, ferr := req.Resolver.Find(tools.Separate)
		if ferr != nil {
			return nil, ferr
		}
		model := cfg.SeparateModel
		if !filepath.IsAbs(model) {
			model = filepath.Join(req.Resolver.Dir(tools.Separate), model)
		}
		if err := media.Separate(ctx, req.Runner, media.SeparateOptions{
			Executable: executable,
			Model:      model,
			Template:   cfg.SeparateArgs,
			Input:      wav,
			Dir:        req.Resolver.AppDir(),
		}, func(line string) {
			req.log(logging.LevelDebug, "separate: %s", line)
		}); err != nil {
			return nil, err
		}
	}

	req.progress(StageTranscribe, 0.3, "听写")
	if cfg.ASRMode == "online" {
		return asr.RunOnline(ctx, asr.OnlineOptions{
			BaseURL:  cfg.APIBaseURL,
			APIKey:   cfg.APIKey,
			Model:    cfg.ASRONlineModel,
			Language: cfg.ASRLanguage,
			Proxy:    cfg.Proxy,
			File:     wav,
		}, func(line string) {
			req.log(logging.LevelInfo, "%s", line)
		})
	}

	executable, err := req.Resolver.Find(tools.ASR)
	if err != nil {
		return nil, err
	}
	model, err := resolveModel(req, tools.ASR, cfg.ASRModel)
	if err != nil {
		return nil, err
	}
	aligner, err := resolveModel(req, tools.ASR, cfg.ASRAligner)
	if err != nil {
		return nil, err
	}
	return asr.RunLocal(ctx, req.Runner, asr.LocalOptions{
		Executable: executable,
		Input:      wav,
		OutputSRT:  filepath.Join(req.WorkDir, "transcript.srt"),
		Model:      model,
		Aligner:    aligner,
		Backend:    cfg.ASRBackend,
		Language:   cfg.ASRLanguage,
		MaxChars:   cfg.ASRSentenceLength,
		Template:   cfg.ASRArgs,
		CacheDir:   filepath.Join(req.Resolver.Dir(tools.ASR), "cache"),
		Dir:        req.Resolver.AppDir(),
	}, func(line string) {
		req.log(logging.LevelDebug, "crispasr: %s", line)
	})
}

func resolveModel(req Request, kind tools.Kind, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", fmt.Errorf("pipeline: 未选择%s模型", kind.Label())
	}
	if filepath.IsAbs(name) {
		return name, nil
	}
	return filepath.Join(req.Resolver.Dir(kind), name), nil
}

// translateCues translates cues with the online API or a local model
// server, and stops the server afterwards.
func translateCues(ctx context.Context, req Request, cues []subtitle.Cue) error {
	cfg := req.Config
	options := translate.Options{
		SourceLanguage: cfg.ASRLanguage,
		TargetLanguage: cfg.TargetLanguage,
		BatchSize:      cfg.BatchSize,
		Temperature:    cfg.Temperature,
		Concurrency:    cfg.Concurrency,
		Dict:           req.Dict,
	}
	if cfg.TranslatorMode == "local" {
		executable, err := req.Resolver.Find(tools.Llama)
		if err != nil {
			return err
		}
		model, err := resolveModel(req, tools.Llama, cfg.LocalModel)
		if err != nil {
			return err
		}
		server, err := translate.StartServer(ctx, translate.ServerOptions{
			Executable: executable,
			ModelPath:  model,
			Template:   cfg.LlamaArgs,
			GPULayers:  cfg.GPULayers,
			Dir:        req.Resolver.AppDir(),
			Log: func(line string) {
				req.log(logging.LevelDebug, "llama-server: %s", line)
			},
		})
		if err != nil {
			return err
		}
		defer server.Stop()
		req.progress(StageTranslate, 0.6, "等待本地模型启动")
		if err := server.WaitReady(ctx, 3*time.Minute); err != nil {
			return err
		}
		client := translate.NewClient(server.BaseURL(), "", "local", "")
		client.Thinking = cfg.Thinking
		return translate.TranslateCues(ctx, client, cues, options, func(done, total int) {
			req.progress(StageTranslate, 0.6+0.35*float64(done)/float64(total), fmt.Sprintf("翻译 %d/%d", done, total))
		})
	}
	client := translate.NewClient(cfg.APIBaseURL, cfg.APIKey, cfg.APIModel, cfg.Proxy)
	client.Thinking = cfg.Thinking
	return translate.TranslateCues(ctx, client, cues, options, func(done, total int) {
		req.progress(StageTranslate, 0.6+0.35*float64(done)/float64(total), fmt.Sprintf("翻译 %d/%d", done, total))
	})
}

// OutputPaths returns the files a run writes for a base name, in the
// order they are written: the plain file first, then the translation,
// then the combined one.
func OutputPaths(dir, base, format string, content subtitle.Content) []string {
	switch content {
	case subtitle.ContentTranslated:
		if format == "lrc" {
			return []string{filepath.Join(dir, base+".lrc")}
		}
		return []string{filepath.Join(dir, base+".tg.srt")}
	case subtitle.ContentBilingual:
		if format == "lrc" {
			return []string{
				filepath.Join(dir, base+".orig.lrc"),
				filepath.Join(dir, base+".lrc"),
				filepath.Join(dir, base+".combine.lrc"),
			}
		}
		return []string{
			filepath.Join(dir, base+".srt"),
			filepath.Join(dir, base+".tg.srt"),
			filepath.Join(dir, base+".combine.srt"),
		}
	default:
		if format == "lrc" {
			return []string{filepath.Join(dir, base+".lrc")}
		}
		return []string{filepath.Join(dir, base+".srt")}
	}
}

// writeOutputs writes the subtitle files a run produces and returns them.
func writeOutputs(req Request, base string, cues []subtitle.Cue) ([]string, error) {
	cfg := req.Config
	content := subtitle.ParseContent(cfg.OutputContent)
	format := cfg.SubtitleFormat
	paths := OutputPaths(req.OutputDir, base, format, content)
	if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
		return nil, fmt.Errorf("pipeline: 创建输出目录失败：%w", err)
	}
	write := func(path string, c subtitle.Content) error {
		return subtitle.Save(path, format, cues, c)
	}
	switch content {
	case subtitle.ContentBilingual:
		for i, c := range []subtitle.Content{subtitle.ContentOriginal, subtitle.ContentTranslated, subtitle.ContentBilingual} {
			if err := write(paths[i], c); err != nil {
				return nil, err
			}
		}
	case subtitle.ContentTranslated:
		if err := write(paths[0], subtitle.ContentTranslated); err != nil {
			return nil, err
		}
	default:
		if err := write(paths[0], subtitle.ContentOriginal); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

// Run takes one input through the stages and returns what it wrote.
func Run(ctx context.Context, req Request) (*Result, error) {
	if strings.TrimSpace(req.Input) == "" {
		return nil, fmt.Errorf("pipeline: 没有输入")
	}
	if req.OutputDir == "" {
		return nil, fmt.Errorf("pipeline: 没有输出目录")
	}
	if err := os.MkdirAll(req.WorkDir, 0o755); err != nil {
		return nil, fmt.Errorf("pipeline: 创建缓存目录失败：%w", err)
	}
	req.progress(StagePrepare, 0.02, "准备")

	source := strings.TrimSpace(req.Input)
	if IsRemote(source) {
		req.progress(StageDownload, 0.05, "下载")
		req.log(logging.LevelInfo, "下载 %s", source)
		file, err := download(ctx, req, source)
		if err != nil {
			return nil, err
		}
		source = file
		req.log(logging.LevelInfo, "下载完成：%s", source)
	}
	if info, err := os.Stat(source); err != nil || info.IsDir() {
		return nil, fmt.Errorf("pipeline: 文件不存在：%s", source)
	}

	base := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	var cues []subtitle.Cue
	switch {
	case media.IsSubtitle(source):
		req.log(logging.LevelInfo, "读取字幕文件 %s", source)
		parsed, err := subtitle.ReadFile(source)
		if err != nil {
			return nil, err
		}
		cues = parsed
	case req.Config.NeedsTranscription():
		// A subtitle next to the media is reused, as the original does.
		existing := filepath.Join(filepath.Dir(source), base+".srt")
		if info, err := os.Stat(existing); err == nil && !info.IsDir() {
			req.log(logging.LevelInfo, "发现已有字幕，直接使用：%s", existing)
			parsed, perr := subtitle.ReadFile(existing)
			if perr != nil {
				return nil, perr
			}
			cues = parsed
			break
		}
		parsed, err := transcribe(ctx, req, source)
		if err != nil {
			return nil, err
		}
		cues = parsed
		req.log(logging.LevelInfo, "听写完成，共 %d 行", len(cues))
	default:
		return nil, fmt.Errorf("pipeline: 仅翻译模式需要字幕文件或可听写的媒体：%s", source)
	}

	if len(cues) == 0 {
		return nil, fmt.Errorf("pipeline: 没有可用的字幕内容")
	}

	if req.Config.NeedsTranslation() {
		req.progress(StageTranslate, 0.6, "翻译")
		if err := translateCues(ctx, req, cues); err != nil {
			return nil, err
		}
		req.log(logging.LevelInfo, "翻译完成")
	}

	req.progress(StageWrite, 0.97, "写出字幕")
	outputs, err := writeOutputs(req, base, cues)
	if err != nil {
		return nil, err
	}
	for _, p := range outputs {
		req.log(logging.LevelInfo, "已写出 %s", p)
	}

	if req.Config.CleanIntermediate {
		if err := os.RemoveAll(req.WorkDir); err != nil {
			req.log(logging.LevelWarn, "清理缓存失败：%v", err)
		}
	}
	req.progress(StageWrite, 1, "完成")
	return &Result{Outputs: outputs, Cues: cues, Source: source}, nil
}
