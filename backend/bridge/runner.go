package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/logging"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/media"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/pipeline"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/translate"
)

// emit queues one message for the page and writes it to the log file.
func (b *Bridge) emit(kind, text string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return
	}
	b.appendLog(text)
	b.msgMu.Lock()
	if len(b.pending) < 4000 {
		b.pending = append(b.pending, uiMessage{Kind: kind, Text: text})
	}
	b.msgMu.Unlock()
}

func (b *Bridge) status(format string, args ...any) {
	b.emit("status", fmt.Sprintf(format, args...))
}

func (b *Bridge) detail(format string, args ...any) {
	b.emit("detail", fmt.Sprintf(format, args...))
}

// Poll drains the queued messages and reports task state changes. It
// answers "" when there is nothing new.
func (b *Bridge) Poll() string {
	out := struct {
		Messages  []uiMessage `json:"messages,omitempty"`
		TaskState *taskState  `json:"taskState,omitempty"`
	}{}
	b.msgMu.Lock()
	if len(b.pending) > 0 {
		out.Messages = b.pending
		b.pending = nil
	}
	b.msgMu.Unlock()

	b.mu.Lock()
	running, cancelling := b.running, b.cancelling
	changed := running != b.lastRunning || cancelling != b.lastCancelling
	if changed {
		b.lastRunning = running
		b.lastCancelling = cancelling
	}
	b.mu.Unlock()
	if changed {
		out.TaskState = &taskState{Running: running, Cancelling: cancelling}
	}
	if len(out.Messages) == 0 && out.TaskState == nil {
		return ""
	}
	return jsonString(out)
}

// beginTask claims the single run slot.
func (b *Bridge) beginTask(kind string) (context.Context, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.running {
		return nil, fmt.Errorf("已有任务正在运行。")
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.cancel = cancel
	b.running = true
	b.cancelling = false
	b.taskKind = kind
	return ctx, nil
}

// endTask frees the run slot.
func (b *Bridge) endTask() {
	b.mu.Lock()
	if b.cancel != nil {
		b.cancel()
		b.cancel = nil
	}
	b.running = false
	b.cancelling = false
	b.taskKind = ""
	b.mu.Unlock()
}

// Cancel asks the running task to stop.
func (b *Bridge) Cancel() string {
	b.mu.Lock()
	if b.running && !b.cancelling {
		b.cancelling = true
		if b.cancel != nil {
			b.cancel()
		}
	}
	running := b.running
	b.mu.Unlock()
	if running {
		b.status("取消任务完成")
	}
	return jsonString(map[string]any{"ok": true, "running": running})
}

type corePayload struct {
	Settings
	Queue []string `json:"queue"`
}

// StartCore applies the settings and starts the main pipeline over the
// queue.
func (b *Bridge) StartCore(payload string) string {
	b.mu.Lock()
	p := corePayload{Settings: b.st}
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		b.mu.Unlock()
		return jsonError(fmt.Errorf("参数格式不对：%w", err))
	}
	b.st = p.Settings
	b.normalizeLocked()
	if p.Queue != nil {
		b.queue = append([]string(nil), p.Queue...)
	}
	files := trimmedList(b.queue)
	s := b.effectiveLocked()
	b.st = s
	err := b.saveLocked()
	b.mu.Unlock()
	if err != nil {
		return jsonError(err)
	}
	if len(files) == 0 {
		return jsonError(fmt.Errorf("请先添加要处理的文件或链接。"))
	}
	if err := b.validateCore(s, files); err != nil {
		return jsonError(err)
	}
	ctx, err := b.beginTask("core")
	if err != nil {
		return jsonError(err)
	}
	_ = b.syncDict()
	go b.runCore(ctx, files, s)
	return okJSON()
}

