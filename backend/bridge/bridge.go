// Package bridge connects the web page of the app to the Go backend.
//
// The page is the user's own VoiceTransl interface (web/index.html). It
// talks to a single object named Bridge through the MyGo runtime; the
// methods below answer in the same JSON shapes the original Qt bridge
// used, so the page runs unchanged.
package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// appVersion is shown on the about page and in the sidebar.
const appVersion = "v1.7.0"

// Settings is everything the page lets the user set, in the page's own
// vocabulary.
type Settings struct {
	Mode             string `json:"mode"`
	ASRModel         string `json:"asrModel"`
	Aligner          string `json:"aligner"`
	Backend          string `json:"backend"`
	SrcLang          string `json:"srcLang"`
	TgtLang          string `json:"tgtLang"`
	OutputTarget     string `json:"outputTarget"`
	OutputType       string `json:"outputType"`
	ASRLength        int    `json:"asrLength"`
	OutDir           string `json:"outDir"`
	UseInputDir      bool   `json:"useInputDir"`
	Concurrency      int    `json:"concurrency"`
	Segment          bool   `json:"segment"`
	SegmentMinutes   int    `json:"segmentMinutes"`
	AutoShutdown     bool   `json:"autoShutdown"`
	Verbose          bool   `json:"verbose"`
	TranslatorMode   string `json:"translatorMode"`
	OnlineTranslator string `json:"onlineTranslator"`
	LocalTranslator  string `json:"localTranslator"`
	APIKey           string `json:"apiKey"`
	APIAddress       string `json:"apiAddress"`
	APIModel         string `json:"apiModel"`
	SakuraFile       string `json:"sakuraFile"`
	SakuraMode       string `json:"sakuraMode"`
	Proxy            string `json:"proxy"`
	Thinking         bool   `json:"thinking"`
	Font             string `json:"font"`
	SubtitleType     string `json:"subtitleType"`
	UvrModel         string `json:"uvrModel"`
	DictBefore       string `json:"dictBefore"`
	DictGpt          string `json:"dictGpt"`
	DictAfter        string `json:"dictAfter"`
	ExtraPrompt      string `json:"extraPrompt"`
	PromptMode       string `json:"promptMode"`
	SummarizePrompt  string `json:"summarizePrompt"`
	ASRParams        string `json:"asrParams"`
	LlamaParams      string `json:"llamaParams"`
}

type stateFile struct {
	Settings Settings `json:"settings"`
	Queue    []string `json:"queue,omitempty"`
}

type uiMessage struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type taskState struct {
	Running    bool `json:"running"`
	Cancelling bool `json:"cancelling"`
}

// Bridge is the object the page calls.
type Bridge struct {
	svc      *app.Service
	statePath string
	logPath   string

	mu       sync.Mutex
	st       Settings
	queue    []string
	running  bool
	cancel   context.CancelFunc
	cancelling bool
	taskKind string

	// win is the window showing the page, set once it is made.
	win  *mygo.Window
	zoom float64

	msgMu   sync.Mutex
	pending []uiMessage
	// lastState is what the page was last told, so changes only are sent.
	lastRunning    bool
	lastCancelling bool
}

// New returns a bridge over svc, loading the page's settings from the
// app's data directory.
func New(svc *app.Service) *Bridge {
	b := &Bridge{
		svc:       svc,
		statePath: filepath.Join(svc.DataDir(), "webui.json"),
		logPath:   filepath.Join(svc.DataDir(), "logs", "webui.log"),
	}
	b.st = b.defaultSettings()
	if data, err := os.ReadFile(b.statePath); err == nil {
		var sf stateFile
		if json.Unmarshal(data, &sf) == nil {
			b.st = sf.Settings
			b.queue = sf.Queue
		}
	}
	b.normalizeLocked()
	return b
}

