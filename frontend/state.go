package frontend

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/bridge"
)

// Opt is one choice the backend offers.
type Opt struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Options are the fixed choices the backend lists in State.
type Options struct {
	SrcLangs          []Opt `json:"srcLangs"`
	TgtLangs          []Opt `json:"tgtLangs"`
	OutputTargets     []Opt `json:"outputTargets"`
	OutputTypes       []Opt `json:"outputTypes"`
	ASRModels         []Opt `json:"asrModels"`
	Aligners          []Opt `json:"aligners"`
	Backends          []Opt `json:"backends"`
	UVRModels         []Opt `json:"uvrModels"`
	SakuraModels      []Opt `json:"sakuraModels"`
	OnlineTranslators []Opt `json:"onlineTranslators"`
	LocalTranslators  []Opt `json:"localTranslators"`
	Fonts             []Opt `json:"fonts"`
	SubtitleTypes     []Opt `json:"subtitleTypes"`
	PromptModes       []Opt `json:"promptModes"`
}

// GPUInfo is the first NVIDIA GPU reported by nvidia-smi.
type GPUInfo struct {
	Name    string `json:"name"`
	TotalMB int    `json:"totalMB"`
	FreeMB  int    `json:"freeMB"`
	OK      bool   `json:"ok"`
}

// ModelSuggestion is one VRAM-based model suggestion with its download
// page and whether the file is already present.
type ModelSuggestion struct {
	Role      string `json:"role"`
	File      string `json:"file"`
	Folder    string `json:"folder"`
	Size      string `json:"size"`
	URL       string `json:"url"`
	BackupURL string `json:"backupUrl"`
	Present   bool   `json:"present"`
}

// Runtime is what the backend says it found on disk.
type Runtime struct {
	CrispASRExe     bool              `json:"crispasrExe"`
	LlamaExe        bool              `json:"llamaExe"`
	FfmpegExe       bool              `json:"ffmpegExe"`
	ASRModelCount   int               `json:"asrModelCount"`
	AlignerCount    int               `json:"alignerCount"`
	UVRModelCount   int               `json:"uvrModelCount"`
	SakuraModelCnt  int               `json:"sakuraModelCount"`
	GPU             GPUInfo           `json:"gpu"`
	Recommendations []ModelSuggestion `json:"recommendations"`
}

// StatePayload is the JSON bridge.State returns.
type StatePayload struct {
	Version    string            `json:"version"`
	Running    bool              `json:"running"`
	Cancelling bool              `json:"cancelling"`
	Queue      []string          `json:"queue"`
	Settings   bridge.Settings   `json:"settings"`
	Options    Options           `json:"options"`
	Paths      map[string]string `json:"paths"`
	Runtime    Runtime           `json:"runtime"`
	LogTail    []string          `json:"logTail"`
}

// LogEntry is one line in the console and the log page.
type LogEntry struct {
	Time  string
	Level string
	Class string
	Kind  string
	Msg   string
}

// QueueFile is one row of the queue.
type QueueFile struct {
	ID       int
	Path     string
	Name     string
	Type     string
	Status   string
	Progress int
	Stage    int
}

// App is the native interface's state: signals the views bind to, and
// the actions that call the same backend bridge the web page used.
type App struct {
	br  *bridge.Bridge
	ctx *ui.Context

	Version      *ui.Signal[string]
	DataDir      string
	GlobalSearch *ui.Signal[string]
	searchInput  ui.Element
	prefsPath    string
	persistFP    string
	themeTimer   func()

	// Navigation and chrome.
	Page         *ui.Signal[string]
	ConsoleOpen  *ui.Signal[bool]
	ConsoleTab   *ui.Signal[int]
	ConsoleLevel *ui.Signal[string]
	ConsoleText  *ui.Signal[string]
	LogLevel     *ui.Signal[string]
	Logs         *ui.Signal[[]LogEntry]

	// Theme preferences (stored beside the page settings in native-ui.json).
	ThemeMode          *ui.Signal[string]
	Accent             *ui.Signal[string]
	ReduceMotion       *ui.Signal[bool]
	ReduceTransparency *ui.Signal[bool]
	CommandOpen        *ui.Signal[bool]
	CommandASR         *ui.Signal[string]
	CommandLlama       *ui.Signal[string]

	// Settings mirrored from bridge.Settings.
	Mode               *ui.Signal[string]
	ASRModel           *ui.Signal[string]
	Aligner            *ui.Signal[string]
	Backend            *ui.Signal[string]
	SrcLang            *ui.Signal[string]
	TgtLang            *ui.Signal[string]
	OutputTarget       *ui.Signal[string]
	OutputType         *ui.Signal[string]
	ASRLength          *ui.Signal[float64]
	ASRUseParam        *ui.Signal[bool]
	OutDir             *ui.Signal[string]
	UseInputDir        *ui.Signal[bool]
	Concurrency        *ui.Signal[float64]
	Segment            *ui.Signal[bool]
	SegmentMinutes     *ui.Signal[float64]
	AutoShutdown       *ui.Signal[bool]
	Verbose            *ui.Signal[bool]
	TranslatorMode     *ui.Signal[string]
	OnlineTranslator   *ui.Signal[string]
	LocalTranslator    *ui.Signal[string]
	APIKey             *ui.Signal[string]
	APIAddress         *ui.Signal[string]
	APIModel           *ui.Signal[string]
	SakuraFile         *ui.Signal[string]
	SakuraMode         *ui.Signal[string]
	Proxy              *ui.Signal[string]
	Thinking           *ui.Signal[bool]
	Font               *ui.Signal[string]
	SubtitleType       *ui.Signal[string]
	UVRModel           *ui.Signal[string]
	DictBefore         *ui.Signal[string]
	DictGpt            *ui.Signal[string]
	DictAfter          *ui.Signal[string]
	ExtraPrompt        *ui.Signal[string]
	PromptMode         *ui.Signal[string]
	SummarizePrompt    *ui.Signal[string]
	ASRParams          *ui.Signal[string]
	LlamaParams        *ui.Signal[string]
	DiscardOriginal    *ui.Signal[bool]
	NameByTargetLang   *ui.Signal[bool]
	AllowMultiInstance *ui.Signal[bool]

	// Backend lists.
	Opts          *ui.Signal[Options]
	Paths         *ui.Signal[map[string]string]
	Runtime       *ui.Signal[Runtime]
	DefaultOutput *ui.Signal[string]
	RevealKey     *ui.Signal[bool]
	DictState     *ui.Signal[string]

	// Queue and running task.
	Queue        *ui.Signal[[]QueueFile]
	Running      *ui.Signal[bool]
	Cancelling   *ui.Signal[bool]
	QueueFilter  *ui.Signal[int]
	QueueQuery   *ui.Signal[string]
	LinkOpen     *ui.Signal[bool]
	LinkDraft    *ui.Signal[string]
	AdvancedOpen *ui.Signal[bool]
	nextID       int
	taskKind     string
	taskLabel    string
	completion   bool
	hadError     bool
	cancelAsked  bool

	// Dictionary page.
	DictTab *ui.Signal[int]

	// Tools page.
	ToolTab        *ui.Signal[int]
	ToolSep        *ui.Signal[[]string]
	ToolClip       *ui.Signal[[]string]
	ToolSynthVideo *ui.Signal[[]string]
	ToolSynthSrt   *ui.Signal[[]string]
	ToolAudio      *ui.Signal[[]string]
	ToolSum        *ui.Signal[[]string]
	ClipStart      *ui.Signal[string]
	ClipEnd        *ui.Signal[string]

	// Settings page.
	SettingsTab *ui.Signal[int]

	pollCancel func()
}

