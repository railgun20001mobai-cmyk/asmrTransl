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
	Config    config.Config
	Dict      dict.Set
	Input     string
	OutputDir string
	// WorkDir holds the files a run makes and removes again.
	WorkDir  string
	Resolver *tools.Resolver
	Runner   tools.Runner
	// LocalPool, when set, shares one llama-server across the files of a
	// batch and releases it before transcription when VRAM is tight.
	LocalPool *translate.Pool
	Log       func(level logging.Level, format string, args ...any)
	Progress  func(stage Stage, fraction float64, message string)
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
	cacheDir := filepath.Join(req.Resolver.Dir(tools.ASR), "cache")
	// CrispASR exits with code 1 when the FireRed VAD weights are missing
	// and HuggingFace is unreachable. Make sure they are ready first, with
	// a domestic mirror and a clear error when every source fails.
	if tools.HasOption(tools.SplitTemplate(cfg.ASRArgs), "--vad") {
		req.progress(StageTranscribe, 0.32, "检查 VAD 权重")
		if _, verr := asr.EnsureVADModel(ctx, asr.VADOptions{
			CacheDir: cacheDir,
			Proxy:    cfg.Proxy,
			Status: func(msg string) {
				req.log(logging.LevelInfo, "%s", msg)
			},
		}); verr != nil {
			return nil, verr
		}
	}
	// A resident translation model can fill the GPU; let it give way to
	// ASR on cards that cannot hold both. It is reloaded on demand when
	// translation starts again.
	if req.LocalPool != nil {
		if released, reason := req.LocalPool.ReleaseForASR(model, aligner); released {
			req.log(logging.LevelInfo, "%s", reason)
		}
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
		CacheDir:   cacheDir,
		Dir:        req.Resolver.AppDir(),
	}, func(line string) {
		if pct, ok := asr.ParseProgress(line); ok {
			req.progress(StageTranscribe, 0.3+0.3*float64(pct)/100, fmt.Sprintf("听写进度 %d%%", pct))
			return
		}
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
		serverOpts := translate.ServerOptions{
			Executable: executable,
			ModelPath:  model,
			Template:   cfg.LlamaArgs,
			GPULayers:  cfg.GPULayers,
			Dir:        req.Resolver.AppDir(),
			Log: func(line string) {
				req.log(logging.LevelDebug, "llama-server: %s", line)
			},
		}
		var server *translate.Server
		if req.LocalPool != nil {
			server, err = req.LocalPool.Ensure(ctx)
		} else {
			server, err = translate.StartServer(ctx, serverOpts)
			if err == nil {
				defer server.Stop()
			}
		}
		if err != nil {
			return err
		}
		req.progress(StageTranslate, 0.6, "等待本地模型启动")
		if err := server.WaitReady(ctx, 3*time.Minute); err != nil {
			return err
		}
		client := translate.NewClient(server.BaseURL(), "", translate.ModelBaseName(model), "")
		client.Thinking = cfg.Thinking
		if strings.Contains(strings.ToLower(cfg.LocalTranslator), "plamo") || translate.IsPLaMoModel(model) {
			client.Backend = "plamo"
		}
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

// TranslatedSuffix is the suffix of translated subtitle files: .tg.srt by
// default, or .<target>.srt when naming by target language is enabled.
func TranslatedSuffix(targetLang, ext string, nameByTarget bool) string {
	if nameByTarget {
		return "." + targetLangFileCode(targetLang) + ext
	}
	return ".tg" + ext
}

// targetLangFileCode turns an app target language code into the short code
// used in file names: zh-cn becomes zh, zh-tw stays zh-tw to keep
// simplified and traditional files apart.
func targetLangFileCode(targetLang string) string {
	code := strings.ToLower(strings.TrimSpace(targetLang))
	code = strings.ReplaceAll(code, "_", "-")
	switch code {
	case "zh-cn", "zh", "zh-hans":
		return "zh"
	case "zh-tw", "zh-hant":
		return "zh-tw"
	case "":
		return "zh"
	}
	return code
}

// translatedLRCSuffix names the translated LRC. The historical default was
// the bare base name (a.lrc); with target-language naming it becomes
// a.<code>.lrc.
func translatedLRCSuffix(targetLang string, nameByTarget bool) string {
	if nameByTarget {
		return "." + targetLangFileCode(targetLang) + ".lrc"
	}
	return ".lrc"
}

// OutputPaths returns the files a run writes for a base name, in the
// order they are written: the plain file first, then the translation,
// then the combined one.
func OutputPaths(dir, base, format string, content subtitle.Content) []string {
	return OutputPathsNamed(dir, base, format, content, "", false)
}

// OutputPathsNamed is OutputPaths with the target-language naming option.
func OutputPathsNamed(dir, base, format string, content subtitle.Content, targetLang string, nameByTarget bool) []string {
	tgSRT := TranslatedSuffix(targetLang, ".srt", nameByTarget)
	tgLRC := translatedLRCSuffix(targetLang, nameByTarget)
	switch content {
	case subtitle.ContentTranslated:
		if format == "lrc" {
			return []string{filepath.Join(dir, base+tgLRC)}
		}
		return []string{filepath.Join(dir, base+tgSRT)}
	case subtitle.ContentBilingual:
		if format == "lrc" {
			return []string{
				filepath.Join(dir, base+".orig.lrc"),
				filepath.Join(dir, base+tgLRC),
				filepath.Join(dir, base+".combine.lrc"),
			}
		}
		return []string{
			filepath.Join(dir, base+".srt"),
			filepath.Join(dir, base+tgSRT),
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
	paths := OutputPathsNamed(req.OutputDir, base, format, content, cfg.TargetLanguage, cfg.NameByTargetLang)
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

// cleanupOutputs removes the original subtitle produced by transcription
// when translation ran and the option is on. User-supplied subtitles and
// reused sidecar files are never passed here as fromASR, and
// transcription-only or original-output runs keep their file because it
// is the result.
func cleanupOutputs(cfg config.Config, fromASR bool, outputs []string, onDelete func(string)) []string {
	if !fromASR || !cfg.NeedsTranslation() || !cfg.DiscardOriginalSubtitle {
		return outputs
	}
	content := subtitle.ParseContent(cfg.OutputContent)
	if content == subtitle.ContentOriginal || len(outputs) <= 1 {
		return outputs
	}
	if err := os.Remove(outputs[0]); err == nil {
		if onDelete != nil {
			onDelete(outputs[0])
		}
		return outputs[1:]
	}
	return outputs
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
	fromASR := false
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
		fromASR = true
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
	outputs = cleanupOutputs(req.Config, fromASR, outputs, func(path string) {
		req.log(logging.LevelInfo, "已删除听写原始字幕：%s", path)
	})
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