func (b *Bridge) defaultSettings() Settings {
	cfg := b.svc.Config()
	set := b.svc.Dict()
	// The defaults are the ones the original page starts with: transcribe
	// only, write the original text, serial translation, the first font
	// the machine has, and empty fields where it shows placeholders.
	s := Settings{
		Mode:             "asr",
		ASRModel:         cfg.ASRModel,
		Aligner:          cfg.ASRAligner,
		Backend:          firstNonEmpty(cfg.ASRBackend, "qwen3-1.7b"),
		SrcLang:          firstNonEmpty(cfg.ASRLanguage, "ja"),
		TgtLang:          shortLang(firstNonEmpty(cfg.TargetLanguage, "zh-cn")),
		OutputTarget:     "原文",
		OutputType:       "SRT",
		ASRLength:        cfg.ASRSentenceLength,
		OutDir:           cfg.OutputDir,
		UseInputDir:      cfg.UseInputDir,
		Concurrency:      0,
		SegmentMinutes:   10,
		Verbose:          cfg.VerboseLog,
		TranslatorMode:   "online",
		OnlineTranslator: onlineTranslators[0],
		LocalTranslator:  localTranslators[0],
		APIKey:           cfg.APIKey,
		APIAddress:       "",
		APIModel:         "",
		SakuraFile:       cfg.LocalModel,
		SakuraMode:       "100",
		Proxy:            cfg.Proxy,
		SubtitleType:     "硬字幕",
		UvrModel:         cfg.SeparateModel,
		DictBefore:       rulesText(set.Pre),
		DictGpt:          rulesText(set.Glossary),
		DictAfter:        rulesText(set.Post),
		ExtraPrompt:      set.Prompt,
		PromptMode:       "不修改",
		SummarizePrompt:  "",
		ASRParams:        cfg.ASRArgs,
		LlamaParams:      cfg.LlamaArgs,
	}
	if strings.TrimSpace(s.OutDir) == "" {
		s.OutDir = b.svc.OutputDir()
	}
	if s.TgtLang == "" {
		s.TgtLang = "zh-cn"
	}
	if s.SrcLang == "" {
		s.SrcLang = "ja"
	}
	if s.ASRParams == "" {
		s.ASRParams = config.DefaultASRArgs
	}
	if s.LlamaParams == "" {
		s.LlamaParams = config.DefaultLlamaArgs
	}
	return s
}

func firstNonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

// normalizeLocked fills what an old or edited settings file leaves out.
func (b *Bridge) normalizeLocked() {
	s := &b.st
	switch s.Mode {
	case "both", "asr", "mt":
	default:
		s.Mode = "both"
	}
	if s.SrcLang == "" {
		s.SrcLang = "ja"
	}
	if s.TgtLang == "" {
		s.TgtLang = "zh-cn"
	}
	switch s.OutputTarget {
	case "原文", "目标", "双语":
	default:
		s.OutputTarget = "双语"
	}
	s.OutputType = strings.ToUpper(s.OutputType)
	if s.OutputType != "LRC" {
		s.OutputType = "SRT"
	}
	if s.ASRLength < 0 {
		s.ASRLength = 0
	}
	if s.ASRLength > 120 {
		s.ASRLength = 120
	}
	if s.Concurrency < 0 {
		s.Concurrency = 0
	}
	if s.Concurrency > 20 {
		s.Concurrency = 20
	}
	if s.SegmentMinutes < 1 {
		s.SegmentMinutes = 1
	}
	if s.SegmentMinutes > 20 {
		s.SegmentMinutes = 20
	}
	s.TranslatorMode = strings.TrimSpace(s.TranslatorMode)
	if s.TranslatorMode != "local" {
		s.TranslatorMode = "online"
	}
	if !contains(onlineTranslators, s.OnlineTranslator) {
		s.OnlineTranslator = onlineTranslators[0]
	}
	if !contains(localTranslators, s.LocalTranslator) {
		s.LocalTranslator = localTranslators[0]
	}
	if s.SubtitleType != "软字幕" {
		s.SubtitleType = "硬字幕"
	}
	if !contains([]string{"不修改", "追加", "覆盖"}, s.PromptMode) {
		s.PromptMode = "不修改"
	}
	if s.SakuraMode == "" {
		s.SakuraMode = "100"
	}
	if s.ASRParams == "" {
		s.ASRParams = config.DefaultASRArgs
	}
	if s.LlamaParams == "" {
		s.LlamaParams = config.DefaultLlamaArgs
	}
	if s.OnlineTranslator == "" {
		s.OnlineTranslator = onlineTranslators[0]
	}
	if s.LocalTranslator == "" {
		s.LocalTranslator = localTranslators[0]
	}
}