type uiPrefs struct {
	Theme              string `json:"theme"`
	Accent             string `json:"accent"`
	ReduceTransparency bool   `json:"reduceTransparency"`
}

// NewApp builds the state over a bridge.
func NewApp(br *bridge.Bridge, dataDir string) *App {
	a := &App{
		br:           br,
		DataDir:      dataDir,
		prefsPath:    filepath.Join(dataDir, "native-ui.json"),
		Version:      ui.NewSignal("v2.3.1"),
		GlobalSearch: ui.NewSignal(""),

		Page:         ui.NewSignal("workbench"),
		ConsoleOpen:  ui.NewSignal(false),
		ConsoleTab:   ui.NewSignal(0),
		ConsoleLevel: ui.NewSignal("ALL"),
		ConsoleText:  ui.NewSignal("准备就绪 · 尚未开始处理"),
		LogLevel:     ui.NewSignal("ALL"),
		Logs:         ui.NewSignalFunc([]LogEntry(nil), slices.Equal),

		ThemeMode:          ui.NewSignal("light"),
		Accent:             ui.NewSignal("#007aff"),
		ReduceMotion:       ui.NewSignal(false),
		ReduceTransparency: ui.NewSignal(false),
		CommandOpen:        ui.NewSignal(false),
		CommandASR:         ui.NewSignal(""),
		CommandLlama:       ui.NewSignal(""),

		Mode:               ui.NewSignal("asr"),
		ASRModel:           ui.NewSignal(""),
		Aligner:            ui.NewSignal(""),
		Backend:            ui.NewSignal(""),
		SrcLang:            ui.NewSignal("ja"),
		TgtLang:            ui.NewSignal("zh-cn"),
		OutputTarget:       ui.NewSignal("原文"),
		OutputType:         ui.NewSignal("SRT"),
		ASRLength:          ui.NewSignal(0.0),
		ASRUseParam:        ui.NewSignal(true),
		OutDir:             ui.NewSignal(""),
		UseInputDir:        ui.NewSignal(false),
		Concurrency:        ui.NewSignal(0.0),
		Segment:            ui.NewSignal(false),
		SegmentMinutes:     ui.NewSignal(10.0),
		AutoShutdown:       ui.NewSignal(false),
		Verbose:            ui.NewSignal(false),
		TranslatorMode:     ui.NewSignal("online"),
		OnlineTranslator:   ui.NewSignal(""),
		LocalTranslator:    ui.NewSignal(""),
		APIKey:             ui.NewSignal(""),
		APIAddress:         ui.NewSignal(""),
		APIModel:           ui.NewSignal(""),
		SakuraFile:         ui.NewSignal(""),
		SakuraMode:         ui.NewSignal("100"),
		Proxy:              ui.NewSignal(""),
		Thinking:           ui.NewSignal(false),
		Font:               ui.NewSignal(""),
		SubtitleType:       ui.NewSignal("硬字幕"),
		UVRModel:           ui.NewSignal(""),
		DictBefore:         ui.NewSignal(""),
		DictGpt:            ui.NewSignal(""),
		DictAfter:          ui.NewSignal(""),
		ExtraPrompt:        ui.NewSignal(""),
		PromptMode:         ui.NewSignal("不修改"),
		SummarizePrompt:    ui.NewSignal(""),
		ASRParams:          ui.NewSignal(""),
		LlamaParams:        ui.NewSignal(""),
		DiscardOriginal:    ui.NewSignal(true),
		NameByTargetLang:   ui.NewSignal(false),
		AllowMultiInstance: ui.NewSignal(false),

		Opts:          ui.NewSignalFunc(Options{}, nil),
		Paths:         ui.NewSignalFunc(map[string]string{}, func(x, y map[string]string) bool { return mapsEqual(x, y) }),
		Runtime:       ui.NewSignalFunc(Runtime{}, nil),
		DefaultOutput: ui.NewSignal(""),
		RevealKey:     ui.NewSignal(false),
		DictState:     ui.NewSignal("已保存"),

		Queue:        ui.NewSignalFunc([]QueueFile{}, slices.Equal),
		Running:      ui.NewSignal(false),
		Cancelling:   ui.NewSignal(false),
		QueueFilter:  ui.NewSignal(0),
		QueueQuery:   ui.NewSignal(""),
		LinkOpen:     ui.NewSignal(false),
		LinkDraft:    ui.NewSignal(""),
		AdvancedOpen: ui.NewSignal(false),

		DictTab: ui.NewSignal(0),

		ToolTab:        ui.NewSignal(0),
		ToolSep:        ui.NewSignalFunc([]string(nil), slices.Equal),
		ToolClip:       ui.NewSignalFunc([]string(nil), slices.Equal),
		ToolSynthVideo: ui.NewSignalFunc([]string(nil), slices.Equal),
		ToolSynthSrt:   ui.NewSignalFunc([]string(nil), slices.Equal),
		ToolAudio:      ui.NewSignalFunc([]string(nil), slices.Equal),
		ToolSum:        ui.NewSignalFunc([]string(nil), slices.Equal),
		ClipStart:      ui.NewSignal("00:00:00.000"),
		ClipEnd:        ui.NewSignal("00:01:30.000"),

		SettingsTab: ui.NewSignal(0),
	}
	a.loadPrefs()
	a.adopt(a.br.State(), false)
	return a
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func (a *App) loadPrefs() {
	data, err := os.ReadFile(a.prefsPath)
	if err != nil {
		return
	}
	var p uiPrefs
	if json.Unmarshal(data, &p) == nil {
		if p.Theme != "" {
			a.ThemeMode.Set(p.Theme)
		}
		if p.Accent != "" {
			a.Accent.Set(p.Accent)
		}
		a.ReduceTransparency.Set(p.ReduceTransparency)
	}
}

func (a *App) savePrefs() {
	p := uiPrefs{Theme: a.ThemeMode.Peek(), Accent: a.Accent.Peek(), ReduceTransparency: a.ReduceTransparency.Peek()}
	if data, err := json.MarshalIndent(p, "", "  "); err == nil {
		_ = os.WriteFile(a.prefsPath, append(data, '\n'), 0o644)
	}
}

func (a *App) toast(text string) {
	if a.ctx != nil {
		a.ctx.Toast(text)
	}
}

func (a *App) toastAction(text, action string, fn func()) {
	if a.ctx != nil {
		a.ctx.ToastAction(text, action, fn)
	}
}

func (a *App) post(fn func()) {
	if a.ctx != nil {
		a.ctx.Post(fn)
	}
}

// adopt applies a State payload to the signals.
func (a *App) adopt(raw string, preserveQueue bool) {
	var st StatePayload
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		return
	}
	if st.Version != "" {
		a.Version.Set(st.Version)
	}
	a.Opts.Set(st.Options)
	a.Paths.Set(st.Paths)
	a.Runtime.Set(st.Runtime)
	a.DefaultOutput.Set(st.Paths["output"])

	s := st.Settings
	a.Mode.Set(s.Mode)
	a.ASRModel.Set(s.ASRModel)
	a.Aligner.Set(s.Aligner)
	a.Backend.Set(s.Backend)
	a.SrcLang.Set(s.SrcLang)
	a.TgtLang.Set(s.TgtLang)
	a.OutputTarget.Set(s.OutputTarget)
	a.OutputType.Set(s.OutputType)
	a.ASRLength.Set(float64(s.ASRLength))
	a.ASRUseParam.Set(s.ASRUseParam)
	out := strings.TrimSpace(s.OutDir)
	if out == "" {
		out = st.Paths["output"]
	}
	a.OutDir.Set(out)
	a.UseInputDir.Set(s.UseInputDir)
	a.Concurrency.Set(float64(s.Concurrency))
	a.Segment.Set(s.Segment)
	a.SegmentMinutes.Set(float64(s.SegmentMinutes))
	a.AutoShutdown.Set(s.AutoShutdown)
	a.Verbose.Set(s.Verbose)
	a.TranslatorMode.Set(s.TranslatorMode)
	a.OnlineTranslator.Set(s.OnlineTranslator)
	a.LocalTranslator.Set(s.LocalTranslator)
	a.APIKey.Set(s.APIKey)
	a.APIAddress.Set(s.APIAddress)
	a.APIModel.Set(s.APIModel)
	a.SakuraFile.Set(s.SakuraFile)
	a.SakuraMode.Set(s.SakuraMode)
	a.Proxy.Set(s.Proxy)
	a.Thinking.Set(s.Thinking)
	a.Font.Set(s.Font)
	a.SubtitleType.Set(s.SubtitleType)
	a.UVRModel.Set(s.UvrModel)
	a.DictBefore.Set(s.DictBefore)
	a.DictGpt.Set(s.DictGpt)
	a.DictAfter.Set(s.DictAfter)
	a.ExtraPrompt.Set(s.ExtraPrompt)
	a.PromptMode.Set(s.PromptMode)
	a.SummarizePrompt.Set(s.SummarizePrompt)
	a.ASRParams.Set(s.ASRParams)
	a.LlamaParams.Set(s.LlamaParams)
	a.DiscardOriginal.Set(s.DiscardOriginal)
	a.NameByTargetLang.Set(s.NameByTargetLang)
	a.AllowMultiInstance.Set(s.AllowMultiInstance)
	a.Running.Set(st.Running)
	a.Cancelling.Set(st.Cancelling)

	if !preserveQueue {
		a.Queue.Set(a.filesFromPaths(st.Queue))
	}
	if len(st.LogTail) > 0 && len(a.Logs.Peek()) == 0 {
		for _, line := range st.LogTail {
			cls := levelOf(line)
			a.appendLog(levelTag(cls), stripLevel(line), cls, "detail")
		}
		a.ConsoleText.Set("已载入最近的运行日志")
	}
	a.persistFP = a.fingerprint()
}

