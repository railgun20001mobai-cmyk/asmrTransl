package frontend

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/ELY-Open-Source/CrychicUI/input"
	"github.com/egoist/mygo/ui"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/config"
)

// testDesktop answers the app's calls of the system without one.
type testDesktop struct{}

func (testDesktop) OpenFiles(title string, filters []app.FileFilter, multiple bool) ([]string, error) {
	return nil, nil
}

func (testDesktop) OpenDir(title string) (string, error) { return "", nil }

func (testDesktop) Open(path string) error { return nil }

func (testDesktop) Reveal(path string) error { return nil }

func (testDesktop) Notify(title, body string) {}

func newState(t *testing.T) *State {
	t.Helper()
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "data"), filepath.Join(dir, "app"), testDesktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	// Keep the page tests away from the models installed on the machine:
	// empty folders make every model list the "not found" state.
	cfg := svc.Config()
	cfg.ModelDirs = config.ModelDirs{
		FFmpeg:   filepath.Join(dir, "app", "ffmpeg"),
		ASR:      filepath.Join(dir, "app", "crispasr"),
		Llama:    filepath.Join(dir, "app", "llama"),
		Separate: filepath.Join(dir, "app", "separate"),
	}
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return NewState(svc)
}

// TestPagesRender walks every page of the app: each one must build, show
// its title and leave no signal read outside a binding.
func TestPagesRender(t *testing.T) {
	st := newState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 860)
	defer tt.Close()

	for _, page := range pages {
		if err := tt.Click(page); err != nil {
			t.Fatalf("opening %s: %v", page, err)
		}
		tt.Advance(time.Second)
		if st.Page.Peek() != page {
			t.Errorf("page signal is %q after clicking %s", st.Page.Peek(), page)
		}
		if !tt.HasText(page) {
			t.Errorf("page %s does not show its title, texts %q", page, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read outside a binding: %v", u)
	}
}

// TestWorkbenchStartsARun checks the path from the workbench to the
// queue.
func TestWorkbenchStartsARun(t *testing.T) {
	st := newState(t)
	tt := ui.NewTester(func() { Root(st) }, 1280, 860)
	defer tt.Close()

	st.Inputs.Set([]string{"C:/videos/a.srt"})
	tt.Frame()
	clickReachable(t, tt, "开始处理")
	tt.Frame()
	if st.Page.Peek() != "任务队列" {
		t.Fatalf("page %q after starting a run", st.Page.Peek())
	}
	tasks := st.svc.Queue().Tasks()
	if len(tasks) != 1 || tasks[0].Input != "C:/videos/a.srt" {
		t.Fatalf("queue %+v", tasks)
	}
}

// TestSettingsFollowThePages checks that what a page edits reaches the
// settings.
func TestSettingsFollowThePages(t *testing.T) {
	st := newState(t)
	st.Mode.Set("仅听写")
	st.OutputContent.Set("译文")
	st.SubtitleFormat.Set("LRC")
	st.Concurrency.Set(3)
	if err := st.Save(); err != nil {
		t.Fatal(err)
	}
	cfg := st.svc.Config()
	if cfg.ProcessMode != "transcribe" || cfg.OutputContent != "translated" || cfg.SubtitleFormat != "lrc" {
		t.Fatalf("settings %+v", cfg)
	}
	if cfg.Concurrency != 3 {
		t.Fatalf("concurrency %d", cfg.Concurrency)
	}
}

// TestDictionaryReachesTheBackend checks that the dictionary page writes
// through to the files.
func TestDictionaryReachesTheBackend(t *testing.T) {
	st := newState(t)
	st.Glossary.Set([]input.KeyValueRow{{Key: "先生", Value: "老师"}})
	if err := st.SaveDict(); err != nil {
		t.Fatal(err)
	}
	set := st.svc.Dict()
	if len(set.Glossary) != 1 || set.Glossary[0].To != "老师" {
		t.Fatalf("dictionary %+v", set)
	}
}

// TestChooseHelpers checks the label and value mapping of the fixed
// choices.
func TestChooseHelpers(t *testing.T) {
	if valueOf(modes, "仅翻译") != "translate" {
		t.Fatal("mode values are wrong")
	}
	if labelOf(modes, "both") != "听写 + 翻译" {
		t.Fatal("mode labels are wrong")
	}
	if valueOf(modes, "不存在") != "both" {
		t.Fatal("an unknown label must fall back to the first value")
	}
	if len(labelsOf(contents)) != 3 {
		t.Fatal("content labels are wrong")
	}
}

// clickReachable clicks a control the page may have to scroll to.
func clickReachable(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	for i := 0; i < 16; i++ {
		if err := tt.Click(label); err == nil {
			return
		}
		tt.Scroll(ui.Point{X: 640, Y: 430}, 0, 400)
	}
	t.Fatalf("could not reach %q", label)
}
