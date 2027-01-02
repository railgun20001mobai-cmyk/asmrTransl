package frontend

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/bridge"
)

type testDesktop struct{}

func (testDesktop) OpenFiles(title string, filters []app.FileFilter, multiple bool) ([]string, error) {
	return nil, nil
}
func (testDesktop) OpenDir(title string) (string, error) { return "", nil }
func (testDesktop) Open(path string) error               { return nil }
func (testDesktop) Reveal(path string) error             { return nil }
func (testDesktop) Notify(title, body string)            {}

func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), testDesktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	cfg := svc.Config()
	cfg.ModelDirs.FFmpeg = filepath.Join(dir, "app", "ffmpeg")
	cfg.ModelDirs.ASR = filepath.Join(dir, "app", "crispasr")
	cfg.ModelDirs.Llama = filepath.Join(dir, "app", "llama")
	cfg.ModelDirs.Separate = filepath.Join(dir, "app", "separate")
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	br := bridge.New(svc)
	return NewApp(br, filepath.Join(dir, "data"))
}

func TestPagesRender(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	for _, page := range pageOrder {
		a.Page.Set(page)
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText(navNames[page]) {
			t.Errorf("page %s does not show %q", page, navNames[page])
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Logf("untracked reads: %v", u)
	}
}

func TestScreenshots(t *testing.T) {
	dir := os.Getenv("ASMR_SHOTS")
	if dir == "" {
		t.Skip("set ASMR_SHOTS to a folder to render the pages")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 920)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	writeShot := func(name string) {
		img := tt.Image()
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	for _, page := range pageOrder {
		a.Page.Set(page)
		tt.Advance(500 * time.Millisecond)
		writeShot("page-" + page)
	}
	for i := 0; i < 5; i++ {
		a.Page.Set("settings")
		a.SettingsTab.Set(i)
		tt.Advance(400 * time.Millisecond)
		writeShot("settings-" + string(rune('0'+i)))
	}
	a.TranslatorMode.Set("online")
	a.OnlineTranslator.Set("Deepseek")
	a.SettingsTab.Set(3)
	a.Page.Set("settings")
	tt.Advance(400 * time.Millisecond)
	writeShot("settings-online-deepseek")
	for i := 0; i < 5; i++ {
		a.Page.Set("tools")
		a.ToolTab.Set(i)
		tt.Advance(400 * time.Millisecond)
		writeShot("tools-" + string(rune('0'+i)))
	}
	a.Page.Set("workbench")
	a.ConsoleOpen.Set(true)
	tt.Advance(500 * time.Millisecond)
	writeShot("workbench-console")
	a.ConsoleOpen.Set(false)
	a.setThemeMode("dark")
	tt.Advance(500 * time.Millisecond)
	writeShot("dark-workbench")
	a.setThemeMode("light")

	// Sample queue and logs for visual checks.
	a.Page.Set("workbench")
	a.addPaths([]string{`C:/videos/asmr_ep01.mp4`, `C:/videos/asmr_ep02.mp4`, `C:/subs/asmr_ep03.srt`})
	q := append([]QueueFile(nil), a.Queue.Peek()...)
	q[0].Status, q[0].Progress, q[0].Stage = "done", 100, 4
	q[1].Status, q[1].Progress, q[1].Stage = "running", 64, 2
	a.Queue.Set(q)
	a.addLogLine("信息", "听写模型就绪：qwen3-asr-1.7b-q4_k.gguf", "info", "status")
	a.addLogLine("信息", "asmr_ep02.mp4：翻译已处理 3 / 8", "info", "status")
	a.addLogLine("完成", "asmr_ep01.mp4 翻译完成", "ok", "status")
	tt.Advance(400 * time.Millisecond)
	writeShot("workbench-files")
	a.Page.Set("queue")
	tt.Advance(400 * time.Millisecond)
	writeShot("queue-files")
	a.Page.Set("logs")
	tt.Advance(400 * time.Millisecond)
	writeShot("logs-filled")
}

func TestNavigationConsoleAndWheel(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("词典"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if a.Page.Peek() != "dictionary" {
		t.Fatalf("page = %q after clicking 词典", a.Page.Peek())
	}
	// One wheel notch over the sidebar switches to the next page.
	tt.Wheel(ui.Point{X: 120, Y: 300}, 0, -40, false, 0)
	tt.Advance(300 * time.Millisecond)
	if a.Page.Peek() != "queue" {
		t.Fatalf("page = %q after wheel up from dictionary", a.Page.Peek())
	}
	// Console bar expands and collapses.
	if err := tt.Click("控制台"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if !a.ConsoleOpen.Peek() || !tt.HasText("打开日志文件") {
		t.Fatalf("console did not open: open=%v", a.ConsoleOpen.Peek())
	}
	if err := tt.Click("控制台"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if a.ConsoleOpen.Peek() {
		t.Fatal("console did not close")
	}
}

func TestQueueAndDictionaryActions(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)

	a.addPaths([]string{`C:/videos/a.mp4`, `C:/videos/b.srt`})
	tt.Advance(300 * time.Millisecond)
	if len(a.Queue.Peek()) != 2 || !tt.HasText("a.mp4") {
		t.Fatalf("queue = %+v", a.Queue.Peek())
	}
	a.clearQueue()
	tt.Advance(300 * time.Millisecond)
	if len(a.Queue.Peek()) != 0 {
		t.Fatalf("queue not cleared: %+v", a.Queue.Peek())
	}

	a.Page.Set("dictionary")
	a.DictGpt.Set("先生\t老师")
	tt.Advance(100 * time.Millisecond)
	a.saveDictionaries()
	tt.Advance(100 * time.Millisecond)
	data, err := os.ReadFile(filepath.Join(a.DataDir, "dict", "glossary.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "先生") {
		t.Fatalf("glossary = %q", data)
	}
}

func TestSettingsAutoSaveAndTheme(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)

	if err := tt.Click("听写 + 翻译"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if a.Mode.Peek() != "both" {
		t.Fatalf("mode = %q after click", a.Mode.Peek())
	}
	data, err := os.ReadFile(filepath.Join(a.DataDir, "webui.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"mode": "both"`) {
		t.Fatalf("webui.json = %s", data)
	}

	a.setThemeMode("dark")
	a.savePrefs()
	tt.Advance(100 * time.Millisecond)
	prefs, err := os.ReadFile(filepath.Join(a.DataDir, "native-ui.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prefs), `"theme": "dark"`) {
		t.Fatalf("native-ui.json = %s", prefs)
	}
}

func TestWorkbenchForkOptionsPersist(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)

	a.ASRUseParam.Set(false)
	a.ASRLength.Set(20)
	a.DiscardOriginal.Set(false)
	a.NameByTargetLang.Set(true)
	a.AllowMultiInstance.Set(true)
	tt.Advance(900 * time.Millisecond)
	if a.br == nil {
		t.Fatal("bridge missing")
	}
	data, err := os.ReadFile(filepath.Join(a.DataDir, "webui.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"asrUseParam": false`, `"asrLength": 20`, `"discardOriginal": false`, `"nameByTargetLang": true`, `"allowMultiInstance": true`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("webui.json lacks %s://n%s", want, data)
		}
	}
}

func TestModelsPageShowsVRAMSuggestions(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 900)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	a.Page.Set("models")
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("显存建议") {
		t.Fatal("models page must show the VRAM suggestion panel")
	}
	rt := a.Runtime.Peek()
	if rt.GPU.OK {
		if rt.GPU.TotalMB >= 11000 && !tt.HasText("sakura-14b-qwen3-v1.5-iq4xs.gguf") {
			t.Fatal("models page must list the suggested 14B translation model")
		}
		if rt.GPU.TotalMB >= 7000 && rt.GPU.TotalMB < 11000 && !tt.HasText("sakura-7b-qwen2.5-v1.0-iq4xs.gguf") {
			t.Fatal("models page must list the suggested 7B translation model")
		}
	} else if !tt.HasText("未检测到 NVIDIA 显卡") {
		t.Fatal("models page must explain a missing NVIDIA GPU")
	}
}

func TestOnlineProviderExamples(t *testing.T) {
	providers := []string{
		"custom（自定义模型）", "Kimi", "Kimi (国际)", "GLM", "GLM (国际)", "Deepseek",
		"Minimax", "Minimax (国际)", "豆包", "阿里云", "Gemini", "OpenAI", "Ollama",
	}
	for _, p := range providers {
		addr, model := onlineExampleFor(p)
		if !strings.HasPrefix(addr, "http") || model == "" {
			t.Errorf("%s: addr=%q model=%q", p, addr, model)
		}
	}
	if addr, model := onlineExampleFor("Deepseek"); addr != "https://api.deepseek.com/v1" || model != "deepseek-chat" {
		t.Errorf("Deepseek example = %q / %q", addr, model)
	}
	if addr, model := onlineExampleFor("custom（自定义模型）"); addr != "https://api.openai.com/v1" || model != "gpt-4.1-mini" {
		t.Errorf("custom example = %q / %q", addr, model)
	}
}

func TestOnlineUnconfiguredStatusText(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(func() { Root(a) }, 1120, 700)
	defer tt.Close()
	tt.Advance(300 * time.Millisecond)
	a.Mode.Set("mt")
	a.TranslatorMode.Set("online")
	a.APIModel.Set("")
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("未配置在线翻译") {
		t.Fatal("header should say 未配置在线翻译 for an unconfigured online translator")
	}
	if tt.HasText("缺少模型文件") {
		t.Fatal("header must not claim model files are missing for online mode")
	}
	a.APIModel.Set("deepseek-chat")
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("引擎就绪") || tt.HasText("未配置在线翻译") {
		t.Fatal("configured online translator should read 引擎就绪")
	}
	a.Mode.Set("both")
	a.APIModel.Set("")
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("未配置在线翻译") {
		t.Fatal("mixed mode with online translator unset should say 未配置在线翻译")
	}
}