func (b *Bridge) saveLocked() error {
	sf := stateFile{Settings: b.st, Queue: b.queue}
	data, err := json.MarshalIndent(sf, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(b.statePath), 0o755); err != nil {
		return err
	}
	tmp := b.statePath + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, b.statePath)
}

func (b *Bridge) save() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.saveLocked()
}

// effectiveLocked keeps the chosen values pointing at something that
// exists, the way the original combos did when a list was refreshed.
func (b *Bridge) effectiveLocked() Settings {
	s := b.st
	asrModels := b.svc.ASRModels()
	s.ASRModel = pick(asrModels, s.ASRModel)
	aligners := b.svc.ASRAligners()
	s.Aligner = pick(aligners, s.Aligner)
	backends := b.svc.ASRBackends()
	s.Backend = pick(backends, s.Backend)
	llamaModels := b.svc.LlamaModels()
	s.SakuraFile = pick(llamaModels, s.SakuraFile)
	uvrModels := b.svc.SeparateModels()
	s.UvrModel = pick(uvrModels, s.UvrModel)
	fonts := b.svc.Fonts()
	if !contains(fonts, s.Font) {
		s.Font = pick(fonts, "")
	}
	for _, k := range []string{"src", "tgt", "output", "type", "sub", "prompt", "online", "local"} {
		_ = k
	}
	return s
}

func pick(list []string, selected string) string {
	if len(list) == 0 {
		return ""
	}
	if contains(list, selected) {
		return selected
	}
	return list[0]
}

func contains(list []string, v string) bool {
	for _, it := range list {
		if it == v {
			return true
		}
	}
	return false
}

// The fixed choices the page offers.
var (
	onlineTranslators = []string{
		"custom（自定义模型）", "Kimi", "Kimi (国际)", "GLM", "GLM (国际)",
		"Deepseek", "Minimax", "Minimax (国际)", "豆包", "阿里云",
		"Gemini", "OpenAI", "Ollama",
	}
	localTranslators = []string{
		"sakura（日语本地模型）", "llamacpp（通用本地模型）",
	}
	srcLangOptions = []opt{
		{"ja", "日本語(ja)"}, {"en", "English(en)"}, {"ko", "한국어(ko)"},
		{"ru", "Русский(ru)"}, {"fr", "Français(fr)"}, {"zh", "中文(zh)"},
	}
	tgtLangOptions = []opt{
		{"zh-cn", "简体中文(zh-cn)"}, {"zh-tw", "繁體中文(zh-tw)"}, {"en", "English(en)"},
		{"ja", "日本語(ja)"}, {"ko", "한국어(ko)"}, {"ru", "Русский(ru)"}, {"fr", "Français(fr)"},
	}
)

type opt struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type toolStatus struct {
	Path string
	OK   bool
}

func (b *Bridge) tool(kind tools.Kind) toolStatus {
	p, err := b.svc.Resolver().Find(kind)
	if err != nil {
		return toolStatus{}
	}
	return toolStatus{Path: p, OK: true}
}

func (b *Bridge) paths() map[string]string {
	dirs := b.svc.ModelDirs()
	return map[string]string{
		"output":   b.outputDir(),
		"crispasr": dirs["crispasr"],
		"llama":    dirs["llama"],
		"separate": dirs["separate"],
		"models":   b.modelRoot(dirs),
		"log":      b.logPath,
		"dict":     b.svc.DictDir(),
		"data":     b.svc.DataDir(),
	}
}