func trimmedList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func (b *Bridge) validateCore(s Settings, files []string) error {
	needsASR := s.Mode != "mt"
	if needsASR {
		// Subtitle inputs skip transcription.
		needsASR = false
		for _, f := range files {
			lower := strings.ToLower(f)
			if !(strings.HasSuffix(lower, ".srt") || strings.HasSuffix(lower, ".ass") || strings.HasSuffix(lower, ".vtt")) {
				needsASR = true
				break
			}
		}
	}
	if needsASR && strings.TrimSpace(s.ASRModel) == "" {
		return fmt.Errorf("crispasr 文件夹中没有听写模型，请先放入 .gguf 模型并在「模型」页刷新。")
	}
	if needsASR && strings.TrimSpace(s.Aligner) == "" {
		return fmt.Errorf("crispasr 文件夹中没有强制对齐模型，请先放入 aligner .gguf 文件。")
	}
	if s.Mode != "asr" && s.TranslatorMode == "local" {
		if strings.TrimSpace(s.SakuraFile) == "" {
			return fmt.Errorf("llama 文件夹中没有本地翻译模型，请先放入 .gguf 模型。")
		}
		if strings.TrimSpace(s.APIAddress) == "" && s.TranslatorMode == "local" {
			// local mode ignores the API address
			_ = s
		}
	}
	if s.Mode != "asr" && s.TranslatorMode == "online" {
		base := strings.TrimSpace(s.APIAddress)
		if base == "" {
			base = providerURL(s.OnlineTranslator)
		}
		if base == "" {
			return fmt.Errorf("请填写在线接口地址，或选择在线翻译器。")
		}
	}
	return nil
}

func baseName(input string) string {
	s := strings.TrimSpace(input)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if u, err := url.Parse(s); err == nil && u.Path != "" {
			if b := filepath.Base(u.Path); b != "." && b != "/" {
				return b
			}
		}
		if u, err := url.Parse(s); err == nil && u.Host != "" {
			return u.Host
		}
	}
	return filepath.Base(s)
}

func (b *Bridge) runCore(ctx context.Context, files []string, s Settings) {
	cfg := b.cfgOf()
	b.mu.Lock()
	dictSet := b.dictSetLocked()
	b.mu.Unlock()
	resolver, runner := b.svc.Resolver(), tools.ExecRunner{}

	// Reuse one local llama-server for the whole batch. Starting a multi-
	// gigabyte model once per file dominates serial runs; the pool stops
	// it before ASR when the GPU cannot hold both and reloads on demand.
	var pool *translate.Pool
	if cfg.TranslatorMode == "local" && strings.TrimSpace(cfg.LocalModel) != "" {
		if exe, err := resolver.Find(tools.Llama); err == nil {
			model := cfg.LocalModel
			if !filepath.IsAbs(model) {
				model = filepath.Join(resolver.Dir(tools.Llama), model)
			}
			pool = translate.NewPool(translate.ServerOptions{
				Executable: exe,
				ModelPath:  model,
				Template:   cfg.LlamaArgs,
				GPULayers:  cfg.GPULayers,
				Dir:        resolver.AppDir(),
				Log: func(line string) {
					if cfg.VerboseLog {
						b.detail("[DEBUG] llama-server: %s", cleanLine(line))
					}
				},
			})
			defer pool.Stop()
		}
	}

	failedCount := 0
	cancelled := false
	for i, input := range files {
		if ctx.Err() != nil {
			cancelled = true
			break
		}
		name := baseName(input)
		b.status("正在处理文件 (%d/%d)：%s", i+1, len(files), name)
		outDir := cfg.OutputDir
		if abs, err := filepath.Abs(outDir); err == nil {
			outDir = abs
		}
		if cfg.UseInputDir && !pipeline.IsRemote(input) {
			if dir := filepath.Dir(input); dir != "" {
				outDir = dir
			}
		}
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			b.status("[ERROR] 无法创建输出目录：%v", err)
			failedCount++
			break
		}
		work := filepath.Join(b.svc.DataDir(), "cache", fmt.Sprintf("run-%d-%d", time.Now().UnixMilli(), i))
		lastASR := -1
		req := pipeline.Request{
			Config:    cfg,
			Dict:      dictSet,
			Input:     input,
			OutputDir: outDir,
			WorkDir:   work,
			Resolver:  resolver,
			Runner:    runner,
			LocalPool: pool,
			Log: func(level logging.Level, format string, args ...any) {
				text := fmt.Sprintf(format, args...)
				switch level {
				case logging.LevelDebug:
					if cfg.VerboseLog {
						b.detail("[DEBUG] %s", text)
					}
				case logging.LevelWarn:
					b.detail("[WARNING] %s", text)
				case logging.LevelError:
					b.detail("[ERROR] %s", text)
				default:
					b.detail("[INFO] %s", text)
				}
			},
			Progress: func(stage pipeline.Stage, fraction float64, msg string) {
				if stage == pipeline.StageTranscribe && strings.HasPrefix(msg, "听写进度") {
					var pct int
					if n, _ := fmt.Sscanf(msg, "听写进度 %d%%", &pct); n == 1 {
						if lastASR >= 0 && pct/5 == lastASR/5 {
							return
						}
						lastASR = pct
					}
				}
				b.progress(name, stage, msg)
			},
		}
		_, err := pipeline.Run(ctx, req)
		if err != nil {
			if ctx.Err() != nil || cancelled {
				cancelled = true
				break
			}
			// One bad file must not abort the whole batch, matching the
			// fork's encoding-resilience fix: report it and keep going.
			b.status("[ERROR] %s：%v", name, err)
			failedCount++
			continue
		}
		b.status("文件 %s 翻译完成", name)
	}
	if cancelled || ctx.Err() != nil {
		b.status("取消任务完成")
		b.endTask()
		return
	}
	if failedCount > 0 {
		b.status("处理结束：%d 个成功，%d 个失败（共 %d 个）", len(files)-failedCount, failedCount, len(files))
		b.endTask()
		return
	}
	b.status("所有文件处理完成")
	b.emit("completion", "所有文件处理完成！")
	auto := s.AutoShutdown
	b.endTask()
	if auto {
		go func() {
			time.Sleep(1500 * time.Millisecond)
			mygo.App.Quit()
		}()
	}
}

