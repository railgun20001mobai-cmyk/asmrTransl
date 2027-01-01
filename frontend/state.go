// Package frontend holds the pages of the app, built from CrychicUI
// components.
package frontend

import (
	"fmt"
	"strings"

	"github.com/ELY-Open-Source/CrychicUI/data"
	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/logging"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

// pick pairs what the user sees with what the settings hold.
type pick struct {
	Label string
	Value string
}

func labelsOf(cs []pick) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Label)
	}
	return out
}

func valueOf(cs []pick, label string) string {
	for _, c := range cs {
		if c.Label == label {
			return c.Value
		}
	}
	if len(cs) > 0 {
		return cs[0].Value
	}
	return ""
}

func labelOf(cs []pick, value string) string {
	for _, c := range cs {
		if c.Value == value {
			return c.Label
		}
	}
	if len(cs) > 0 {
		return cs[0].Label
	}
	return ""
}

// The fixed choices of the pages.
var (
	modes           = []pick{{"听写 + 翻译", "both"}, {"仅听写", "transcribe"}, {"仅翻译", "translate"}}
	asrLanguages    = []pick{{"日语 ja", "ja"}, {"英语 en", "en"}, {"韩语 ko", "ko"}, {"俄语 ru", "ru"}, {"法语 fr", "fr"}, {"中文 zh", "zh"}}
	targetLanguages = []pick{{"简体中文 zh-CN", "zh-CN"}, {"繁體中文 zh-TW", "zh-TW"}, {"英语 en", "en"}, {"日语 ja", "ja"}, {"韩语 ko", "ko"}}
	contents        = []pick{{"原文", "original"}, {"译文", "translated"}, {"双语", "bilingual"}}
	formats         = []pick{{"SRT", "srt"}, {"LRC", "lrc"}}
	asrModes        = []pick{{"本地模型", "local"}, {"在线接口", "online"}}
	translatorModes = []pick{{"在线接口", "online"}, {"本地模型", "local"}}
	themes          = []pick{{"跟随系统", "system"}, {"浅色", "light"}, {"深色", "dark"}}
	logFilters      = []pick{{"全部", "ALL"}, {"信息及以上", "INFO"}, {"警告及以上", "WARNING"}, {"仅错误", "ERROR"}}
	subtitleTypes   = []pick{{"硬字幕", "hard"}, {"软字幕", "soft"}}
	toolTabs        = []pick{{"人声分离", "separate"}, {"视频切片", "clip"}, {"字幕合成", "synth"}, {"音频合成", "audio"}, {"字幕总结", "summarize"}}
	dictTabs        = []pick{{"术语表", "glossary"}, {"翻译前替换", "pre"}, {"翻译后校正", "post"}, {"提示词", "prompt"}}
	historyStates   = []pick{{"全部", "all"}, {"已完成", "done"}, {"失败", "failed"}, {"已取消", "canceled"}}
	historyKinds    = []pick{{"全部类型", "all"}, {"队列任务", "task"}, {"人声分离", "separate"}, {"视频切片", "clip"}, {"字幕合成", "synth"}, {"音频合成", "audio"}, {"字幕总结", "summarize"}}
)

// Pages of the app, in the order the navigation shows them.
var pages = []string{"工作台", "历史看板", "任务队列", "词典", "模型", "工具", "日志", "设置", "关于"}

