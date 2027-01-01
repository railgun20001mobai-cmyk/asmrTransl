package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
)

type fakeDesktop struct{}

func (fakeDesktop) OpenFiles(string, []app.FileFilter, bool) ([]string, error) { return nil, nil }
func (fakeDesktop) OpenDir(string) (string, error)                             { return "", nil }
func (fakeDesktop) Open(string) error                                          { return nil }
func (fakeDesktop) Reveal(string) error                                        { return nil }
func (fakeDesktop) Notify(string, string)                                      {}

func newTestBridge(t *testing.T) (*Bridge, string) {
	t.Helper()
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), fakeDesktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return New(svc), dir
}

func TestStateShape(t *testing.T) {
	b, _ := newTestBridge(t)
	var st struct {
		Version  string         `json:"version"`
		Settings map[string]any `json:"settings"`
		Options  map[string]any `json:"options"`
		Paths    map[string]any `json:"paths"`
		Runtime  map[string]any `json:"runtime"`
		Queue    []string       `json:"queue"`
	}
	if err := json.Unmarshal([]byte(b.State()), &st); err != nil {
		t.Fatalf("state is not JSON: %v", err)
	}
	if st.Version == "" {
		t.Error("state has no version")
	}
	for _, key := range []string{
		"mode", "asrModel", "aligner", "backend", "srcLang", "tgtLang", "outputTarget",
		"outputType", "asrLength", "outDir", "useInputDir", "concurrency", "segment",
		"segmentMinutes", "autoShutdown", "verbose", "translatorMode", "onlineTranslator",
		"localTranslator", "apiKey", "apiAddress", "apiModel", "sakuraFile", "sakuraMode",
		"proxy", "thinking", "font", "subtitleType", "uvrModel", "dictBefore", "dictGpt",
		"dictAfter", "extraPrompt", "promptMode", "summarizePrompt", "asrParams", "llamaParams",
	} {
		if _, ok := st.Settings[key]; !ok {
			t.Errorf("settings has no %q", key)
		}
	}
	for _, key := range []string{"srcLangs", "tgtLangs", "outputTargets", "outputTypes", "asrModels", "aligners", "backends", "uvrModels", "sakuraModels", "onlineTranslators", "localTranslators", "fonts", "subtitleTypes", "promptModes"} {
		if _, ok := st.Options[key]; !ok {
			t.Errorf("options has no %q", key)
		}
	}
	for _, key := range []string{"output", "crispasr", "llama", "separate", "models", "log", "dict", "data"} {
		if _, ok := st.Paths[key]; !ok {
			t.Errorf("paths has no %q", key)
		}
	}
	for _, key := range []string{"crispasrExe", "llamaExe", "ffmpegExe", "asrModelCount", "alignerCount", "uvrModelCount", "sakuraModelCount"} {
		if _, ok := st.Runtime[key]; !ok {
			t.Errorf("runtime has no %q", key)
		}
	}
	// A fresh page starts the way the original does: transcribe only and
	// write the original text, with translation serial.
	if st.Settings["mode"] != "asr" {
		t.Errorf("fresh mode = %v, want asr", st.Settings["mode"])
	}
	if st.Settings["outputTarget"] != "原文" {
		t.Errorf("fresh outputTarget = %v, want 原文", st.Settings["outputTarget"])
	}
	if st.Settings["concurrency"] != float64(0) {
		t.Errorf("fresh concurrency = %v, want 0", st.Settings["concurrency"])
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	b, _ := newTestBridge(t)
	if res := b.ApplySettings(`{"mode":"asr","tgtLang":"en","concurrency":4,"outputType":"LRC"}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	b2 := New(b.svc)
	if b2.st.Mode != "asr" || b2.st.TgtLang != "en" || b2.st.Concurrency != 4 || b2.st.OutputType != "LRC" {
		t.Fatalf("settings not kept: %+v", b2.st)
	}
	if res := b.SaveDictionaries(`{"dictGpt":"先輩\t前辈\n","dictBefore":"がっこう\t学校\n","dictAfter":"先辈\t前辈\n","extraPrompt":"口语化","promptMode":"追加"}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("save dict failed: %s", res)
	}
	data, err := os.ReadFile(filepath.Join(b.svc.DictDir(), "glossary.txt"))
	if err != nil || !strings.Contains(string(data), "先輩=>前辈") {
		t.Fatalf("glossary not written: %q %v", string(data), err)
	}
	if b2 := New(b.svc); b2.st.DictGpt == "" || b2.st.PromptMode != "追加" {
		t.Fatalf("dict settings not kept: %+v", b2.st)
	}
}

func collectMessages(b *Bridge) (msgs []uiMessage, state *taskState) {
	for {
		raw := b.Poll()
		if raw == "" {
			break
		}
		var out struct {
			Messages  []uiMessage `json:"messages"`
			TaskState *taskState  `json:"taskState"`
		}
		if json.Unmarshal([]byte(raw), &out) != nil {
			break
		}
		msgs = append(msgs, out.Messages...)
		if out.TaskState != nil {
			state = out.TaskState
		}
	}
	return
}

func TestCoreRunWithSubtitleInput(t *testing.T) {
	b, dir := newTestBridge(t)
	in := filepath.Join(dir, "sample.srt")
	if err := os.WriteFile(in, []byte("1\n00:00:01,000 --> 00:00:02,000\nこんにちは\n\n2\n00:00:03,000 --> 00:00:04,000\nさようなら\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(dir, "out")
	payload := `{"mode":"asr","outputTarget":"原文","outputType":"SRT","outDir":` + mustJSON(outDir) + `,"useInputDir":false,"queue":[` + mustJSON(in) + `]}`
	if res := b.StartCore(payload); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("start failed: %s", res)
	}
	var all []string
	done := false
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) && !done {
		msgs, state := collectMessages(b)
		for _, m := range msgs {
			all = append(all, m.Kind+":"+m.Text)
			if m.Kind == "completion" {
				done = true
			}
		}
		if state != nil && !state.Running && done {
			break
		}
		if !done {
			time.Sleep(30 * time.Millisecond)
		}
	}
	if !done {
		t.Fatalf("no completion message; got %v", all)
	}
	joined := strings.Join(all, "\n")
	for _, want := range []string{"文件 sample.srt 翻译完成", "所有文件处理完成"} {
		if !strings.Contains(joined, want) {
			t.Errorf("messages missing %q:\n%s", want, joined)
		}
	}
	if _, err := os.Stat(filepath.Join(outDir, "sample.srt")); err != nil {
		t.Errorf("output missing: %v", err)
	}
	// The run must free the slot again.
	if _, err := b.beginTask("x"); err != nil {
		t.Fatalf("run slot still busy: %v", err)
	}
	b.endTask()
}

func TestModelRootHoldsTheModelFolders(t *testing.T) {
	b, dir := newTestBridge(t)
	root := filepath.Join(dir, "models")
	if got := b.modelRoot(map[string]string{"crispasr": filepath.Join(root, "crispasr")}); got != root {
		t.Errorf("model root = %q, want %q", got, root)
	}
	if got := b.modelRoot(map[string]string{}); got != b.svc.AppDir() {
		t.Errorf("fallback model root = %q, want %q", got, b.svc.AppDir())
	}
}

func mustJSON(v any) string {
	data, _ := json.Marshal(v)
	return string(data)
}