func (a *App) filesFromPaths(paths []string) []QueueFile {
	out := make([]QueueFile, 0, len(paths))
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		a.nextID++
		out = append(out, QueueFile{ID: a.nextID, Path: p, Name: baseName(p), Type: typeFor(p), Status: "waiting", Progress: 0, Stage: 0})
	}
	return out
}

// collect reads every setting into the bridge's shape.
func (a *App) collect() bridge.Settings {
	return bridge.Settings{
		Mode:               a.Mode.Get(),
		ASRModel:           a.ASRModel.Get(),
		Aligner:            a.Aligner.Get(),
		Backend:            a.Backend.Get(),
		SrcLang:            a.SrcLang.Get(),
		TgtLang:            a.TgtLang.Get(),
		OutputTarget:       a.OutputTarget.Get(),
		OutputType:         a.OutputType.Get(),
		ASRLength:          int(math.Round(a.ASRLength.Get())),
		ASRUseParam:        a.ASRUseParam.Get(),
		OutDir:             strings.TrimSpace(a.OutDir.Get()),
		UseInputDir:        a.UseInputDir.Get(),
		Concurrency:        int(math.Round(a.Concurrency.Get())),
		Segment:            a.Segment.Get(),
		SegmentMinutes:     int(math.Round(a.SegmentMinutes.Get())),
		AutoShutdown:       a.AutoShutdown.Get(),
		Verbose:            a.Verbose.Get(),
		TranslatorMode:     a.TranslatorMode.Get(),
		OnlineTranslator:   a.OnlineTranslator.Get(),
		LocalTranslator:    a.LocalTranslator.Get(),
		APIKey:             a.APIKey.Get(),
		APIAddress:         strings.TrimSpace(a.APIAddress.Get()),
		APIModel:           strings.TrimSpace(a.APIModel.Get()),
		SakuraFile:         a.SakuraFile.Get(),
		SakuraMode:         a.SakuraMode.Get(),
		Proxy:              strings.TrimSpace(a.Proxy.Get()),
		Thinking:           a.Thinking.Get(),
		Font:               a.Font.Get(),
		SubtitleType:       a.SubtitleType.Get(),
		UvrModel:           a.UVRModel.Get(),
		DictBefore:         a.DictBefore.Get(),
		DictGpt:            a.DictGpt.Get(),
		DictAfter:          a.DictAfter.Get(),
		ExtraPrompt:        a.ExtraPrompt.Get(),
		PromptMode:         a.PromptMode.Get(),
		SummarizePrompt:    a.SummarizePrompt.Get(),
		ASRParams:          a.ASRParams.Get(),
		LlamaParams:        a.LlamaParams.Get(),
		DiscardOriginal:    a.DiscardOriginal.Get(),
		NameByTargetLang:   a.NameByTargetLang.Get(),
		AllowMultiInstance: a.AllowMultiInstance.Get(),
	}
}

// modelChoices returns the llama model names the backend listed.
func (a *App) modelChoices() []string {
	opts := a.Opts.Peek().SakuraModels
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.Value)
	}
	return out
}

// matchModelForTranslator keeps the local model in step when the user
// changes only the translator dropdown.
func (a *App) matchModelForTranslator() {
	tr := a.LocalTranslator.Get()
	models := a.modelChoices()
	if tr == "" || len(models) == 0 {
		return
	}
	cur := a.SakuraFile.Get()
	pick := bridge.PickLocalModel(tr, cur, models)
	if pick != "" && pick != cur {
		a.SakuraFile.Set(pick)
	}
}

