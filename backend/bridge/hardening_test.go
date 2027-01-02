package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/app"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/translate"
)

func newBridgeWithState(t *testing.T, state string) *Bridge {
	t.Helper()
	dir := t.TempDir()
	svc, err := app.New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), fakeDesktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	if state != "" {
		if err := os.WriteFile(filepath.Join(svc.DataDir(), "webui.json"), []byte(state), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return New(svc)
}

func TestLegacySentenceLengthAndSettingsDefaults(t *testing.T) {
	b := newBridgeWithState(t, `{"settings":{"asrLength":3}}`)
	if b.st.ASRLength != 0 || !b.st.ASRUseParam {
		t.Fatalf("legacy length 3: len=%d useParam=%v", b.st.ASRLength, b.st.ASRUseParam)
	}
	if !b.st.DiscardOriginal {
		t.Fatal("old files must default to discarding the original subtitle")
	}

	b = newBridgeWithState(t, `{"settings":{"asrLength":20}}`)
	if b.st.ASRLength != 20 || b.st.ASRUseParam {
		t.Fatalf("custom length 20 must unlock the slider: len=%d useParam=%v", b.st.ASRLength, b.st.ASRUseParam)
	}

	b = newBridgeWithState(t, `{"settings":{"asrLength":0}}`)
	if !b.st.ASRUseParam {
		t.Fatal("length 0 means the parameter file was in use")
	}

	b = newBridgeWithState(t, `{"settings":{"discardOriginal":false,"nameByTargetLang":true}}`)
	if b.st.DiscardOriginal || !b.st.NameByTargetLang {
		t.Fatalf("saved output options lost: %+v", b.st)
	}
}

func TestLocalModelAndTranslatorStayMatched(t *testing.T) {
	dir := t.TempDir()
	models := filepath.Join(dir, "llama")
	if err := os.MkdirAll(models, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sakura-14b-qwen3-v1.5-iq4xs.gguf", "Qwen3.5-9B-Q4_K_M.gguf", "plamo-3-translate-8b.i1-Q6_K.gguf"} {
		if err := os.WriteFile(filepath.Join(models, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	svc, err := app.New(filepath.Join(dir, "data"), filepath.Join(dir, "output"), filepath.Join(dir, "app"), fakeDesktop{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	cfg := svc.Config()
	cfg.ModelDirs.Llama = models
	if err := svc.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	b := New(svc)

	s := b.snapshot()
	if !strings.Contains(s.LocalTranslator, "sakura") || s.SakuraFile != "sakura-14b-qwen3-v1.5-iq4xs.gguf" {
		t.Fatalf("fresh state should pair sakura translator with the sakura model: %+v", s)
	}

	// Translator change only -> model follows.
	if res := b.ApplySettings(`{"localTranslator":"plamo（PLaMo 本地翻译模型）"}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	s = b.snapshot()
	if !strings.Contains(s.LocalTranslator, "plamo") || s.SakuraFile != "plamo-3-translate-8b.i1-Q6_K.gguf" {
		t.Fatalf("changing translator must pick a matching model: %+v", s)
	}

	// Model change only -> translator follows.
	if res := b.ApplySettings(`{"sakuraFile":"Qwen3.5-9B-Q4_K_M.gguf"}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	s = b.snapshot()
	if !strings.Contains(s.LocalTranslator, "llamacpp") || s.SakuraFile != "Qwen3.5-9B-Q4_K_M.gguf" {
		t.Fatalf("changing model must pick the general translator: %+v", s)
	}

	// Mismatched pair on load is corrected towards a working combination.
	if res := b.ApplySettings(`{"localTranslator":"sakura（日语本地模型）","sakuraFile":"plamo-3-translate-8b.i1-Q6_K.gguf"}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	s = b.snapshot()
	if !localModelMatchesTranslator(s.LocalTranslator, s.SakuraFile) {
		t.Fatalf("pair still mismatched: %q / %q", s.LocalTranslator, s.SakuraFile)
	}
}

func TestStateReportsNewSettingsAndPlamoTranslator(t *testing.T) {
	b, _ := newTestBridge(t)
	raw := b.State()
	for _, key := range []string{`"asrUseParam":true`, `"discardOriginal":true`, `"nameByTargetLang":false`, `"allowMultiInstance":false`, "plamo（PLaMo 本地翻译模型）"} {
		if !strings.Contains(raw, key) {
			t.Errorf("state lacks %s", key)
		}
	}
}

func TestASRLengthLockAndOutputOptionsReachConfig(t *testing.T) {
	b, _ := newTestBridge(t)
	if res := b.ApplySettings(`{"asrUseParam":true,"asrLength":20,"discardOriginal":false,"nameByTargetLang":true}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	cfg := b.cfgOf()
	if cfg.ASRSentenceLength != 0 {
		t.Fatalf("asrUseParam=true must ignore the slider, got %d", cfg.ASRSentenceLength)
	}
	if cfg.DiscardOriginalSubtitle || !cfg.NameByTargetLang {
		t.Fatalf("new options did not reach config: %+v", cfg)
	}
	if res := b.ApplySettings(`{"asrUseParam":false,"asrLength":20}`); !strings.Contains(res, `"ok":true`) {
		t.Fatalf("apply failed: %s", res)
	}
	if got := b.cfgOf().ASRSentenceLength; got != 20 {
		t.Fatalf("unlocked slider must reach config, got %d", got)
	}
}

func TestStateCarriesGPUAndRecommendations(t *testing.T) {
	b, _ := newTestBridge(t)
	var st struct {
		Runtime struct {
			GPU             translate.GPUDetails       `json:"gpu"`
			Recommendations []translate.Recommendation `json:"recommendations"`
		} `json:"runtime"`
	}
	if err := json.Unmarshal([]byte(b.State()), &st); err != nil {
		t.Fatal(err)
	}
	if st.Runtime.GPU.TotalMB > 0 && !st.Runtime.GPU.OK {
		t.Fatal("a GPU with memory must be OK")
	}
	if st.Runtime.GPU.OK && st.Runtime.GPU.TotalMB >= 11000 && len(st.Runtime.Recommendations) != 4 {
		t.Fatalf("expected four suggestions, got %+v", st.Runtime.Recommendations)
	}
	if !st.Runtime.GPU.OK && st.Runtime.Recommendations == nil {
		t.Fatal("recommendations must be an empty array, not null")
	}
}

func TestRecommendedASRBackends(t *testing.T) {
	cases := map[string]string{
		"qwen3-asr-1.7b-q4_k.gguf":           "qwen3-1.7b",
		"cohere-transcribe-2-q8_0.gguf":      "cohere_v2",
		"cohere-transcribe-old.gguf":         "cohere",
		"haas-ja-v1.0-f16.gguf":              "haas",
		"whisper-large-v3.gguf":              "whisper",
		"qwen3-forced-aligner-0.6b-f16.gguf": "",
	}
	for model, want := range cases {
		got := recommendedASRBackends(model)
		if want == "" {
			if len(got) != 0 {
				t.Errorf("%s: got %v, want none", model, got)
			}
			continue
		}
		if len(got) == 0 || got[0] != want {
			t.Errorf("%s: got %v, want first %q", model, got, want)
		}
	}
}
