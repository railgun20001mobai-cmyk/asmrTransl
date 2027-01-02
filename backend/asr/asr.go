// Package asr turns audio into subtitle cues, either with a local speech
// recognition program or with an online transcription API.
package asr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// LocalOptions describes a run of the local speech recognition program.
type LocalOptions struct {
	// Executable is the program, already resolved.
	Executable string
	// Input is the audio file.
	Input string
	// OutputSRT is where the program writes its subtitles.
	OutputSRT string
	// Model and Aligner are model files; an empty aligner makes the
	// command fail, as the workflow needs one.
	Model   string
	Aligner string
	// Backend is the recognition backend, as "qwen3-1.7b".
	Backend string
	// Language is the language code of the audio.
	Language string
	// MaxChars splits long sentences at about this many characters; 0
	// leaves the template's own limit alone.
	MaxChars int
	// Template is the command template.
	Template string
	// CacheDir keeps the program's downloads out of the user's profile.
	CacheDir string
	// Dir is the working directory of the program.
	Dir string
}

// bytesPerChar is how many UTF-8 bytes a character takes in the languages
// whose sentences are split by byte count.
func bytesPerChar(language string) int {
	switch language {
	case "ja", "zh", "ko":
		return 3
	case "ru":
		return 2
	default:
		return 1
	}
}

// BuildLocalCommand turns the template into the command that transcribes
// input, the way the original does.
func BuildLocalCommand(o LocalOptions) ([]string, error) {
	if o.Executable == "" {
		return nil, fmt.Errorf("asr: 未找到听写程序")
	}
	if o.Model == "" {
		return nil, fmt.Errorf("asr: 未选择听写模型")
	}
	if o.Aligner == "" {
		return nil, fmt.Errorf("asr: 未选择对齐模型")
	}
	command := tools.SplitTemplate(o.Template)
	if len(command) == 0 {
		return nil, fmt.Errorf("asr: 听写参数模板为空")
	}
	backend := strings.TrimSpace(o.Backend)
	if backend == "" {
		backend = "qwen3-1.7b"
	}
	language := strings.TrimSpace(o.Language)
	if language == "" {
		language = "auto"
	}
	// CrispASR's --output-file takes a path without an extension and adds
	// .srt / .json itself. Passing transcript.srt made it write nothing
	// (or transcript.srt.srt), so the subtitle read afterwards was missing.
	// OutputSRT keeps meaning the finished .srt path the caller reads.
	outputBase := strings.TrimSuffix(o.OutputSRT, filepath.Ext(o.OutputSRT))
	if outputBase == "" {
		outputBase = o.OutputSRT
	}
	replacements := map[string]string{
		"$crispasr_executable": o.Executable,
		"$model_file":          o.Model,
		"$aligner_file":        o.Aligner,
		"$backend":             backend,
		"$language":            language,
		"$output_file":         outputBase,
		"$input_file":          o.Input,
	}
	for i, token := range command {
		for placeholder, value := range replacements {
			token = strings.ReplaceAll(token, placeholder, value)
		}
		command[i] = token
	}
	command[0] = o.Executable
	command = tools.SetOption(command, []string{"--backend"}, "--backend", backend)
	command = tools.SetOption(command, []string{"--aligner-model", "-am"}, "--aligner-model", o.Aligner)
	if UsesCohereFix(backend, o.Model) {
		// Cohere mis-splits Japanese continuous text when CrispASR applies
		// --split-on-punct; turn it off and rebuild sentence cues from the
		// full JSON word timestamps instead.
		command = stripFlags(command, "--split-on-punct", "-sp")
		if !tools.HasOption(command, "--output-json-full", "-ojf") {
			command = append(command, "--output-json-full")
		}
	}
	if !tools.HasOption(command, "--print-progress", "-pp") {
		command = append(command, "--print-progress")
	}
	if o.MaxChars > 0 {
		// Drop every spelling of the limit so the template cannot win.
		filtered := make([]string, 0, len(command))
		skip := false
		for _, token := range command {
			if skip {
				skip = false
				continue
			}
			if token == "--max-len" || token == "-ml" {
				skip = true
				continue
			}
			if strings.HasPrefix(token, "--max-len=") || strings.HasPrefix(token, "-ml=") {
				continue
			}
			filtered = append(filtered, token)
		}
		command = append(filtered, "--max-len", strconv.Itoa(o.MaxChars*bytesPerChar(language)))
	}
	if o.CacheDir != "" && !tools.HasOption(command, "--cache-dir") {
		command = append(command, "--cache-dir", o.CacheDir)
	}
	return command, nil
}