// State is what the pages show and edit. It is made once and shared by
// every window.
type State struct {
	svc *app.Service
	cfg config.Config

	// Navigation.
	Page        *ui.Signal[string]
	SidebarOpen *ui.Signal[bool]
	ConsoleOpen *ui.Signal[bool]

	// ctx is the window's context, taken as the view is made, for
	// changing signals from other goroutines.
	ctx *ui.Context

	// Workbench.
	Inputs            *ui.Signal[[]string]
	Mode              *ui.Signal[string]
	ASRLanguage       *ui.Signal[string]
	SentenceLength    *ui.Signal[float64]
	TargetLanguage    *ui.Signal[string]
	OutputContent     *ui.Signal[string]
	SubtitleFormat    *ui.Signal[string]
	UseInputDir       *ui.Signal[bool]
	CleanIntermediate *ui.Signal[bool]
	SeparateInRun     *ui.Signal[bool]
	AdvancedOpen      *ui.Signal[bool]
	LinkDraft         *ui.Signal[string]
	LinkOpen          *ui.Signal[bool]

	// Models and translation.
	ASRMode        *ui.Signal[string]
	ASRModel       *ui.Signal[string]
	ASRAligner     *ui.Signal[string]
	ASRBackend     *ui.Signal[string]
	ASRArgs        *ui.Signal[string]
	ASRONlineModel *ui.Signal[string]
	TranslatorMode *ui.Signal[string]
	APIBaseURL     *ui.Signal[string]
	APIKey         *ui.Signal[string]
	APIModel       *ui.Signal[string]
	LocalModel     *ui.Signal[string]
	LlamaArgs      *ui.Signal[string]
	GPULayers      *ui.Signal[float64]
	BatchSize      *ui.Signal[float64]
	Temperature    *ui.Signal[float64]
	Proxy          *ui.Signal[string]
	SeparateModel  *ui.Signal[string]
	SeparateArgs   *ui.Signal[string]

	// Settings.
	OutputDir       *ui.Signal[string]
	Concurrency     *ui.Signal[float64]
	Theme           *ui.Signal[string]
	VerboseLog      *ui.Signal[bool]
	LogFilter       *ui.Signal[string]
	SummarizePrompt *ui.Signal[string]
	PathsOpen       *ui.Signal[bool]
	ToolPaths       map[tools.Kind]*ui.Signal[string]

	// Dictionary.
	DictTab  *ui.Signal[string]
	Glossary *ui.Signal[[]input.KeyValueRow]
	Pre      *ui.Signal[[]input.KeyValueRow]
	Post     *ui.Signal[[]input.KeyValueRow]
	Prompt   *ui.Signal[string]

	// What the backend reports.
	Tasks         *ui.Signal[[]task.Task]
	ToolJobs      *ui.Signal[[]app.ToolJob]
	Logs          *ui.Signal[[]data.LogLine]
	ASRModels     *ui.Signal[[]string]
	ASRAligners   *ui.Signal[[]string]
	ASRBackends   *ui.Signal[[]string]
	LlamaModels   *ui.Signal[[]string]
	SeparateModels *ui.Signal[[]string]
	ToolStatuses  *ui.Signal[[]app.ToolStatus]

	// Tools page.
	ToolTab       *ui.Signal[string]
	ToolInputs    *ui.Signal[[]string]
	ToolSubtitles *ui.Signal[[]string]
	ClipStart     *ui.Signal[string]
	ClipEnd       *ui.Signal[string]
	SubtitleType  *ui.Signal[string]
	Font          *ui.Signal[string]
	ToolPrompt    *ui.Signal[string]

	// History board.
	History      *ui.Signal[[]history.Entry]
	HistoryState *ui.Signal[string]
	HistoryKind  *ui.Signal[string]
	HistoryQuery *ui.Signal[string]

	// Status.
	Status     *ui.Signal[string]
	TestResult *ui.Signal[string]
	Testing    *ui.Signal[bool]
}