// matchTranslatorForModel switches the translator when the model changes.
func (a *App) matchTranslatorForModel() {
	model := a.SakuraFile.Get()
	if strings.TrimSpace(model) == "" {
		return
	}
	want := bridge.TranslatorForLocalModel(model)
	if want != "" && want != a.LocalTranslator.Get() {
		a.LocalTranslator.Set(want)
	}
}

func (a *App) fingerprint() string {
	data, _ := json.Marshal(a.collect())
	return string(data)
}

// watchSettings saves changes shortly after the user makes them.
func (a *App) installAutoSave(c *ui.Context) {
	fp := ui.NewMemo(func() string { return a.fingerprint() })
	ui.Watch(func() string { return fp.Get() }, func(now, _ string) {
		if now == a.persistFP {
			return
		}
		if a.themeTimer != nil {
			a.themeTimer()
		}
		var cancel func()
		cancel = c.After(450*time.Millisecond, func() {
			if a.fingerprint() != a.persistFP {
				a.saveSettings()
			}
			cancel = nil
		})
		a.themeTimer = cancel
	})
}

func (a *App) saveSettings() {
	data := a.fingerprint()
	res := a.br.ApplySettings(data)
	if strings.Contains(res, `"ok":false`) {
		a.toast("设置保存失败：" + errText(res))
		return
	}
	a.persistFP = data
	a.DictState.Set("已保存")
	// Keep the reported paths in step with the chosen output folder.
	paths := a.Paths.Peek()
	if strings.TrimSpace(a.OutDir.Peek()) != "" {
		np := make(map[string]string, len(paths)+1)
		for k, v := range paths {
			np[k] = v
		}
		np["output"] = strings.TrimSpace(a.OutDir.Peek())
		a.Paths.Set(np)
	}
}

func errText(res string) string {
	var m struct {
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(res), &m) == nil && m.Error != "" {
		return m.Error
	}
	return res
}

func okOf(res string) (bool, string) {
	var m struct {
		OK        bool   `json:"ok"`
		Error     string `json:"error"`
		Cancelled bool   `json:"cancelled"`
	}
	if json.Unmarshal([]byte(res), &m) != nil {
		return false, res
	}
	return m.OK, m.Error
}

// ── settings helpers ──

// Readiness is the shared answer to "are the models configured?".
type Readiness struct {
	Local        bool
	ASRModel     string
	Aligner      string
	LocalMt      string
	APIModel     string
	ASRReady     bool
	AlignerReady bool
	MTReady      bool
	MTBadge      string
}

func (a *App) readiness() Readiness {
	local := a.TranslatorMode.Get() == "local"
	asr := strings.TrimSpace(a.ASRModel.Get())
	aligner := strings.TrimSpace(a.Aligner.Get())
	localMt := strings.TrimSpace(a.SakuraFile.Get())
	apiModel := strings.TrimSpace(a.APIModel.Get())
	var badge string
	if local {
		if localMt != "" {
			badge = "就绪"
		} else {
			badge = "缺失"
		}
	} else {
		if apiModel != "" {
			badge = "在线"
		} else {
			badge = "未配置"
		}
	}
	return Readiness{
		Local: local, ASRModel: asr, Aligner: aligner, LocalMt: localMt, APIModel: apiModel,
		ASRReady: asr != "", AlignerReady: aligner != "", MTReady: local && localMt != "" || !local && apiModel != "",
		MTBadge: badge,
	}
}

// onlineExampleFor returns the sample API address and model name shown as
// placeholders for an online translator, matching the provider's own API
// instead of always showing OpenAI's.
func onlineExampleFor(translator string) (address, model string) {
	switch translator {
	case "Kimi":
		return "https://api.moonshot.cn/v1", "kimi-k2-0905-preview"
	case "Kimi (国际)":
		return "https://api.moonshot.ai/v1", "kimi-k2-0905-preview"
	case "GLM":
		return "https://open.bigmodel.cn/api/paas/v4", "glm-4.6"
	case "GLM (国际)":
		return "https://api.z.ai/api/paas/v4", "glm-4.6"
	case "Deepseek":
		return "https://api.deepseek.com/v1", "deepseek-chat"
	case "Minimax":
		return "https://api.minimaxi.com/v1", "MiniMax-M2"
	case "Minimax (国际)":
		return "https://api.minimaxi.io/v1", "MiniMax-M2"
	case "豆包":
		return "https://ark.cn-beijing.volces.com/api/v3", "doubao-seed-1-6-250615"
	case "阿里云":
		return "https://dashscope.aliyuncs.com/compatible-mode/v1", "qwen-plus"
	case "Gemini":
		return "https://generativelanguage.googleapis.com/v1beta/openai", "gemini-2.5-flash"
	case "Ollama":
		return "http://127.0.0.1:11434/v1", "qwen3:8b"
	case "OpenAI":
		return "https://api.openai.com/v1", "gpt-4.1-mini"
	}
	// custom（自定义模型）and anything unknown fall back to OpenAI's shape
	// as the generic OpenAI-compatible example.
	return "https://api.openai.com/v1", "gpt-4.1-mini"
}

// onlineTranslationMissing reports whether the online translator is in
// use (or would be in a translating mode) but has no model configured.
// The engine status then reads "未配置在线翻译" instead of reporting
// missing model files.
func (a *App) onlineTranslationMissing() bool {
	if a.Mode.Get() == "asr" {
		return false
	}
	if a.TranslatorMode.Get() == "local" {
		return false
	}
	return strings.TrimSpace(a.APIModel.Get()) == ""
}

// EngineInfo is the title, subtitle and missing state of the engine card.
func (a *App) engineInfo() (title, subtitle string, missing bool) {
	r := a.readiness()
	mode := a.Mode.Get()
	backend := a.Backend.Get()
	asrNeeded := mode != "mt"
	mtNeeded := mode != "asr"
	missing = (asrNeeded && !r.ASRReady) || (mtNeeded && !r.MTReady)
	asrTitle := r.ASRModel
	if asrTitle == "" {
		asrTitle = "未配置听写模型"
	}
	mtTitle := r.LocalMt
	if r.Local {
		if mtTitle == "" {
			mtTitle = "未配置本地翻译模型"
		}
	} else {
		mtTitle = r.APIModel
		if mtTitle == "" {
			mtTitle = "未配置在线翻译"
		}
	}
	title = mtTitle
	switch mode {
	case "asr":
		title = asrTitle
		subtitle = "仅听写"
		if backend != "" {
			subtitle += " · " + backend
		}
	case "mt":
		subtitle = "仅翻译 · 本地模型"
		if !r.Local {
			if tr := a.OnlineTranslator.Get(); tr != "" {
				subtitle = "仅翻译 · " + tr
			} else {
				subtitle = "仅翻译 · 在线接口"
			}
		}
	default:
		subtitle = asrTitle + " · 听写 + 翻译"
	}
	return
}

// ── logging and polling ──