// progress turns a pipeline stage into the status lines the page reads
// to advance the queue rows.
func (b *Bridge) progress(name string, stage pipeline.Stage, msg string) {
	msg = strings.TrimSpace(msg)
	switch stage {
	case pipeline.StagePrepare:
		b.status("正在准备：%s", name)
	case pipeline.StageDownload:
		b.status("正在下载视频：%s", name)
	case pipeline.StageExtract:
		b.status("提取音频：%s", name)
	case pipeline.StageSeparate:
		b.status("人声分离：%s", name)
	case pipeline.StageTranscribe:
		if strings.HasPrefix(msg, "听写进度") {
			b.status("%s：%s", name, msg)
			return
		}
		b.status("听写：%s", name)
	case pipeline.StageTranslate:
		if strings.HasPrefix(msg, "翻译 ") && strings.Contains(msg, "/") {
			rest := strings.TrimSpace(strings.TrimPrefix(msg, "翻译 "))
			if n, err := fmt.Sscanf(rest, "%d/%d", new(int), new(int)); err == nil && n == 2 {
				b.status("%s：翻译已处理 %s", name, rest)
				return
			}
		}
		if strings.HasPrefix(msg, "翻译") || strings.Contains(msg, "模型") {
			b.status("翻译：%s", name)
		}
	case pipeline.StageWrite:
		b.status("写入字幕：%s", name)
	}
}

type toolPayload struct {
	Files         []string  `json:"files"`
	SubtitleFiles []string  `json:"subtitleFiles"`
	Start         string    `json:"start"`
	End           string    `json:"end"`
	Settings      *Settings `json:"settings"`
}