// modelRoot is the folder holding the model folders (crispasr, llama,
// separate): the one the "模型根目录" row shows and "打开模型目录" opens,
// falling back to the program's own folder when they are elsewhere.
func (b *Bridge) modelRoot(dirs map[string]string) string {
	asr := strings.TrimRight(dirs["crispasr"], `/\`)
	if asr != "" {
		if parent := filepath.Dir(asr); parent != "." && parent != asr {
			return parent
		}
	}
	return b.svc.AppDir()
}

func (b *Bridge) outputDir() string {
	b.mu.Lock()
	s := b.effectiveLocked()
	b.mu.Unlock()
	dir := strings.TrimSpace(s.OutDir)
	if dir == "" {
		dir = b.svc.OutputDir()
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// State returns the whole state the page adopts at start and on refresh.
func (b *Bridge) State() string {
	b.mu.Lock()
	s := b.effectiveLocked()
	b.st = s
	running, cancelling := b.running, b.cancelling
	queue := append([]string(nil), b.queue...)
	b.mu.Unlock()

	cfg := b.svc.Config()
	_ = cfg
	asrModels := b.svc.ASRModels()
	aligners := b.svc.ASRAligners()
	backends := b.svc.ASRBackends()
	llamaModels := b.svc.LlamaModels()
	uvrModels := b.svc.SeparateModels()

	options := map[string]any{
		"srcLangs":           optsOf(srcLangOptions),
		"tgtLangs":           optsOf(tgtLangOptions),
		"outputTargets":      []opt{{"原文", "原文"}, {"目标", "目标"}, {"双语", "双语"}},
		"outputTypes":        []opt{{"SRT", "SRT"}, {"LRC", "LRC"}},
		"asrModels":          textsOf(asrModels),
		"aligners":           textsOf(aligners),
		"backends":           textsOf(backends),
		"uvrModels":          textsOf(uvrModels),
		"sakuraModels":       textsOf(llamaModels),
		"onlineTranslators":  textsOf(onlineTranslators),
		"localTranslators":   textsOf(localTranslators),
		"fonts":              textsOf(b.svc.Fonts()),
		"subtitleTypes":      []opt{{"硬字幕", "硬字幕"}, {"软字幕", "软字幕"}},
		"promptModes":        []opt{{"不修改", "不修改"}, {"追加", "追加"}, {"覆盖", "覆盖"}},
	}
	runtime := map[string]any{
		"crispasrExe":    b.tool(tools.ASR).OK,
		"llamaExe":       b.tool(tools.Llama).OK,
		"ffmpegExe":      b.tool(tools.FFmpeg).OK,
		"asrModelCount":  len(asrModels),
		"alignerCount":   len(aligners),
		"uvrModelCount":  len(uvrModels),
		"sakuraModelCount": len(llamaModels),
	}
	return jsonString(map[string]any{
		"version":    appVersion,
		"running":    running,
		"cancelling": cancelling,
		"queue":      nonNil(queue),
		"settings":   s,
		"options":    options,
		"paths":      b.paths(),
		"runtime":    runtime,
		"logTail":    b.logTail(),
	})
}

func optsOf(list []opt) []opt { return list }

func textsOf(list []string) []opt {
	out := make([]opt, 0, len(list))
	for _, s := range list {
		out = append(out, opt{Value: s, Label: s})
	}
	return out
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func jsonString(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return `{"ok":false,"error":` + strconv.Quote(err.Error()) + `}`
	}
	return string(data)
}

func jsonError(err error) string {
	return jsonString(map[string]any{"ok": false, "error": err.Error()})
}

func okJSON() string { return `{"ok":true}` }

func (b *Bridge) logTail() []string {
	lines := b.readLogTail(200)
	if lines == nil {
		return []string{}
	}
	return lines
}

// readLogTail reads the last max lines of the page log.
func (b *Bridge) readLogTail(max int) []string {
	f, err := os.Open(b.logPath)
	if err != nil {
		return nil
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	size := info.Size()
	const window = 64 * 1024
	start := size - window
	if start < 0 {
		start = 0
	}
	buf := make([]byte, size-start)
	n, _ := f.ReadAt(buf, start)
	text := string(buf[:n])
	if start > 0 {
		if i := strings.IndexByte(text, '\n'); i >= 0 {
			text = text[i+1:]
		}
	}
	raw := strings.Split(text, "\n")
	out := make([]string, 0, len(raw))
	for _, line := range raw {
		line = cleanLine(line)
		if line != "" {
			out = append(out, line)
		}
	}
	if len(out) > max {
		out = out[len(out)-max:]
	}
	return out
}

// appendLog writes one line to the page's log file.
func (b *Bridge) appendLog(text string) {
	if err := os.MkdirAll(filepath.Dir(b.logPath), 0o755); err != nil {
		return
	}
	if info, err := os.Stat(b.logPath); err == nil && info.Size() > 4<<20 {
		// Keep the file from growing without bound: keep its last part.
		tail := b.readLogTail(3000)
		_ = os.WriteFile(b.logPath, []byte(strings.Join(tail, "\n")+"\n"), 0o644)
	}
	f, err := os.OpenFile(b.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	stamp := time.Now().Format("2006-01-02 15:04:05")
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fmt.Fprintf(f, "%s %s\n", stamp, cleanLine(line))
	}
}

func cleanLine(s string) string {
	s = strings.TrimRight(s, "\r")
	var b strings.Builder
	for _, r := range s {
		if r == '\t' || r >= 0x20 {
			b.WriteRune(r)
		}
	}
	return strings.TrimRight(b.String(), " ")
}

func modeOf(cfg config.Config) string {
	if cfg.NeedsTranslation() && cfg.NeedsTranscription() {
		return "both"
	}
	if cfg.NeedsTranscription() {
		return "asr"
	}
	return "mt"
}

func shortLang(code string) string {
	c := strings.ToLower(strings.TrimSpace(code))
	switch c {
	case "zh", "zh-cn", "zh-hans":
		return "zh-cn"
	case "zh-tw", "zh-hant":
		return "zh-tw"
	default:
		return c
	}
}

func targetLabelOf(content string) string {
	switch content {
	case "original":
		return "原文"
	case "translated":
		return "目标"
	default:
		return "双语"
	}
}

func rulesText(rules []dict.Rule) string {
	lines := make([]string, 0, len(rules))
	for _, r := range rules {
		if r.From == "" {
			continue
		}
		lines = append(lines, r.From+"\t"+r.To)
	}
	return strings.Join(lines, "\n")
}

func (b *Bridge) dictSetLocked() dict.Set {
	set := dict.Set{
		Glossary: dict.ParseRules(b.st.DictGpt),
		Pre:      dict.ParseRules(b.st.DictBefore),
		Post:     dict.ParseRules(b.st.DictAfter),
	}
	if b.st.PromptMode != "不修改" {
		set.Prompt = strings.TrimSpace(b.st.ExtraPrompt)
	}
	return set
}

// syncDict writes the dictionary files so other tools and the store see
// the same rules.
func (b *Bridge) syncDict() error {
	b.mu.Lock()
	set := b.dictSetLocked()
	b.mu.Unlock()
	return dict.NewStore(b.svc.DictDir()).Save(set)
}

// cfgOf maps the page's settings onto the backend's config.
func (b *Bridge) cfgOf() config.Config {
	b.mu.Lock()
	s := b.effectiveLocked()
	b.mu.Unlock()
	cfg := b.svc.Config()
	cfg.ProcessMode = "both"
	switch s.Mode {
	case "asr":
		cfg.ProcessMode = "transcribe"
	case "mt":
		cfg.ProcessMode = "translate"
	}
	cfg.OutputDir = strings.TrimSpace(s.OutDir)
	if cfg.OutputDir == "" {
		cfg.OutputDir = b.svc.OutputDir()
	}
	cfg.UseInputDir = s.UseInputDir
	cfg.CleanIntermediate = false
	cfg.Concurrency = s.Concurrency
	if cfg.Concurrency < 1 {
		cfg.Concurrency = 1
	}
	cfg.ASRMode = "local"
	cfg.ASRLanguage = s.SrcLang
	cfg.ASRSentenceLength = s.ASRLength
	cfg.ASRModel = s.ASRModel
	cfg.ASRAligner = s.Aligner
	cfg.ASRBackend = s.Backend
	cfg.ASRArgs = s.ASRParams
	cfg.TranslatorMode = s.TranslatorMode
	cfg.TargetLanguage = s.TgtLang
	cfg.APIBaseURL = onlineBase(s)
	cfg.APIKey = s.APIKey
	cfg.APIModel = s.APIModel
	cfg.LocalModel = s.SakuraFile
	cfg.LlamaArgs = s.LlamaParams
	cfg.GPULayers = atoiOr(s.SakuraMode, 0)
	cfg.Proxy = s.Proxy
	cfg.Thinking = s.Thinking
	cfg.OutputContent = contentOf(s.OutputTarget)
	if s.Mode == "asr" {
		// Transcription only writes the original subtitle, as the
		// original app does.
		cfg.OutputContent = "original"
	}
	cfg.SubtitleFormat = strings.ToLower(s.OutputType)
	cfg.SeparateModel = s.UvrModel
	cfg.SeparateArgs = config.Default().SeparateArgs
	cfg.SeparateInPipeline = false
	cfg.VerboseLog = s.Verbose
	cfg.SummarizePrompt = s.SummarizePrompt
	return cfg
}

// versionInPath matches a /v1, /v4 and the like in an API address.
var versionInPath = regexp.MustCompile(`/v\d+`)

// onlineBase turns the page's online translator choices into the base URL
// of an OpenAI-compatible API, the way the original did: a chosen
// provider has its own address, "custom" uses the address field, and a
// missing version path gets /v1.
func onlineBase(s Settings) string {
	base := strings.TrimSpace(s.APIAddress)
	if !strings.Contains(s.OnlineTranslator, "custom") {
		if u := providerURL(s.OnlineTranslator); u != "" {
			base = u
		}
	}
	if base == "" {
		base = "https://api.openai.com"
	}
	base = strings.TrimRight(base, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return strings.TrimSuffix(base, "/chat/completions")
	}
	if strings.HasSuffix(base, "/v1") {
		base = strings.TrimSuffix(base, "/v1")
	}
	if !versionInPath.MatchString(base) {
		base += "/v1"
	}
	return base
}

// AttachWindow gives the bridge the window showing the page, so that it
// can size the page as the original shell did.
func (b *Bridge) AttachWindow(w *mygo.Window) {
	b.mu.Lock()
	b.win = w
	z := b.zoom
	b.mu.Unlock()
	if w != nil && z > 0 {
		if p := w.Page(); p != nil {
			p.SetZoomFactor(z)
		}
	}
}

// PageZoom sets how large the page is drawn. The original window was a
// Qt one, which rounds the display's scale factor to a whole number
// (175% is drawn as 200%); the page asks for the same factor here so
// text, icons and controls come out the size they have there.
func (b *Bridge) PageZoom(z float64) string {
	if math.IsNaN(z) || z < 0.5 || z > 3 {
		return jsonError(fmt.Errorf("缩放比例不合适：%v", z))
	}
	b.mu.Lock()
	b.zoom = z
	w := b.win
	b.mu.Unlock()
	if w != nil {
		if p := w.Page(); p != nil {
			p.SetZoomFactor(z)
		}
	}
	return okJSON()
}

func contentOf(target string) string {
	switch target {
	case "原文":
		return "original"
	case "目标":
		return "translated"
	default:
		return "bilingual"
	}
}

func atoiOr(s string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return fallback
	}
	return n
}

// sortedUnique returns a sorted copy without duplicates.
func sortedUnique(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