var levelPrefix = regexp.MustCompile(`^\[(DEBUG|INFO|WARNING|ERROR|CRITICAL)\]\s*`)

func stripLevel(text string) string { return levelPrefix.ReplaceAllString(text, "") }

func levelOf(text string) string {
	raw := strings.ToLower(text)
	switch {
	case strings.HasPrefix(raw, "[error]") || strings.HasPrefix(raw, "[critical]") ||
		strings.Contains(raw, "traceback") || strings.Contains(raw, "exception"):
		return "error"
	case strings.HasPrefix(raw, "[warning]"):
		return "warn"
	case strings.HasPrefix(raw, "[debug]"):
		return "dim"
	case strings.Contains(text, "失败") || strings.Contains(text, "错误") || strings.Contains(text, "无法") || strings.Contains(text, "异常"):
		return "error"
	default:
		return "info"
	}
}

func levelTag(cls string) string {
	switch cls {
	case "error":
		return "错误"
	case "warn":
		return "警告"
	case "ok":
		return "完成"
	case "dim":
		return "详细"
	default:
		return "信息"
	}
}

func trimSummary(text string) string {
	s := strings.Join(strings.Fields(text), " ")
	r := []rune(s)
	if len(r) > 88 {
		return string(r[:87]) + "…"
	}
	return s
}

func (a *App) appendLog(level, msg, cls, kind string) {
	e := LogEntry{Time: time.Now().Format("15:04:05"), Level: level, Class: cls, Kind: kind, Msg: msg}
	a.Logs.Update(func(list []LogEntry) []LogEntry {
		out := append(list, e)
		if len(out) > 2000 {
			out = out[len(out)-2000:]
		}
		return out
	})
}

func (a *App) addLogLine(level, msg, cls, kind string) {
	a.appendLog(level, msg, cls, kind)
	if kind != "detail" {
		a.ConsoleText.Set(trimSummary(msg))
	}
}

func (a *App) startPolling(c *ui.Context) {
	if a.pollCancel != nil {
		return
	}
	var tick func()
	tick = func() {
		a.pollOnce()
		a.pollCancel = c.After(180*time.Millisecond, tick)
	}
	a.pollCancel = c.After(180*time.Millisecond, tick)
	ui.OnCleanup(func() {
		if a.pollCancel != nil {
			a.pollCancel()
			a.pollCancel = nil
		}
	})
}