// NewState returns the state of an app, filled from its settings.
func NewState(svc *app.Service) *State {
	cfg := svc.Config()
	st := &State{
		svc: svc,
		cfg: cfg,

		Page:        ui.NewSignal(pages[0]),
		SidebarOpen: ui.NewSignal(true),
		ConsoleOpen: ui.NewSignal(false),

		Inputs:            ui.NewSignalFunc([]string(nil), nil),
		Mode:              ui.NewSignal(labelOf(modes, cfg.ProcessMode)),
		ASRLanguage:       ui.NewSignal(labelOf(asrLanguages, cfg.ASRLanguage)),
		SentenceLength:    ui.NewSignal(float64(cfg.ASRSentenceLength)),
		TargetLanguage:    ui.NewSignal(labelOf(targetLanguages, cfg.TargetLanguage)),
		OutputContent:     ui.NewSignal(labelOf(contents, cfg.OutputContent)),
		SubtitleFormat:    ui.NewSignal(labelOf(formats, cfg.SubtitleFormat)),
		UseInputDir:       ui.NewSignal(cfg.UseInputDir),
		CleanIntermediate: ui.NewSignal(cfg.CleanIntermediate),
		SeparateInRun:     ui.NewSignal(cfg.SeparateInPipeline),
		AdvancedOpen:      ui.NewSignal(false),
		LinkDraft:         ui.NewSignal(""),
		LinkOpen:          ui.NewSignal(false),

		ASRMode:        ui.NewSignal(labelOf(asrModes, cfg.ASRMode)),
		ASRModel:       ui.NewSignal(cfg.ASRModel),
		ASRAligner:     ui.NewSignal(cfg.ASRAligner),
		ASRBackend:     ui.NewSignal(cfg.ASRBackend),
		ASRArgs:        ui.NewSignal(cfg.ASRArgs),
		ASRONlineModel: ui.NewSignal(cfg.ASRONlineModel),
		TranslatorMode: ui.NewSignal(labelOf(translatorModes, cfg.TranslatorMode)),
		APIBaseURL:     ui.NewSignal(cfg.APIBaseURL),
		APIKey:         ui.NewSignal(cfg.APIKey),
		APIModel:       ui.NewSignal(cfg.APIModel),
		LocalModel:     ui.NewSignal(cfg.LocalModel),
		LlamaArgs:      ui.NewSignal(cfg.LlamaArgs),
		GPULayers:      ui.NewSignal(float64(cfg.GPULayers)),
		BatchSize:      ui.NewSignal(float64(cfg.BatchSize)),
		Temperature:    ui.NewSignal(cfg.Temperature),
		Proxy:          ui.NewSignal(cfg.Proxy),
		SeparateModel:  ui.NewSignal(cfg.SeparateModel),
		SeparateArgs:   ui.NewSignal(cfg.SeparateArgs),

		OutputDir:       ui.NewSignal(cfg.OutputDir),
		Concurrency:     ui.NewSignal(float64(cfg.Concurrency)),
		Theme:           ui.NewSignal(labelOf(themes, cfg.Theme)),
		VerboseLog:      ui.NewSignal(cfg.VerboseLog),
		LogFilter:       ui.NewSignal(labelOf(logFilters, cfg.LogFilter)),
		SummarizePrompt: ui.NewSignal(cfg.SummarizePrompt),
		PathsOpen:       ui.NewSignal(false),
		ToolPaths:       map[tools.Kind]*ui.Signal[string]{},

		DictTab:  ui.NewSignal(dictTabs[0].Label),
		Glossary: ui.NewSignalFunc([]input.KeyValueRow(nil), nil),
		Pre:      ui.NewSignalFunc([]input.KeyValueRow(nil), nil),
		Post:     ui.NewSignalFunc([]input.KeyValueRow(nil), nil),
		Prompt:   ui.NewSignal(""),

		Tasks:          ui.NewSignalFunc([]task.Task(nil), nil),
		ToolJobs:       ui.NewSignalFunc([]app.ToolJob(nil), nil),
		Logs:           ui.NewSignalFunc([]data.LogLine(nil), nil),
		ASRModels:      ui.NewSignalFunc([]string(nil), nil),
		ASRAligners:    ui.NewSignalFunc([]string(nil), nil),
		ASRBackends:    ui.NewSignalFunc([]string(nil), nil),
		LlamaModels:    ui.NewSignalFunc([]string(nil), nil),
		SeparateModels: ui.NewSignalFunc([]string(nil), nil),
		ToolStatuses:   ui.NewSignalFunc([]app.ToolStatus(nil), nil),

		ToolTab:       ui.NewSignal(toolTabs[0].Label),
		ToolInputs:    ui.NewSignalFunc([]string(nil), nil),
		ToolSubtitles: ui.NewSignalFunc([]string(nil), nil),
		ClipStart:     ui.NewSignal("00:00:00.000"),
		ClipEnd:       ui.NewSignal("00:01:00.000"),
		SubtitleType:  ui.NewSignal(subtitleTypes[0].Label),
		Font:          ui.NewSignal(""),
		ToolPrompt:    ui.NewSignal(""),

		History:      ui.NewSignalFunc(svc.History(), nil),
		HistoryState: ui.NewSignal(historyStates[0].Label),
		HistoryKind:  ui.NewSignal(historyKinds[0].Label),
		HistoryQuery: ui.NewSignal(""),

		Status:     ui.NewSignal("准备就绪"),
		TestResult: ui.NewSignal(""),
		Testing:    ui.NewSignal(false),
	}
	for _, k := range []tools.Kind{tools.FFmpeg, tools.FFprobe, tools.YTDLP, tools.ASR, tools.Llama, tools.Separate} {
		st.ToolPaths[k] = ui.NewSignal(toolPathOf(cfg, k))
	}
	st.fillDict(svc.Dict())
	return st
}