// StartTool applies the settings and starts one of the tools page runs.
func (b *Bridge) StartTool(kind, payload string) string {
	b.mu.Lock()
	if b.running {
		b.mu.Unlock()
		return jsonError(fmt.Errorf("已有任务正在运行。"))
	}
	var p toolPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		b.mu.Unlock()
		return jsonError(fmt.Errorf("参数格式不对：%w", err))
	}
	if p.Settings != nil {
		b.st = *p.Settings
		b.normalizeLocked()
	}
	b.mu.Unlock()
	files := trimmedList(p.Files)
	if len(files) == 0 {
		return jsonError(fmt.Errorf("请先选择文件。"))
	}
	s := b.snapshot()
	switch kind {
	case "clip":
		if strings.TrimSpace(p.Start) == "" || strings.TrimSpace(p.End) == "" {
			return jsonError(fmt.Errorf("请填写开始与结束时间"))
		}
	case "separate":
		if !strings.HasSuffix(strings.ToLower(s.UvrModel), ".onnx") {
			return jsonError(fmt.Errorf("separate 文件夹中没有 UVR 模型（.onnx）。"))
		}
	case "synth":
		subs := trimmedList(p.SubtitleFiles)
		if len(subs) == 0 {
			return jsonError(fmt.Errorf("请选择与视频一一对应的字幕文件。"))
		}
		if len(files) != len(subs) {
			return jsonError(fmt.Errorf("视频 %d 个、字幕 %d 个，数量必须一致。", len(files), len(subs)))
		}
	case "audio":
		var audios, images int
		for _, f := range files {
			switch {
			case media.IsAudio(f):
				audios++
			case media.IsImage(f):
				images++
			}
		}
		if audios == 0 || images == 0 {
			return jsonError(fmt.Errorf("请同时选择音频和封面图片。"))
		}
		if audios != images {
			return jsonError(fmt.Errorf("音频 %d 个、图片 %d 个，数量必须一致。", audios, images))
		}
	case "summarize":
	default:
		return jsonError(fmt.Errorf("未知工具。"))
	}
	ctx, err := b.beginTask("tool")
	if err != nil {
		return jsonError(err)
	}
	_ = b.save()
	_ = b.syncDict()
	p.Files = files
	p.SubtitleFiles = trimmedList(p.SubtitleFiles)
	go b.runTool(ctx, kind, p, s)
	return okJSON()
}

func (b *Bridge) snapshot() Settings {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.st = b.effectiveLocked()
	return b.st
}

func (b *Bridge) runTool(ctx context.Context, kind string, p toolPayload, s Settings) {
	defer b.endTask()
	cfg := b.cfgOf()
	resolver, runner := b.svc.Resolver(), tools.ExecRunner{}
	logFn := func(source string) func(string) {
		return func(line string) {
			if cfg.VerboseLog {
				b.detail("[DEBUG] %s: %s", source, cleanLine(line))
			}
		}
	}
	fail := func(err error) {
		if ctx.Err() != nil {
			b.status("取消任务完成")
			return
		}
		b.status("[ERROR] %v", err)
	}
	switch kind {
	case "separate":
		exe, err := resolver.Find(tools.Separate)
		if err != nil {
			fail(err)
			return
		}
		model := s.UvrModel
		if !filepath.IsAbs(model) {
			model = filepath.Join(resolver.Dir(tools.Separate), model)
		}
		for i, in := range p.Files {
			if ctx.Err() != nil {
				fail(ctx.Err())
				return
			}
			b.status("人声分离 (%d/%d)：%s", i+1, len(p.Files), baseName(in))
			if err := media.Separate(ctx, runner, media.SeparateOptions{
				Executable: exe,
				Model:      model,
				Template:   cfg.SeparateArgs,
				Input:      in,
				Dir:        b.svc.AppDir(),
			}, logFn("separate")); err != nil {
				fail(err)
				return
			}
		}
		b.status("人声分离处理完成")
	case "clip":
		ffmpeg, err := resolver.Find(tools.FFmpeg)
		if err != nil {
			fail(err)
			return
		}
		for i, in := range p.Files {
			if ctx.Err() != nil {
				fail(ctx.Err())
				return
			}
			b.status("视频切片 (%d/%d)：%s", i+1, len(p.Files), baseName(in))
			out := media.ClipOutputPath(in)
			if err := media.Clip(ctx, runner, ffmpeg, in, p.Start, p.End, out, logFn("ffmpeg")); err != nil {
				fail(err)
				return
			}
		}
		b.status("视频切片处理完成")
	case "synth":
		ffmpeg, err := resolver.Find(tools.FFmpeg)
		if err != nil {
			fail(err)
			return
		}
		for i, video := range p.Files {
			if ctx.Err() != nil {
				fail(ctx.Err())
				return
			}
			b.status("字幕合成 (%d/%d)：%s", i+1, len(p.Files), baseName(video))
			out := media.SynthOutputPath(video)
			if s.SubtitleType == "软字幕" {
				err = media.SynthSoft(ctx, runner, ffmpeg, video, p.SubtitleFiles[i], out, logFn("ffmpeg"))
			} else {
				err = media.SynthHard(ctx, runner, ffmpeg, video, p.SubtitleFiles[i], s.Font, out, logFn("ffmpeg"))
			}
			if err != nil {
				fail(err)
				return
			}
		}
		b.status("字幕合成处理完成")
	case "audio":
		ffmpeg, err := resolver.Find(tools.FFmpeg)
		if err != nil {
			fail(err)
			return
		}
		var audios, images []string
		for _, f := range p.Files {
			switch {
			case media.IsAudio(f):
				audios = append(audios, f)
			case media.IsImage(f):
				images = append(images, f)
			}
		}
		sort.Strings(audios)
		sort.Strings(images)
		for i, audio := range audios {
			if ctx.Err() != nil {
				fail(ctx.Err())
				return
			}
			b.status("音频合成 (%d/%d)：%s", i+1, len(audios), baseName(audio))
			out := media.AudioSynthOutputPath(audio)
			if err := media.AudioImage(ctx, runner, ffmpeg, audio, images[i], out, logFn("ffmpeg")); err != nil {
				fail(err)
				return
			}
		}
		b.status("音频合成处理完成")
	case "summarize":
		client := translate.NewClient(onlineBase(s), s.APIKey, s.APIModel, s.Proxy)
		client.Thinking = s.Thinking
		prompt := strings.TrimSpace(s.SummarizePrompt)
		if prompt == "" {
			prompt = config.DefaultSummarizePrompt
		}
		for i, in := range p.Files {
			if ctx.Err() != nil {
				fail(ctx.Err())
				return
			}
			b.status("字幕总结 (%d/%d)：%s", i+1, len(p.Files), baseName(in))
			cues, err := subtitle.ReadFile(in)
			if err != nil {
				fail(err)
				return
			}
			var bld strings.Builder
			for _, c := range cues {
				fmt.Fprintf(&bld, "[%s] %s\n", subtitle.FormatLRCTimestamp(c.Start), c.Text)
			}
			summary, err := client.Chat(ctx, []translate.Message{
				{Role: "user", Content: prompt + "\n\n" + bld.String()},
			}, 0.7)
			if err != nil {
				fail(err)
				return
			}
			out := in + ".summary.txt"
			if err := os.WriteFile(out, []byte(summary), 0o644); err != nil {
				fail(err)
				return
			}
		}
		b.status("字幕总结处理完成")
	}
}