// RunLocal transcribes input with the local program and returns its cues.
func RunLocal(ctx context.Context, runner tools.Runner, o LocalOptions, onLine func(string)) ([]subtitle.Cue, error) {
	command, err := BuildLocalCommand(o)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(o.OutputSRT), 0o755); err != nil {
		return nil, fmt.Errorf("asr: 创建输出目录失败：%w", err)
	}
	if err := runner.Run(ctx, command[0], command[1:], o.Dir, onLine); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(o.OutputSRT)
	if err != nil {
		return nil, fmt.Errorf("asr: 听写程序没有写出字幕文件 %s：%w", o.OutputSRT, err)
	}
	text, _, _ := subtitle.DecodeText(data)
	cues, err := subtitle.ParseSRT(text)
	if err != nil {
		return nil, err
	}
	if len(cues) == 0 {
		return nil, fmt.Errorf("asr: 听写结果为空")
	}
	if UsesCohereFix(o.Backend, o.Model) {
		jsonPath := strings.TrimSuffix(o.OutputSRT, filepath.Ext(o.OutputSRT)) + ".json"
		cues = RebuildCohereCues(cues, jsonPath)
	}
	for i := range cues {
		cues[i].Text = CollapseRepetitions(cues[i].Text)
	}
	return cues, nil
}

// stripFlags removes boolean flags (and their --flag=value forms) from a
// split command.
func stripFlags(command []string, names ...string) []string {
	want := map[string]bool{}
	for _, n := range names {
		want[n] = true
	}
	out := make([]string, 0, len(command))
	for _, token := range command {
		if want[token] {
			continue
		}
		if strings.HasPrefix(token, "--") && strings.Contains(token, "=") {
			if i := strings.Index(token, "="); want[token[:i]] {
				continue
			}
		}
		out = append(out, token)
	}
	return out
}

// OnlineOptions describes a call of an OpenAI-compatible transcription API.
type OnlineOptions struct {
	BaseURL  string
	APIKey   string
	Model    string
	Language string
	Proxy    string
	File     string
}

type transcriptionResponse struct {
	Text     string `json:"text"`
	Segments []struct {
		Start float64 `json:"start"`
		End   float64 `json:"end"`
		Text  string  `json:"text"`
	} `json:"segments"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// RunOnline transcribes a file with an OpenAI-compatible API. The reply
// must carry segments with times; a plain text reply is rejected, as the
// app needs a timeline.
func RunOnline(ctx context.Context, o OnlineOptions, onLine func(string)) ([]subtitle.Cue, error) {
	if strings.TrimSpace(o.BaseURL) == "" {
		return nil, fmt.Errorf("asr: 未填写在线听写接口地址")
	}
	if strings.TrimSpace(o.Model) == "" {
		return nil, fmt.Errorf("asr: 未填写在线听写模型")
	}
	f, err := os.Open(o.File)
	if err != nil {
		return nil, fmt.Errorf("asr: 打开音频失败：%w", err)
	}
	defer f.Close()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, err := w.CreateFormFile("file", filepath.Base(o.File))
	if err != nil {
		return nil, fmt.Errorf("asr: 准备上传失败：%w", err)
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, fmt.Errorf("asr: 读取音频失败：%w", err)
	}
	if err := w.WriteField("model", o.Model); err != nil {
		return nil, err
	}
	if err := w.WriteField("response_format", "verbose_json"); err != nil {
		return nil, err
	}
	if o.Language != "" {
		if err := w.WriteField("language", o.Language); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(strings.TrimSpace(o.BaseURL), "/") + "/audio/transcriptions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("asr: 建立请求失败：%w", err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	if o.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+o.APIKey)
	}
	transport := http.DefaultTransport
	if strings.TrimSpace(o.Proxy) != "" {
		if u, perr := url.Parse(o.Proxy); perr == nil {
			transport = &http.Transport{Proxy: http.ProxyURL(u)}
		}
	}
	client := &http.Client{Timeout: 30 * time.Minute, Transport: transport}
	if onLine != nil {
		onLine("上传音频到在线听写接口…")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("asr: 在线听写请求失败：%w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("asr: 读取在线听写响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("asr: 在线听写接口返回 %d：%s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var out transcriptionResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("asr: 解析在线听写响应失败：%w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return nil, fmt.Errorf("asr: 在线听写接口报错：%s", out.Error.Message)
	}
	if len(out.Segments) == 0 {
		return nil, fmt.Errorf("asr: 在线听写接口没有返回带时间轴的分段（需要 verbose_json 格式）")
	}
	cues := make([]subtitle.Cue, 0, len(out.Segments))
	for _, s := range out.Segments {
		text := strings.TrimSpace(s.Text)
		if text == "" {
			continue
		}
		cues = append(cues, subtitle.Cue{
			Start: time.Duration(s.Start * float64(time.Second)),
			End:   time.Duration(s.End * float64(time.Second)),
			Text:  text,
		})
	}
	if len(cues) == 0 {
		return nil, fmt.Errorf("asr: 在线听写结果为空")
	}
	subtitle.Renumber(cues)
	return cues, nil
}