func toolPathOf(cfg config.Config, k tools.Kind) string {
	switch k {
	case tools.FFmpeg:
		return cfg.Tools.FFmpeg
	case tools.FFprobe:
		return cfg.Tools.FFprobe
	case tools.YTDLP:
		return cfg.Tools.YTDLP
	case tools.ASR:
		return cfg.Tools.ASR
	case tools.Llama:
		return cfg.Tools.Llama
	case tools.Separate:
		return cfg.Tools.Separate
	default:
		return ""
	}
}

func rowsOf(rules []dict.Rule) []input.KeyValueRow {
	out := make([]input.KeyValueRow, 0, len(rules))
	for _, r := range rules {
		out = append(out, input.KeyValueRow{Key: r.From, Value: r.To})
	}
	return out
}

func rulesOf(rows []input.KeyValueRow) []dict.Rule {
	out := make([]dict.Rule, 0, len(rows))
	for _, r := range rows {
		if strings.TrimSpace(r.Key) == "" {
			continue
		}
		out = append(out, dict.Rule{From: strings.TrimSpace(r.Key), To: strings.TrimSpace(r.Value)})
	}
	return out
}

func (st *State) fillDict(set dict.Set) {
	st.Glossary.Set(rowsOf(set.Glossary))
	st.Pre.Set(rowsOf(set.Pre))
	st.Post.Set(rowsOf(set.Post))
	st.Prompt.Set(set.Prompt)
}

// Service is the backend the pages talk to.
func (st *State) Service() *app.Service { return st.svc }

// Collect reads the pages' values back into settings.
func (st *State) Collect() config.Config {
	cfg := st.cfg
	cfg.ProcessMode = valueOf(modes, st.Mode.Peek())
	cfg.ASRLanguage = valueOf(asrLanguages, st.ASRLanguage.Peek())
	cfg.ASRSentenceLength = int(st.SentenceLength.Peek())
	cfg.TargetLanguage = valueOf(targetLanguages, st.TargetLanguage.Peek())
	cfg.OutputContent = valueOf(contents, st.OutputContent.Peek())
	cfg.SubtitleFormat = valueOf(formats, st.SubtitleFormat.Peek())
	cfg.UseInputDir = st.UseInputDir.Peek()
	cfg.CleanIntermediate = st.CleanIntermediate.Peek()
	cfg.SeparateInPipeline = st.SeparateInRun.Peek()

	cfg.ASRMode = valueOf(asrModes, st.ASRMode.Peek())
	cfg.ASRModel = st.ASRModel.Peek()
	cfg.ASRAligner = st.ASRAligner.Peek()
	cfg.ASRBackend = st.ASRBackend.Peek()
	cfg.ASRArgs = st.ASRArgs.Peek()
	cfg.ASRONlineModel = st.ASRONlineModel.Peek()
	cfg.TranslatorMode = valueOf(translatorModes, st.TranslatorMode.Peek())
	cfg.APIBaseURL = st.APIBaseURL.Peek()
	cfg.APIKey = st.APIKey.Peek()
	cfg.APIModel = st.APIModel.Peek()
	cfg.LocalModel = st.LocalModel.Peek()
	cfg.LlamaArgs = st.LlamaArgs.Peek()
	cfg.GPULayers = int(st.GPULayers.Peek())
	cfg.BatchSize = int(st.BatchSize.Peek())
	cfg.Temperature = st.Temperature.Peek()
	cfg.Proxy = st.Proxy.Peek()
	cfg.SeparateModel = st.SeparateModel.Peek()
	cfg.SeparateArgs = st.SeparateArgs.Peek()

	cfg.OutputDir = st.OutputDir.Peek()
	cfg.Concurrency = int(st.Concurrency.Peek())
	cfg.Theme = valueOf(themes, st.Theme.Peek())
	cfg.VerboseLog = st.VerboseLog.Peek()
	cfg.LogFilter = valueOf(logFilters, st.LogFilter.Peek())
	cfg.SummarizePrompt = st.SummarizePrompt.Peek()

	cfg.Tools = config.Tools{
		FFmpeg:   st.ToolPaths[tools.FFmpeg].Peek(),
		FFprobe:  st.ToolPaths[tools.FFprobe].Peek(),
		YTDLP:    st.ToolPaths[tools.YTDLP].Peek(),
		ASR:      st.ToolPaths[tools.ASR].Peek(),
		Llama:    st.ToolPaths[tools.Llama].Peek(),
		Separate: st.ToolPaths[tools.Separate].Peek(),
	}
	cfg.Normalize()
	return cfg
}