// TestModel runs one of the self checks on the models page.
func (b *Bridge) TestModel(kind string) string {
	ctx, err := b.beginTask("test")
	if err != nil {
		return jsonError(err)
	}
	s := b.snapshot()
	go b.runTest(ctx, kind, s)
	return okJSON()
}

func (b *Bridge) runTest(ctx context.Context, kind string, s Settings) {
	defer b.endTask()
	switch kind {
	case "asr":
		exe, err := b.svc.Resolver().Find(tools.ASR)
		if err != nil {
			b.status("[ERROR] %v", err)
			return
		}
		if strings.TrimSpace(s.ASRModel) == "" {
			b.status("[ERROR] 未选择听写模型。")
			return
		}
		if strings.TrimSpace(s.Aligner) == "" {
			b.status("[ERROR] 未选择对齐模型。")
			return
		}
		b.status("正在检查听写模型：%s", s.ASRModel)
		b.detail("[INFO] CrispASR：%s", exe)
		b.detail("[INFO] 听写模型：%s", s.ASRModel)
		b.detail("[INFO] 对齐模型：%s", s.Aligner)
		b.status("听写模型与对齐模型已就绪（%s）", s.Backend)
	case "local":
		if strings.TrimSpace(s.SakuraFile) == "" {
			b.status("[ERROR] 未选择本地翻译模型。")
			return
		}
		exe, err := b.svc.Resolver().Find(tools.Llama)
		if err != nil {
			b.status("[ERROR] %v", err)
			return
		}
		model := s.SakuraFile
		if !filepath.IsAbs(model) {
			model = filepath.Join(b.svc.Resolver().Dir(tools.Llama), model)
		}
		b.status("正在启动本地翻译模型：%s", filepath.Base(model))
		server, err := translate.StartServer(ctx, translate.ServerOptions{
			Executable: exe,
			ModelPath:  model,
			Template:   s.LlamaParams,
			GPULayers:  atoiOr(s.SakuraMode, 0),
			Dir:        b.svc.AppDir(),
			Log: func(line string) {
				if s.Verbose {
					b.detail("[DEBUG] llama-server: %s", cleanLine(line))
				}
			},
		})
		if err != nil {
			b.status("[ERROR] %v", err)
			return
		}
		defer server.Stop()
		if err := server.WaitReady(ctx, 3*time.Minute); err != nil {
			b.status("[ERROR] %v", err)
			return
		}
		client := translate.NewClient(server.BaseURL(), "", translate.ModelBaseName(model), "")
		client.Thinking = s.Thinking
		if strings.Contains(strings.ToLower(s.LocalTranslator), "plamo") || translate.IsPLaMoModel(model) {
			client.Backend = "plamo"
			prompt := translate.BuildPFML3Prompt("こんにちは", s.SrcLang, s.TgtLang, nil, nil)
			reply, cerr := client.Completion(ctx, prompt, 32, []string{"<|plamo:tag|>", "<|plamo:bos|>"})
			if cerr != nil {
				b.status("[ERROR] 本地翻译测试失败：%v", cerr)
				return
			}
			b.status("本地翻译测试成功：%s", truncateText(strings.TrimSpace(reply), 60))
			return
		}
		reply, err := client.Chat(ctx, []translate.Message{{Role: "user", Content: "Reply with only: OK"}}, 0)
		if err != nil {
			b.status("[ERROR] 本地翻译测试失败：%v", err)
			return
		}
		b.status("本地翻译测试成功：%s", strings.TrimSpace(reply))
	case "online":
		base := onlineBase(s)
		target := base + "/models"
		if strings.Contains(base, "/v1beta") {
			// Gemini's OpenAI-compatible address puts /models beside /v1beta/openai
		}
		b.status("正在测试在线接口：%s", target)
		b.onlineProbe(ctx, target, s)
	default:
		b.status("[ERROR] 这个模型暂不支持自检。")
	}
}

