// Package app is the backend the pages talk to: it holds the settings,
// the dictionary, the log, the queue of runs and the tool jobs, and it
// runs the pipeline.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/history"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/logging"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/pipeline"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/task"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/translate"
)

// FileFilter limits the files a file dialog shows.
type FileFilter struct {
	Name       string
	Extensions []string
}

// Desktop is what the app asks of the system: picking files, opening
// them and telling the user something happened.
type Desktop interface {
	OpenFiles(title string, filters []FileFilter, multiple bool) ([]string, error)
	OpenDir(title string) (string, error)
	Open(path string) error
	Reveal(path string) error
	Notify(title, body string)
}

// Service is the backend the pages use.
type Service struct {
	dataDir   string
	outputDir string
	appDir    string
	store    *config.Store
	log      *logging.Bus
	dict     *dict.Store
	resolver *tools.Resolver
	runner   tools.Runner
	desktop  Desktop
	history  *history.Log

	mu      sync.Mutex
	cfg     config.Config
	dictSet dict.Set

	queue *task.Queue

	toolMu      sync.Mutex
	toolJobs    []*ToolJob
	toolCancels map[string]context.CancelFunc
	toolSubs    map[int]func([]ToolJob)
	toolNextSub int
	toolSeq     int
}

// New returns the service of an app whose settings live in dataDir, whose
// runs write to outputDir (dataDir/output when empty) and whose programs
// are looked for in appDir.
func New(dataDir, outputDir, appDir string, desktop Desktop) (*Service, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("app: 创建数据目录失败：%w", err)
	}
	outputDir = strings.TrimSpace(outputDir)
	if outputDir == "" {
		outputDir = filepath.Join(dataDir, "output")
	}
	s := &Service{
		dataDir:     dataDir,
		outputDir:   outputDir,
		appDir:      appDir,
		store:       config.NewStore(dataDir),
		log:         logging.New(filepath.Join(dataDir, "logs", "asmrTransl.log"), 4000),
		dict:        dict.NewStore(filepath.Join(dataDir, "dict")),
		runner:      tools.ExecRunner{},
		desktop:     desktop,
		toolCancels: map[string]context.CancelFunc{},
		toolSubs:    map[int]func([]ToolJob){},
	}
	cfg, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	s.cfg = cfg
	s.log.SetVerbose(cfg.VerboseLog)
	if set, err := s.dict.Load(); err == nil {
		s.dictSet = set
	} else {
		s.log.Warnf("dict", "读取词典失败：%v", err)
	}
	s.resolver = tools.NewResolver(appDir, configuredTools(cfg)).WithModelDirs(modelDirsOf(cfg))
	hist, herr := history.Open(filepath.Join(dataDir, "history.json"), 500)
	if herr != nil {
		s.log.Warnf("history", "读取历史记录失败，改用空记录：%v", herr)
		hist, _ = history.Open("", 500)
	}
	s.history = hist
	s.queue = task.NewQueue(cfg.Concurrency, s.runTask)
	return s, nil
}

func configuredTools(cfg config.Config) map[tools.Kind]string {
	return map[tools.Kind]string{
		tools.FFmpeg:   cfg.Tools.FFmpeg,
		tools.FFprobe:  cfg.Tools.FFprobe,
		tools.YTDLP:    cfg.Tools.YTDLP,
		tools.ASR:      cfg.Tools.ASR,
		tools.Llama:    cfg.Tools.Llama,
		tools.Separate: cfg.Tools.Separate,
	}
}

// modelDirsOf maps the settings' model folders to the kinds of program
// that read them; ffmpeg and ffprobe share one folder.
func modelDirsOf(cfg config.Config) map[tools.Kind]string {
	return map[tools.Kind]string{
		tools.FFmpeg:   cfg.ModelDirs.FFmpeg,
		tools.FFprobe:  cfg.ModelDirs.FFmpeg,
		tools.ASR:      cfg.ModelDirs.ASR,
		tools.Llama:    cfg.ModelDirs.Llama,
		tools.Separate: cfg.ModelDirs.Separate,
	}
}

// DataDir is where the app keeps its settings, dictionary and logs.
func (s *Service) DataDir() string { return s.dataDir }

// AppDir is where the app looks for its programs and models.
func (s *Service) AppDir() string { return s.appDir }

// Log is the app's log.
func (s *Service) Log() *logging.Bus { return s.log }

// Queue is the queue of runs.
func (s *Service) Queue() *task.Queue { return s.queue }

// Desktop is the system the app talks to.
func (s *Service) Desktop() Desktop { return s.desktop }