func (a *App) pollOnce() {
	raw := a.br.Poll()
	if raw == "" {
		return
	}
	var out struct {
		Messages []struct {
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"messages"`
		TaskState *struct {
			Running    bool `json:"running"`
			Cancelling bool `json:"cancelling"`
		} `json:"taskState"`
	}
	if json.Unmarshal([]byte(raw), &out) != nil {
		return
	}
	for _, m := range out.Messages {
		a.onMessage(m.Kind, m.Text)
	}
	if out.TaskState != nil {
		a.onTaskState(out.TaskState.Running, out.TaskState.Cancelling)
	}
}

func (a *App) onMessage(kind, text string) {
	if kind == "completion" {
		a.completion = true
		if a.taskKind == "core" {
			a.Queue.Update(func(files []QueueFile) []QueueFile {
				out := slices.Clone(files)
				for i := range out {
					if out[i].Status != "failed" {
						out[i].Status, out[i].Progress, out[i].Stage = "done", 100, 4
					}
				}
				return out
			})
			msg := stripLevel(text)
			if msg == "" {
				msg = "所有文件处理完成"
			}
			a.addLogLine("完成", msg, "ok", "status")
		} else {
			a.addLogLine("完成", a.taskLabel+"已完成", "ok", "status")
		}
		return
	}
	if kind == "detail" {
		cls := levelOf(text)
		if cls == "error" {
			a.hadError = true
		}
		a.addLogLine(levelTag(cls), stripLevel(text), cls, "detail")
		return
	}
	a.handleStatus(text)
}

func compactText(s string) string {
	return strings.Join(strings.Fields(s), "")
}

var (
	reProcessed   = regexp.MustCompile(`^(.*?)[：:]\s*(?:翻译已处理|processed)\s*(\d+)\s*/\s*(\d+)`)
	reFileDone    = regexp.MustCompile(`(?:文件|File)\s+(.+?)\s+(?:翻译完成|translation complete)`)
	reFileStart   = regexp.MustCompile(`^正在处理文件\s*\(\d+/\d+\)[：:]\s*(.+)$`)
	reASRProgress = regexp.MustCompile(`^(.*?)[：:]\s*听写进度\s*(\d+)%`)
	reFileError   = regexp.MustCompile(`^\[ERROR\]\s*(.*?)[：:]\s*(.+)$`)
)

func (a *App) handleStatus(text string) {
	cls := levelOf(text)
	if cls == "error" {
		a.hadError = true
	}
	clean := stripLevel(text)
	a.addLogLine(levelTag(cls), clean, cls, "status")
	if cls == "error" {
		// A per-file failure in a batch: mark that row failed right away
		// so the rest of the batch can keep going.
		if m := reFileError.FindStringSubmatch(text); m != nil {
			name := strings.TrimSpace(m[1])
			a.Queue.Update(func(files []QueueFile) []QueueFile {
				out := slices.Clone(files)
				for i := range out {
					if out[i].Name == name || strings.HasSuffix(out[i].Name, name) || strings.HasSuffix(name, out[i].Name) {
						out[i].Status = "failed"
						break
					}
				}
				return out
			})
		}
		return
	}
	f := compactText(clean)
	isCore := a.taskKind == "core"
	var active = -1
	if isCore {
		files := a.Queue.Peek()
		for i := range files {
			if files[i].Status == "running" {
				active = i
				break
			}
		}
	}
	update := func(fn func(out []QueueFile)) {
		a.Queue.Update(func(files []QueueFile) []QueueFile {
			out := slices.Clone(files)
			fn(out)
			return out
		})
	}
	if active >= 0 {
		update(func(out []QueueFile) {
			cur := &out[active]
			switch {
			case strings.Contains(f, "音频提取") || strings.Contains(f, "提取音频") || strings.Contains(strings.ToLower(f), "extractingaudio"):
				cur.Stage = 0
				if cur.Progress < 6 {
					cur.Progress = 6
				}
			case strings.Contains(f, "听写") || strings.Contains(f, "语音识别") || strings.Contains(f, "识别完成") || strings.Contains(strings.ToLower(f), "transcrib"):
				cur.Stage = 1
				if cur.Progress < 18 {
					cur.Progress = 18
				}
			case strings.Contains(f, "翻译") || strings.Contains(strings.ToLower(f), "translat"):
				cur.Stage = 2
				if cur.Progress < 30 {
					cur.Progress = 30
				}
			case strings.Contains(f, "字幕转换") || strings.Contains(f, "合并") || strings.Contains(f, "合成") || strings.Contains(f, "写入") || strings.Contains(strings.ToLower(f), "subtitle"):
				cur.Stage = 3
				if cur.Progress < 90 {
					cur.Progress = 90
				}
			}
			if strings.Contains(f, "所有文件处理完成") || strings.Contains(strings.ToLower(f), "allfilesprocessed") {
				cur.Stage = 4
			}
		})
	}
	if isCore {
		if m := reFileStart.FindStringSubmatch(clean); m != nil {
			name := strings.TrimSpace(m[1])
			update(func(out []QueueFile) {
				for i := range out {
					if out[i].Name == name || strings.HasSuffix(out[i].Name, name) || strings.HasSuffix(name, out[i].Name) {
						if out[i].Status != "done" {
							out[i].Status, out[i].Stage = "running", 0
							if out[i].Progress < 1 {
								out[i].Progress = 1
							}
						}
						break
					}
				}
			})
		}
		if m := reASRProgress.FindStringSubmatch(clean); m != nil {
			name := strings.TrimSpace(m[1])
			pct, _ := strconv.Atoi(m[2])
			if pct < 0 {
				pct = 0
			}
			if pct > 100 {
				pct = 100
			}
			update(func(out []QueueFile) {
				target := -1
				for i := range out {
					if out[i].Name == name || strings.HasSuffix(out[i].Name, name) || strings.HasSuffix(name, out[i].Name) {
						target = i
						break
					}
				}
				if target < 0 {
					target = active
				}
				if target >= 0 {
					cur := &out[target]
					cur.Status, cur.Stage = "running", 1
					p := 6 + int(math.Round(float64(pct)*0.24))
					if cur.Progress < p {
						cur.Progress = p
					}
				}
			})
		}
		if m := reProcessed.FindStringSubmatch(clean); m != nil {
			name := strings.TrimSpace(m[1])
			done, _ := strconv.Atoi(m[2])
			total, _ := strconv.Atoi(m[3])
			pct := 0
			if total > 0 {
				pct = int(math.Round(float64(done) * 100 / float64(total)))
			}
			update(func(out []QueueFile) {
				target := -1
				for i := range out {
					if out[i].Name == name {
						target = i
						break
					}
				}
				if target < 0 {
					for i := range out {
						if strings.HasSuffix(out[i].Name, name) {
							target = i
							break
						}
					}
				}
				if target < 0 {
					target = active
				}
				if target >= 0 {
					cur := &out[target]
					cur.Status, cur.Stage = "running", 2
					p := 18 + int(math.Round(float64(pct)*0.77))
					if p > 95 {
						p = 95
					}
					if cur.Progress < p {
						cur.Progress = p
					}
				}
			})
		}
		if m := reFileDone.FindStringSubmatch(clean); m != nil {
			name := strings.TrimSpace(m[1])
			update(func(out []QueueFile) {
				for i := range out {
					if out[i].Name == name || strings.HasSuffix(out[i].Name, name) {
						out[i].Status, out[i].Stage, out[i].Progress = "done", 4, 100
						break
					}
				}
			})
		}
		if strings.Contains(f, "所有文件处理完成") || strings.Contains(strings.ToLower(f), "allfilesprocessed") {
			a.completion = true
			update(func(out []QueueFile) {
				for i := range out {
					if out[i].Status != "failed" {
						out[i].Status, out[i].Progress, out[i].Stage = "done", 100, 4
					}
				}
			})
		}
	}
	if strings.Contains(f, "取消任务完成") || strings.Contains(strings.ToLower(f), "cancellationcomplete") {
		a.cancelAsked = true
	}
}

func (a *App) onTaskState(running, cancelling bool) {
	was := a.Running.Peek()
	a.Running.Set(running)
	a.Cancelling.Set(cancelling)
	if running {
		a.markNextRunning()
	} else if was {
		a.finishTask()
	}
}

func (a *App) markNextRunning() {
	a.Queue.Update(func(files []QueueFile) []QueueFile {
		for i := range files {
			if files[i].Status == "running" {
				return files
			}
		}
		for i := range files {
			if files[i].Status == "waiting" || files[i].Status == "failed" {
				out := slices.Clone(files)
				out[i].Status, out[i].Stage = "running", 0
				if out[i].Progress < 1 {
					out[i].Progress = 1
				}
				return out
			}
		}
		return files
	})
}

func (a *App) finishTask() {
	if a.taskKind != "core" {
		switch {
		case a.completion:
			a.ConsoleText.Set(a.taskLabel + "已完成")
			a.addLogLine("完成", a.taskLabel+"已完成", "ok", "status")
			a.toast(a.taskLabel + "已完成")
		case a.cancelAsked || a.Cancelling.Peek():
			a.ConsoleText.Set(a.taskLabel + "已取消")
			a.addLogLine("警告", a.taskLabel+"已取消", "warn", "status")
			a.toast(a.taskLabel + "已取消")
		case a.hadError:
			a.ConsoleText.Set(a.taskLabel + "未完成 · 请查看日志")
			a.addLogLine("错误", a.taskLabel+"未完成，请查看日志", "error", "status")
			a.toast(a.taskLabel + "未完成，详情见日志")
		default:
			a.ConsoleText.Set(a.taskLabel + "已完成")
			a.addLogLine("完成", a.taskLabel+"已完成", "ok", "status")
			a.toast(a.taskLabel + "已完成")
		}
		a.cancelAsked, a.completion, a.hadError = false, false, false
		a.taskKind = ""
		return
	}
	files := a.Queue.Peek()
	switch {
	case a.completion:
		a.Queue.Update(func(list []QueueFile) []QueueFile {
			out := slices.Clone(list)
			for i := range out {
				if out[i].Status != "failed" {
					out[i].Status, out[i].Progress, out[i].Stage = "done", 100, 4
				}
			}
			return out
		})
		a.ConsoleText.Set("全部任务已完成")
		a.addLogLine("完成", "全部任务已完成 · 输出已就绪", "ok", "status")
		a.toast("全部任务已完成")
	case a.cancelAsked || a.Cancelling.Peek():
		a.Queue.Update(func(list []QueueFile) []QueueFile {
			out := slices.Clone(list)
			for i := range out {
				if out[i].Status == "running" {
					out[i].Status, out[i].Progress, out[i].Stage = "waiting", 0, 0
				}
			}
			return out
		})
		a.ConsoleText.Set("任务已取消 · 中间文件已保留")
		a.addLogLine("警告", "任务已取消 · 中间文件已保留", "warn", "status")
		a.toast("已取消，可稍后继续")
	case a.hadError:
		activeName := ""
		for _, f := range files {
			if f.Status == "running" {
				activeName = f.Name
				break
			}
		}
		a.Queue.Update(func(list []QueueFile) []QueueFile {
			out := slices.Clone(list)
			for i := range out {
				if out[i].Status == "running" {
					out[i].Status = "failed"
					break
				}
			}
			return out
		})
		a.ConsoleText.Set("任务未完成 · 请查看日志")
		a.addLogLine("错误", activeName+" · 处理失败，请查看日志", "error", "status")
		a.toast("任务未完成，详情见日志")
	default:
		a.Queue.Update(func(list []QueueFile) []QueueFile {
			out := slices.Clone(list)
			for i := range out {
				if out[i].Status == "running" {
					out[i].Status, out[i].Progress, out[i].Stage = "waiting", 0, 0
				}
			}
			return out
		})
		a.ConsoleText.Set("任务已结束")
	}
	a.cancelAsked, a.completion, a.hadError = false, false, false
	a.taskKind = ""
}

// ── actions ──

func (a *App) showPage(page string) {
	a.Page.Set(page)
}

func (a *App) openPath(kind string) {
	go func() {
		res := a.br.OpenPath(kind)
		if ok, err := okOf(res); !ok {
			a.post(func() { a.toast("打开失败：" + err) })
		}
	}()
}

func (a *App) openExternal(url string) {
	a.openPathExternal(url)
}

func (a *App) openPathExternal(url string) {
	go func() {
		res := a.br.OpenExternal(url)
		if ok, err := okOf(res); !ok {
			a.post(func() { a.toast("打开失败：" + err) })
		}
	}()
}

func (a *App) refreshModels() {
	res := a.br.RefreshModels()
	a.adopt(res, true)
	a.toast("模型列表已刷新")
	a.addLogLine("信息", "模型列表已刷新", "info", "status")
}

func (a *App) clearCache() {
	go func() {
		res := a.br.ClearCache()
		a.post(func() {
			ok, err := okOf(res)
			if !ok {
				if strings.Contains(res, `"cancelled":true`) {
					return
				}
				a.toast("清理失败：" + err)
				return
			}
			a.toast("中间文件已清理")
			a.addLogLine("完成", "中间文件已清理，输出文件保留", "ok", "status")
		})
	}()
}

func (a *App) testModel(kind, label string) {
	res := a.br.TestModel(kind)
	if ok, err := okOf(res); !ok {
		a.toast(label + "测试无法开始：" + err)
		return
	}
	a.toast(label + "测试已开始，结果会显示在控制台")
	a.ConsoleOpen.Set(true)
}

func (a *App) pickPaths(kind string, apply func([]string)) {
	go func() {
		res := a.br.PickFiles(kind)
		var out struct {
			Files []string `json:"files"`
			Error string   `json:"error"`
		}
		_ = json.Unmarshal([]byte(res), &out)
		a.post(func() {
			if out.Error != "" {
				a.toast("选择文件失败：" + out.Error)
				return
			}
			if len(out.Files) > 0 {
				apply(out.Files)
			}
		})
	}()
}

func (a *App) importQueue(kind string) {
	if a.Running.Peek() {
		a.toast("任务运行中，暂不能修改队列")
		return
	}
	a.pickPaths(kind, a.addPaths)
}

func (a *App) addPaths(paths []string) {
	if a.Running.Peek() {
		a.toast("任务运行中，暂不能修改队列")
		return
	}
	seen := map[string]bool{}
	for _, f := range a.Queue.Peek() {
		seen[f.Path] = true
	}
	var added []string
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		added = append(added, p)
	}
	if len(added) == 0 {
		a.toast("这些文件已经在队列中")
		return
	}
	a.nextID++
	files := slices.Clone(a.Queue.Peek())
	start := a.nextID
	for i, p := range added {
		files = append(files, QueueFile{ID: start + i, Path: p, Name: baseName(p), Type: typeFor(p), Status: "waiting"})
	}
	a.nextID += len(added) - 1
	a.Queue.Set(files)
	a.syncQueue()
	a.ConsoleText.Set(fmt.Sprintf("已添加 %d 个文件 · 等待开始", len(added)))
	a.toast(fmt.Sprintf("已添加 %d 个文件", len(added)))
}

func (a *App) syncQueue() {
	paths := make([]string, 0, len(a.Queue.Peek()))
	for _, f := range a.Queue.Peek() {
		paths = append(paths, f.Path)
	}
	data, _ := json.Marshal(paths)
	res := a.br.SetQueue(string(data))
	if ok, err := okOf(res); !ok {
		a.toast("队列保存失败：" + err)
	}
}

func (a *App) clearQueue() {
	if len(a.Queue.Peek()) == 0 {
		return
	}
	if a.Running.Peek() {
		a.toast("请先取消当前任务")
		return
	}
	saved := slices.Clone(a.Queue.Peek())
	a.Queue.Set([]QueueFile{})
	a.syncQueue()
	a.ConsoleText.Set("队列已清空")
	a.toastAction("已清空队列", "撤销", func() {
		a.Queue.Set(saved)
		a.syncQueue()
		a.toast("已恢复队列")
	})
}

func (a *App) changeOutputDir() {
	current := strings.TrimSpace(a.OutDir.Peek())
	if current == "" {
		current = a.DefaultOutput.Peek()
	}
	go func() {
		res := a.br.PickDir(current)
		var out struct {
			Path  string `json:"path"`
			Error string `json:"error"`
		}
		_ = json.Unmarshal([]byte(res), &out)
		a.post(func() {
			if out.Error != "" {
				a.toast(out.Error)
				return
			}
			if out.Path == "" {
				return
			}
			a.OutDir.Set(out.Path)
			a.saveSettings()
			a.toast("输出目录已更新")
		})
	}()
}

func (a *App) saveDictionaries() {
	payload := map[string]string{
		"dictGpt":         a.DictGpt.Peek(),
		"dictBefore":      a.DictBefore.Peek(),
		"dictAfter":       a.DictAfter.Peek(),
		"extraPrompt":     a.ExtraPrompt.Peek(),
		"promptMode":      a.PromptMode.Peek(),
		"summarizePrompt": a.SummarizePrompt.Peek(),
	}
	data, _ := json.Marshal(payload)
	res := a.br.SaveDictionaries(string(data))
	if ok, err := okOf(res); !ok {
		a.toast("保存失败：" + err)
		return
	}
	a.DictState.Set("已保存")
	a.persistFP = a.fingerprint()
	a.toast("词典已保存")
}

func (a *App) addTerm() {
	a.DictGpt.Update(func(s string) string { return "新しい言葉\t新词\n" + s })
	a.DictTab.Set(0)
	a.DictState.Set("未保存")
	a.toast("已插入新词条，编辑后会自动保存")
}

func (a *App) startOrCancel() {
	if a.Running.Peek() {
		a.requestCancel()
		return
	}
	files := a.Queue.Peek()
	if len(files) == 0 {
		a.toast("请先添加要处理的文件或链接")
		return
	}
	payload := map[string]any{}
	data, _ := json.Marshal(a.collect())
	_ = json.Unmarshal(data, &payload)
	queue := make([]string, 0, len(files))
	for _, f := range files {
		queue = append(queue, f.Path)
	}
	payload["queue"] = queue
	body, _ := json.Marshal(payload)
	res := a.br.StartCore(string(body))
	if ok, err := okOf(res); !ok {
		a.toast(err)
		a.addLogLine("错误", "无法开始任务："+err, "error", "status")
		return
	}
	a.persistFP = a.fingerprint()
	a.taskKind, a.taskLabel = "core", "任务"
	a.completion, a.hadError, a.cancelAsked = false, false, false
	a.Running.Set(true)
	a.Queue.Update(func(list []QueueFile) []QueueFile {
		out := slices.Clone(list)
		for i := range out {
			if out[i].Status != "done" {
				out[i].Status, out[i].Progress, out[i].Stage = "waiting", 0, 0
			}
		}
		return out
	})
	a.markNextRunning()
	a.ConsoleText.Set("任务已开始 · 正在准备")
	a.addLogLine("开始", fmt.Sprintf("任务已开始 · %d 个文件", len(files)), "ok", "status")
	a.toast("任务已开始")
}

func (a *App) requestCancel() {
	if !a.Running.Peek() || a.Cancelling.Peek() {
		return
	}
	a.cancelAsked = true
	res := a.br.Cancel()
	if ok, err := okOf(res); !ok {
		a.toast(err)
		return
	}
	a.Cancelling.Set(true)
	a.toast("正在取消任务…")
	a.addLogLine("警告", "已请求取消任务，正在等待进程退出", "warn", "status")
}

// startTool mirrors the web page's startTool.
func (a *App) startTool(kind string, payload map[string]any, label string) {
	settings := a.collect()
	payload["settings"] = settings
	body, _ := json.Marshal(payload)
	res := a.br.StartTool(kind, string(body))
	if ok, err := okOf(res); !ok {
		a.toast(err)
		return
	}
	a.persistFP = a.fingerprint()
	a.taskKind, a.taskLabel = "tool", label
	a.completion, a.hadError, a.cancelAsked = false, false, false
	a.Running.Set(true)
	a.addLogLine("开始", label+"已开始", "ok", "status")
	a.toast(label + "已开始")
	a.ConsoleOpen.Set(true)
}

func (a *App) pickToolFiles(sig *ui.Signal[[]string], kind string) {
	if a.Running.Peek() {
		a.toast("任务运行中，暂不能启动新任务")
		return
	}
	a.pickPaths(kind, func(paths []string) {
		sig.Update(func(list []string) []string {
			out := slices.Clone(list)
			for _, p := range paths {
				if !slices.Contains(out, p) {
					out = append(out, p)
				}
			}
			return out
		})
	})
}

func (a *App) startSeparate() {
	files := a.ToolSep.Peek()
	if len(files) == 0 {
		a.toast("请先选择音频或视频")
		return
	}
	if strings.TrimSpace(a.UVRModel.Peek()) == "" {
		a.toast("separate/ 中没有 UVR 模型")
		return
	}
	a.startTool("separate", map[string]any{"files": files}, "人声分离")
}

func (a *App) startClip() {
	files := a.ToolClip.Peek()
	if len(files) == 0 {
		a.toast("请先选择视频文件")
		return
	}
	start := strings.TrimSpace(a.ClipStart.Peek())
	end := strings.TrimSpace(a.ClipEnd.Peek())
	if start == "" || end == "" {
		a.toast("请填写开始与结束时间")
		return
	}
	a.startTool("clip", map[string]any{"files": files, "start": start, "end": end}, "视频切片")
}

func (a *App) startSynth() {
	videos, subs := a.ToolSynthVideo.Peek(), a.ToolSynthSrt.Peek()
	if len(videos) == 0 || len(subs) == 0 {
		a.toast("请选择视频与字幕文件")
		return
	}
	if len(videos) != len(subs) {
		a.toast(fmt.Sprintf("视频 %d 个、字幕 %d 个，数量必须一致", len(videos), len(subs)))
		return
	}
	a.startTool("synth", map[string]any{"files": videos, "subtitleFiles": subs}, "字幕合成")
}

func (a *App) startAudio() {
	files := a.ToolAudio.Peek()
	var audios, images int
	for _, f := range files {
		if mediaIsImage(f) {
			images++
		} else if mediaIsAudio(f) {
			audios++
		}
	}
	if audios == 0 || images == 0 {
		a.toast("请同时选择音频和封面图片")
		return
	}
	if audios != images {
		a.toast(fmt.Sprintf("音频 %d 个、图片 %d 个，数量必须一致", audios, images))
		return
	}
	a.startTool("audio", map[string]any{"files": files}, "音频合成")
}

func (a *App) startSummarize() {
	files := a.ToolSum.Peek()
	if len(files) == 0 {
		a.toast("请先选择字幕或文本文件")
		return
	}
	a.startTool("summarize", map[string]any{"files": files}, "字幕总结")
}

func mediaIsAudio(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav", ".mp3", ".m4a", ".flac", ".aac", ".ogg", ".opus":
		return true
	}
	return false
}

func mediaIsImage(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".bmp":
		return true
	}
	return false
}

// ── top-level appearance actions ──

func (a *App) toggleTopTheme() {
	dark := false
	if a.ctx != nil {
		dark = a.ctx.Theme().Dark
	}
	if a.ThemeMode.Peek() == "dark" {
		dark = true
	}
	if dark {
		a.ThemeMode.Set("light")
	} else {
		a.ThemeMode.Set("dark")
	}
	a.savePrefs()
	if dark {
		a.toast("已切换到浅色外观")
	} else {
		a.toast("已切换到深色外观")
	}
}

func (a *App) setThemeMode(mode string) {
	a.ThemeMode.Set(mode)
	a.savePrefs()
}

func (a *App) setAccent(hex string) {
	a.Accent.Set(hex)
	a.savePrefs()
}

func (a *App) resetAppearance() {
	a.ThemeMode.Set("light")
	a.Accent.Set("#007aff")
	a.ReduceTransparency.Set(false)
	a.savePrefs()
	a.toast("外观已恢复默认")
}

// ── helpers ──

func baseName(path string) string {
	s := strings.TrimSpace(path)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if i := strings.LastIndex(strings.TrimRight(s, "/"), "/"); i >= 0 {
			if b := s[i+1:]; b != "" {
				if q := strings.IndexAny(b, "?#"); q >= 0 {
					b = b[:q]
				}
				if b != "" {
					return b
				}
			}
		}
	}
	return filepath.Base(s)
}

func dirName(path string) string {
	s := strings.TrimSpace(path)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") || (strings.HasPrefix(s, "BV") && !strings.ContainsAny(s, `/\`)) {
		return "远程链接"
	}
	d := filepath.Dir(s)
	if d == "." || d == s {
		return "—"
	}
	return strings.ReplaceAll(d, `\`, "/")
}

func typeFor(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav", ".m4a", ".flac", ".aac", ".ogg":
		return "audio"
	case ".srt", ".ass", ".vtt", ".txt":
		return "sub"
	default:
		return "video"
	}
}

func labelsOf(opts []Opt) []string {
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.Label)
	}
	return out
}

func valuesOf(opts []Opt) []string {
	out := make([]string, 0, len(opts))
	for _, o := range opts {
		out = append(out, o.Value)
	}
	return out
}