// Save writes the pages' values to the settings.
func (st *State) Save() error {
	cfg := st.Collect()
	if err := st.svc.SaveConfig(cfg); err != nil {
		st.Status.Set("保存设置失败：" + err.Error())
		return err
	}
	st.cfg = cfg
	st.Status.Set("设置已保存")
	return nil
}

// SettingsFingerprint reads every setting the pages edit, so that a
// watch on it runs whenever one of them changes.
func (st *State) SettingsFingerprint() string {
	return fmt.Sprint(
		st.Mode.Get(), st.ASRLanguage.Get(), st.SentenceLength.Get(), st.TargetLanguage.Get(),
		st.OutputContent.Get(), st.SubtitleFormat.Get(), st.UseInputDir.Get(), st.CleanIntermediate.Get(),
		st.SeparateInRun.Get(), st.ASRMode.Get(), st.ASRModel.Get(), st.ASRAligner.Get(),
		st.ASRBackend.Get(), st.ASRArgs.Get(), st.ASRONlineModel.Get(), st.TranslatorMode.Get(),
		st.APIBaseURL.Get(), st.APIKey.Get(), st.APIModel.Get(), st.LocalModel.Get(),
		st.LlamaArgs.Get(), st.GPULayers.Get(), st.BatchSize.Get(), st.Temperature.Get(),
		st.Proxy.Get(), st.SeparateModel.Get(), st.SeparateArgs.Get(), st.OutputDir.Get(),
		st.Concurrency.Get(), st.Theme.Get(), st.VerboseLog.Get(), st.LogFilter.Get(),
		st.SummarizePrompt.Get(), st.ToolPaths[tools.FFmpeg].Get(), st.ToolPaths[tools.FFprobe].Get(),
		st.ToolPaths[tools.YTDLP].Get(), st.ToolPaths[tools.ASR].Get(), st.ToolPaths[tools.Llama].Get(),
		st.ToolPaths[tools.Separate].Get(),
	)
}

// DictSet reads the dictionary pages' values.
func (st *State) DictSet() dict.Set {
	return dict.Set{
		Glossary: rulesOf(st.Glossary.Peek()),
		Pre:      rulesOf(st.Pre.Peek()),
		Post:     rulesOf(st.Post.Peek()),
		Prompt:   strings.TrimSpace(st.Prompt.Peek()),
	}
}

// SaveDict writes the dictionary pages' values.
func (st *State) SaveDict() error {
	if err := st.svc.SaveDict(st.DictSet()); err != nil {
		st.Status.Set("保存词典失败：" + err.Error())
		return err
	}
	st.Status.Set("词典已保存")
	return nil
}

// keepSelection makes a selection one of the items, so that a pick
// control always has a valid value. It runs in a handler.
func keepSelection(items []string, selected *ui.Signal[string]) {
	if len(items) == 0 {
		return
	}
	for _, it := range items {
		if it == selected.Peek() {
			return
		}
	}
	selected.Set(items[0])
}