// Config returns the settings as they are now.
func (s *Service) Config() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// SaveConfig stores the settings and applies what they change.
func (s *Service) SaveConfig(cfg config.Config) error {
	if err := s.store.Save(cfg); err != nil {
		return err
	}
	s.mu.Lock()
	s.cfg = cfg
	s.mu.Unlock()
	s.log.SetVerbose(cfg.VerboseLog)
	s.queue.SetConcurrency(cfg.Concurrency)
	s.resolver = s.resolver.WithConfigured(configuredTools(cfg)).WithModelDirs(modelDirsOf(cfg))
	s.log.Infof("config", "设置已保存")
	return nil
}

// Dict returns the dictionary as it is now.
func (s *Service) Dict() dict.Set {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dictSet
}

// SaveDict stores the dictionary.
func (s *Service) SaveDict(set dict.Set) error {
	if err := s.dict.Save(set); err != nil {
		return err
	}
	s.mu.Lock()
	s.dictSet = set
	s.mu.Unlock()
	s.log.Infof("dict", "词典已保存")
	return nil
}

// DictDir is the folder the dictionary files are in.
func (s *Service) DictDir() string { return s.dict.Dir() }

// Resolver finds the external programs.
func (s *Service) Resolver() *tools.Resolver { return s.resolver }

// ModelDir is the folder a kind of program and its models are read from:
// the model folder set in the settings, the app's own subfolder
// otherwise.
func (s *Service) ModelDir(kind tools.Kind) string { return s.resolver.Dir(kind) }

// ModelDirs returns the folders the four model kinds are read from, for
// the models page.
func (s *Service) ModelDirs() map[string]string {
	return map[string]string{
		"ffmpeg":   s.resolver.Dir(tools.FFmpeg),
		"crispasr": s.resolver.Dir(tools.ASR),
		"llama":    s.resolver.Dir(tools.Llama),
		"separate": s.resolver.Dir(tools.Separate),
	}
}

// History returns the runs that finished, oldest first.
func (s *Service) History() []history.Entry { return s.history.Entries() }

// SubscribeHistory calls fn with the whole record whenever a run
// finishes or the record is cleared, and returns the function that stops
// it.
func (s *Service) SubscribeHistory(fn func([]history.Entry)) func() { return s.history.Subscribe(fn) }

// ClearHistory drops every recorded run.
func (s *Service) ClearHistory() {
	s.history.Clear()
	s.log.Infof("history", "历史记录已清空")
}

// ToolStatus tells where a program was found, or why it was not.
type ToolStatus struct {
	Kind      tools.Kind
	Label     string
	Path      string
	Available bool
	Problem   string
}

// ToolStatuses returns the state of every program the app uses.
func (s *Service) ToolStatuses() []ToolStatus {
	kinds := []tools.Kind{tools.FFmpeg, tools.FFprobe, tools.YTDLP, tools.ASR, tools.Llama, tools.Separate}
	out := make([]ToolStatus, 0, len(kinds))
	for _, k := range kinds {
		st := ToolStatus{Kind: k, Label: k.Label()}
		if p, err := s.resolver.Find(k); err == nil {
			st.Path = p
			st.Available = true
		} else {
			st.Problem = err.Error()
		}
		out = append(out, st)
	}
	return out
}

func listFiles(dir string, match func(name string) bool) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if match(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

func isAligner(name string) bool {
	lower := strings.ToLower(name)
	return strings.Contains(lower, "aligner") || strings.Contains(lower, "alignment")
}

// ASRModels lists the speech models of the crispasr folder.
func (s *Service) ASRModels() []string {
	return listFiles(s.resolver.Dir(tools.ASR), func(name string) bool {
		return strings.EqualFold(filepath.Ext(name), ".gguf") && !isAligner(name)
	})
}

// ASRAligners lists the alignment models of the crispasr folder.
func (s *Service) ASRAligners() []string {
	return listFiles(s.resolver.Dir(tools.ASR), func(name string) bool {
		return strings.EqualFold(filepath.Ext(name), ".gguf") && isAligner(name)
	})
}

// systemFonts is read once: the fonts installed on the machine, the way
// the original page offered them for burned-in subtitles.
var (
	fontsOnce sync.Once
	fontsList []string
)

// Fonts lists the fonts installed on the machine by their file names.
func (s *Service) Fonts() []string {
	fontsOnce.Do(func() {
		dir := filepath.Join(os.Getenv("WINDIR"), "Fonts")
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			switch strings.ToLower(filepath.Ext(name)) {
			case ".ttf", ".ttc", ".otf":
				fontsList = append(fontsList, strings.TrimSuffix(name, filepath.Ext(name)))
			}
		}
		// The font folder lists names without regard to case; sort the same
		// way so the order matches what the original page showed.
		sort.SliceStable(fontsList, func(i, j int) bool { return fontNameLess(fontsList[i], fontsList[j]) })
	})
	return fontsList
}