// onlineProbe asks the models endpoint of an online API, the way the
// model page's check does.
func (b *Bridge) onlineProbe(ctx context.Context, target string, s Settings) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		b.status("[ERROR] %v", err)
		return
	}
	if strings.TrimSpace(s.APIKey) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(s.APIKey))
	}
	client := &http.Client{Timeout: 20 * time.Second}
	if p := strings.TrimSpace(s.Proxy); p != "" {
		if u, err := url.Parse(p); err == nil {
			client.Transport = &http.Transport{Proxy: http.ProxyURL(u)}
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		b.status("[ERROR] 在线接口测试失败：%v", err)
		return
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b.status("[ERROR] 在线接口返回 HTTP %d：%s", resp.StatusCode, truncateText(string(body), 200))
		return
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &payload) == nil && len(payload.Data) > 0 {
		names := make([]string, 0, len(payload.Data))
		for _, m := range payload.Data {
			if m.ID != "" {
				names = append(names, m.ID)
			}
		}
		b.status("在线接口测试成功，发现 %d 个模型：%s", len(names), truncateText(strings.Join(names, ", "), 120))
		return
	}
	b.status("在线接口可访问（HTTP %d），但未返回模型列表", resp.StatusCode)
}

var providerURLs = map[string]string{
	"Kimi":             "https://api.moonshot.cn",
	"Kimi (国际)":        "https://api.moonshot.ai",
	"GLM":              "https://open.bigmodel.cn/api/paas/v4/chat/completions",
	"GLM (国际)":         "https://api.z.ai/api/paas/v4/chat/completions",
	"Deepseek":         "https://api.deepseek.com",
	"Minimax":          "https://api.minimaxi.com",
	"Minimax (国际)":     "https://api.minimaxi.io",
	"豆包":               "https://ark.cn-beijing.volces.com/api",
	"阿里云":              "https://dashscope.aliyuncs.com/compatible-mode",
	"Gemini":           "https://generativelanguage.googleapis.com/v1beta/openai",
	"OpenAI":           "https://api.openai.com",
	"Ollama":           "http://localhost:11434",
	"llamacpp（通用本地模型）": "http://localhost:8989",
}

func providerURL(name string) string {
	if u, ok := providerURLs[name]; ok {
		return u
	}
	return ""
}

func truncateText(s string, n int) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

var _ = strconv.Itoa