// RefreshModels reads the models and programs the app can find.
func (st *State) RefreshModels() {
	asrModels := st.svc.ASRModels()
	st.ASRModels.Set(asrModels)
	keepSelection(asrModels, st.ASRModel)
	aligners := st.svc.ASRAligners()
	st.ASRAligners.Set(aligners)
	keepSelection(aligners, st.ASRAligner)
	backends := st.svc.ASRBackends()
	st.ASRBackends.Set(backends)
	keepSelection(backends, st.ASRBackend)
	llama := st.svc.LlamaModels()
	st.LlamaModels.Set(llama)
	keepSelection(llama, st.LocalModel)
	separate := st.svc.SeparateModels()
	st.SeparateModels.Set(separate)
	keepSelection(separate, st.SeparateModel)
	st.ToolStatuses.Set(st.svc.ToolStatuses())
}

// RefreshLogs loads the lines the log already holds.
func (st *State) RefreshLogs() {
	entries := st.svc.Log().Entries()
	lines := make([]data.LogLine, 0, len(entries))
	for _, e := range entries {
		lines = append(lines, logLineOf(e))
	}
	st.Logs.Set(lines)
}

func logLineOf(e logging.Entry) data.LogLine {
	level := data.LevelInfo
	switch e.Level {
	case logging.LevelDebug:
		level = data.LevelDebug
	case logging.LevelWarn:
		level = data.LevelWarn
	case logging.LevelError:
		level = data.LevelError
	}
	text := e.Text
	if e.Source != "" {
		text = e.Source + "：" + e.Text
	}
	return data.LogLine{
		ID:    e.ID,
		Level: level,
		Time:  e.Time.Format("15:04:05"),
		Text:  text,
	}
}

// AppendLog adds one line the backend logged.
func (st *State) AppendLog(e logging.Entry) {
	line := logLineOf(e)
	st.Logs.Update(func(lines []data.LogLine) []data.LogLine {
		out := append(lines, line)
		if len(out) > 4000 {
			out = out[len(out)-4000:]
		}
		return out
	})
}

// OnMain runs fn on the window's thread, the way a goroutine changes
// signals.
func (st *State) OnMain(fn func()) {
	if st.ctx == nil {
		return
	}
	st.ctx.Post(fn)
}

// Attach wires the backend's events to the pages. It runs as the window's
// view is made.
func (st *State) Attach(c *ui.Context) {
	st.ctx = c
	offQueue := st.svc.Queue().Subscribe(func(tasks []task.Task) {
		c.Post(func() { st.Tasks.Set(tasks) })
	})
	offTools := st.svc.SubscribeTools(func(jobs []app.ToolJob) {
		c.Post(func() { st.ToolJobs.Set(jobs) })
	})
	offLog := st.svc.Log().Subscribe(func(e logging.Entry) {
		c.Post(func() { st.AppendLog(e) })
	})
	offHistory := st.svc.SubscribeHistory(func(entries []history.Entry) {
		c.Post(func() { st.History.Set(entries) })
	})
	ui.OnCleanup(func() {
		offQueue()
		offTools()
		offLog()
		offHistory()
	})
	c.Post(func() {
		st.RefreshModels()
		st.RefreshLogs()
		st.Status.Set("准备就绪")
	})
}

// ApplyTheme makes the window show the chosen appearance.
func (st *State) ApplyTheme(c *ui.Context) {
	switch valueOf(themes, st.Theme.Peek()) {
	case "light":
		c.SetTheme(ui.LightTheme())
	case "dark":
		c.SetTheme(ui.DarkTheme())
	default:
		c.SetTheme(nil)
	}
}

// Counts returns how many tasks there are in all, and how many run, are
// done and wait.
func (st *State) Counts() (all, running, done, waiting int) {
	for _, t := range st.Tasks.Get() {
		all++
		switch t.State {
		case task.Running:
			running++
		case task.Done:
			done++
		case task.Waiting:
			waiting++
		}
	}
	return
}

// Describe writes a short line about what the app is doing.
func (st *State) Describe() string {
	all, running, done, waiting := st.Counts()
	if running == 0 && waiting == 0 {
		if all == 0 {
			return "准备就绪 · 尚未开始处理"
		}
		return fmt.Sprintf("已完成 %d 个任务", done)
	}
	return fmt.Sprintf("进行中 %d · 等待 %d · 已完成 %d", running, waiting, done)
}