// fontNameLess orders font names the way the font folder lists them:
// without regard to case, by character value, and a name that continues
// with a hyphen before the shorter name it extends.
func fontNameLess(a, b string) bool {
	ua, ub := strings.ToUpper(a), strings.ToUpper(b)
	n := len(ua)
	if len(ub) < n {
		n = len(ub)
	}
	for i := 0; i < n; i++ {
		if ua[i] != ub[i] {
			return ua[i] < ub[i]
		}
	}
	if len(ua) == len(ub) {
		return a < b
	}
	longer := ua
	if len(ub) > len(ua) {
		longer = ub
	}
	if longer[n] == '-' {
		return len(ua) > len(ub)
	}
	return len(ua) < len(ub)
}

// ASRBackends lists the backends the speech program offers, or the ones
// the app knows of when the program is not there.
func (s *Service) ASRBackends() []string {
	fallback := []string{"whisper", "parakeet", "canary", "cohere", "qwen3", "qwen3-1.7b", "mega-asr", "voxtral", "voxtral4b", "granite"}
	executable, err := s.resolver.Find(tools.ASR)
	if err != nil {
		return fallback
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	var out strings.Builder
	err = s.runner.Run(ctx, executable, []string{"--list-backends-json"}, "", func(line string) {
		out.WriteString(line)
	})
	if err != nil {
		return fallback
	}
	var payload struct {
		Backends []struct {
			Name string   `json:"name"`
			Caps []string `json:"caps"`
		} `json:"backends"`
	}
	if err := json.Unmarshal([]byte(out.String()), &payload); err != nil {
		return fallback
	}
	asrCaps := map[string]bool{
		"timestamps-native": true, "timestamps-ctc": true, "word-timestamps": true,
		"token-confidence": true, "language-detect": true, "diarize": true,
	}
	var names []string
	seen := map[string]bool{}
	for _, b := range payload.Backends {
		name := strings.TrimSpace(b.Name)
		if name == "" || seen[name] {
			continue
		}
		keep := false
		for _, c := range b.Caps {
			if asrCaps[c] {
				keep = true
				break
			}
		}
		if !keep {
			continue
		}
		seen[name] = true
		names = append(names, name)
	}
	if len(names) == 0 {
		return fallback
	}
	return names
}

// LlamaModels lists the translation models of the llama folder.
func (s *Service) LlamaModels() []string {
	return listFiles(s.resolver.Dir(tools.Llama), func(name string) bool {
		return strings.EqualFold(filepath.Ext(name), ".gguf")
	})
}

// SeparateModels lists the separation models of the separate folder.
func (s *Service) SeparateModels() []string {
	return listFiles(s.resolver.Dir(tools.Separate), func(name string) bool {
		return strings.EqualFold(filepath.Ext(name), ".onnx")
	})
}

// Enqueue puts inputs in the queue of runs.
func (s *Service) Enqueue(inputs []string) {
	for _, in := range inputs {
		if strings.TrimSpace(in) == "" {
			continue
		}
		t := s.queue.Add(in)
		s.log.Infof("queue", "加入队列：%s", t.Title)
	}
}

// runTask runs one queued input through the pipeline.
func (s *Service) runTask(ctx context.Context, t task.Task, report func(stage string, fraction float64, message string)) ([]string, error) {
	cfg := s.Config()
	set := s.Dict()
	outputDir := cfg.OutputDir
	if cfg.UseInputDir && !pipeline.IsRemote(t.Input) {
		if dir := filepath.Dir(t.Input); dir != "" {
			outputDir = dir
		}
	}
	if outputDir == "" {
		outputDir = s.outputDir
	}
	workDir := filepath.Join(s.dataDir, "cache", t.ID)
	source := "queue"
	result, err := pipeline.Run(ctx, pipeline.Request{
		Config:    cfg,
		Dict:      set,
		Input:     t.Input,
		OutputDir: outputDir,
		WorkDir:   workDir,
		Resolver:  s.resolver,
		Runner:    s.runner,
		Log: func(level logging.Level, format string, args ...any) {
			s.log.Log(level, source, format, args...)
		},
		Progress: func(stage pipeline.Stage, fraction float64, message string) {
			report(string(stage), fraction, message)
		},
	})
	if err != nil {
		s.log.Errorf("queue", "%s 失败：%v", t.Title, err)
		s.recordRun(history.Entry{
			Kind: "task", Title: t.Title, Input: t.Input,
			Mode: cfg.ProcessMode, Source: cfg.ASRLanguage, Target: cfg.TargetLanguage,
			Content: cfg.OutputContent, Format: cfg.SubtitleFormat,
			StartedAt: t.StartedAt, FinishedAt: time.Now(), State: stateOf(ctx, err), Error: err.Error(),
		})
		return nil, err
	}
	s.log.Infof("queue", "%s 完成，输出 %d 个文件", t.Title, len(result.Outputs))
	s.recordRun(history.Entry{
		Kind: "task", Title: t.Title, Input: t.Input, Outputs: result.Outputs,
		Mode: cfg.ProcessMode, Source: cfg.ASRLanguage, Target: cfg.TargetLanguage,
		Content: cfg.OutputContent, Format: cfg.SubtitleFormat,
		StartedAt: t.StartedAt, FinishedAt: time.Now(), State: stateOf(ctx, nil),
	})
	return result.Outputs, nil
}

// stateOf names how a run ended: canceled when its context was stopped,
// done when it passed, failed otherwise.
func stateOf(ctx context.Context, err error) string {
	switch {
	case err == nil:
		return "done"
	case ctx.Err() != nil:
		return "canceled"
	default:
		return "failed"
	}
}

// recordRun adds a finished run to the history the board shows.
func (s *Service) recordRun(e history.Entry) {
	if s.history == nil {
		return
	}
	if e.FinishedAt.Before(e.StartedAt) {
		e.FinishedAt = e.StartedAt
	}
	s.history.Add(e)
}

// TestTranslate sends one line to the translation model and returns what
// came back.
func (s *Service) TestTranslate(ctx context.Context) (string, error) {
	cfg := s.Config()
	options := translate.Options{
		SourceLanguage: cfg.ASRLanguage,
		TargetLanguage: cfg.TargetLanguage,
		BatchSize:      1,
		Temperature:    cfg.Temperature,
		Dict:           s.Dict(),
	}
	sample := "こんにちは、世界。"
	if cfg.TranslatorMode == "local" {
		executable, err := s.resolver.Find(tools.Llama)
		if err != nil {
			return "", err
		}
		model := cfg.LocalModel
		if model == "" {
			return "", fmt.Errorf("app: 未选择本地翻译模型")
		}
		if !filepath.IsAbs(model) {
			model = filepath.Join(s.resolver.Dir(tools.Llama), model)
		}
		server, err := translate.StartServer(ctx, translate.ServerOptions{
			Executable: executable,
			ModelPath:  model,
			Template:   cfg.LlamaArgs,
			GPULayers:  cfg.GPULayers,
			Dir:        s.appDir,
			Log: func(line string) {
				s.log.Debugf("llama-server", "%s", line)
			},
		})
		if err != nil {
			return "", err
		}
		defer server.Stop()
		if err := server.WaitReady(ctx, 3*time.Minute); err != nil {
			return "", err
		}
		client := translate.NewClient(server.BaseURL(), "", "local", "")
		return translate.TranslateText(ctx, client, sample, options)
	}
	client := translate.NewClient(cfg.APIBaseURL, cfg.APIKey, cfg.APIModel, cfg.Proxy)
	return translate.TranslateText(ctx, client, sample, options)
}

// OpenPath opens a file or folder with the system's default program.
func (s *Service) OpenPath(path string) error {
	if s.desktop == nil {
		return fmt.Errorf("app: 没有可用的桌面环境")
	}
	return s.desktop.Open(path)
}

// RevealPath shows a file or folder in the file manager.
func (s *Service) RevealPath(path string) error {
	if s.desktop == nil {
		return fmt.Errorf("app: 没有可用的桌面环境")
	}
	return s.desktop.Reveal(path)
}

// PickFiles asks the user for files.
func (s *Service) PickFiles(title string, filters []FileFilter, multiple bool) ([]string, error) {
	if s.desktop == nil {
		return nil, fmt.Errorf("app: 没有可用的桌面环境")
	}
	return s.desktop.OpenFiles(title, filters, multiple)
}

// PickDir asks the user for a folder.
func (s *Service) PickDir(title string) (string, error) {
	if s.desktop == nil {
		return "", fmt.Errorf("app: 没有可用的桌面环境")
	}
	return s.desktop.OpenDir(title)
}

// Notify tells the user something happened.
func (s *Service) Notify(title, body string) {
	if s.desktop != nil {
		s.desktop.Notify(title, body)
	}
}

// OutputDir returns the folder runs write to, falling back to the app's
// own output folder.
func (s *Service) OutputDir() string {
	if dir := strings.TrimSpace(s.Config().OutputDir); dir != "" {
		return dir
	}
	return s.outputDir
}

// Close ends the app's background work.
func (s *Service) Close() error {
	s.queue.CancelAll()
	s.CancelTools()
	return s.log.Close()
}

// CuesOf reads a subtitle file for a preview.
func (s *Service) CuesOf(path string) ([]subtitle.Cue, error) { return subtitle.ReadFile(path) }
