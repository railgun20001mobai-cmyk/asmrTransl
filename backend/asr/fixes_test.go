package asr

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/tools"
)

func TestCohereCommandDropsSplitOnPunct(t *testing.T) {
	o := baseOptions(t)
	o.Template += " --split-on-punct --max-new-tokens 96"
	o.Backend = "cohere_v2"
	command, err := BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if tools.HasOption(command, "--split-on-punct", "-sp") {
		t.Fatalf("cohere command kept split-on-punct: %v", command)
	}
	if !tools.HasOption(command, "--output-json-full", "-ojf") {
		t.Fatalf("cohere command must request full JSON: %v", command)
	}
	if !tools.HasOption(command, "--print-progress", "-pp") {
		t.Fatalf("command must request progress: %v", command)
	}

	o.Backend = "qwen3-1.7b"
	command, err = BuildLocalCommand(o)
	if err != nil {
		t.Fatal(err)
	}
	if !tools.HasOption(command, "--split-on-punct") || tools.HasOption(command, "--output-json-full") {
		t.Fatalf("other backends keep defaults: %v", command)
	}
}

func TestParseProgress(t *testing.T) {
	if pct, ok := ParseProgress("crispasr: progress =  42% (10/24 slices)"); !ok || pct != 42 {
		t.Fatalf("got %d %v", pct, ok)
	}
	if _, ok := ParseProgress("crispasr: transcribed 12.0s"); ok {
		t.Fatal("a line without progress must not match")
	}
}

func TestCohereSentenceRebuildFromJSON(t *testing.T) {
	payload := map[string]any{
		"transcription": []map[string]any{
			{
				"text":    "うん。ねえなでなでして。",
				"offsets": map[string]float64{"from": 18920, "to": 26280},
				"words": []map[string]any{
					{"text": "うん。", "offsets": map[string]float64{"from": 18920, "to": 19000}},
					{"text": "ねえ", "offsets": map[string]float64{"from": 23720, "to": 24200}},
					{"text": "な", "offsets": map[string]float64{"from": 25240, "to": 25400}},
					{"text": "でなで", "offsets": map[string]float64{"from": 25800, "to": 25960}},
					{"text": "し", "offsets": map[string]float64{"from": 25960, "to": 26120}},
					{"text": "て。", "offsets": map[string]float64{"from": 26120, "to": 26280}},
				},
			},
			{
				"text":    "気持ちいい。",
				"offsets": map[string]float64{"from": 12000, "to": 13760},
				"words": []map[string]any{
					{"text": "気", "offsets": map[string]float64{"from": 12000, "to": 12080}},
					{"text": "持ちいい。", "offsets": map[string]float64{"from": 13440, "to": 13760}},
				},
			},
		},
	}
	data, _ := json.Marshal(payload)
	rows := segmentsFromFullJSON(data)
	var texts []string
	for _, r := range rows {
		texts = append(texts, r.text)
	}
	want := []string{"気持ちいい。", "うん。", "ねえなでなでして。"}
	if strings.Join(texts, "|") != strings.Join(want, "|") {
		t.Fatalf("rows %v, want %v", texts, want)
	}
	if rows[1].start != 18920*time.Millisecond || rows[1].end != 19000*time.Millisecond {
		t.Fatalf("first sentence timing %v-%v", rows[1].start, rows[1].end)
	}
	if rows[2].start != 23720*time.Millisecond || rows[2].end != 26280*time.Millisecond {
		t.Fatalf("second sentence timing %v-%v", rows[2].start, rows[2].end)
	}
}

func TestCohereWordWithMultipleSentencesIsSplit(t *testing.T) {
	data := []byte(`{"transcription":[{"text":"あ。い。","offsets":{"from":0,"to":1000},"words":[{"text":"あ。い。","offsets":{"from":0,"to":1000}}]}]}`)
	rows := segmentsFromFullJSON(data)
	if len(rows) != 2 || rows[0].text != "あ。" || rows[1].text != "い。" {
		t.Fatalf("rows %+v", rows)
	}
	if rows[0].start != 0 || rows[1].start != 500*time.Millisecond || rows[1].end != time.Second {
		t.Fatalf("timing %+v", rows)
	}
}

func TestCohereTextFallbackSplitsProportionally(t *testing.T) {
	rows := splitTextSentences("ああ。いい?", 10*time.Second, 14*time.Second)
	if len(rows) != 2 || rows[0].text != "ああ。" || rows[1].text != "いい?" {
		t.Fatalf("rows %+v", rows)
	}
	if rows[0].end != 12*time.Second || rows[1].start != 12*time.Second {
		t.Fatalf("timing %+v", rows)
	}
}

func TestRebuildCohereCuesUsesJSONFile(t *testing.T) {
	dir := t.TempDir()
	jsonPath := filepath.Join(dir, "out.json")
	payload := `{"transcription":[{"text":"うん。ねえ。","offsets":{"from":1000,"to":3000},"words":[{"text":"うん。","offsets":{"from":1000,"to":1500}},{"text":"ねえ。","offsets":{"from":2500,"to":3000}}]}]}`
	if err := os.WriteFile(jsonPath, []byte(payload), 0o644); err != nil {
		t.Fatal(err)
	}
	cues := []subtitle.Cue{{Index: 1, Start: time.Second, End: 3 * time.Second, Text: "うん。ねえ。"}}
	got := RebuildCohereCues(cues, jsonPath)
	if len(got) != 2 || got[0].Text != "うん。" || got[1].Text != "ねえ。" {
		t.Fatalf("cues %+v", got)
	}
	if got[0].Start != time.Second || got[0].End != 1500*time.Millisecond || got[1].Start != 2500*time.Millisecond {
		t.Fatalf("timing %+v", got)
	}
}

func TestCollapseRepetitions(t *testing.T) {
	cases := map[string]string{
		strings.Repeat("あ", 8) + " " + strings.Repeat("あ", 5): "ああああ ああああ",
		"おいっこいっこいっこいっこいっこ":                                    "おいっこいっこいっこいっこ",
		strings.Repeat("喂", 191):                              "喂喂喂喂",
		"あ、あ、あ、あ、あ、あ":                                         "あ、あ、あ",
		"はっはっはっはっはっはっ":                                        "はっはっはっはっ",
		strings.Repeat("啊", 8) + " " + strings.Repeat("啊", 5): "啊啊啊啊 啊啊啊啊",
		"こんにちは、いい天気ですね。":                                      "こんにちは、いい天気ですね。",
		"": "",
	}
	for in, want := range cases {
		if got := CollapseRepetitions(in); got != want {
			t.Errorf("CollapseRepetitions(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEnsureVADModelDownloadsAndSkips(t *testing.T) {
	blob := make([]byte, vadMinBytes+10)
	blob[0] = 0x47
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write(blob)
	}))
	defer server.Close()
	t.Setenv("VOICETRANSL_VAD_URL", server.URL)

	dir := filepath.Join(t.TempDir(), "cache")
	var statuses []string
	path, err := EnsureVADModel(context.Background(), VADOptions{
		CacheDir: dir,
		Status:   func(m string) { statuses = append(statuses, m) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != VADModelName {
		t.Fatalf("path %s", path)
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() != int64(len(blob)) {
		t.Fatalf("downloaded file %v %v", info, err)
	}
	if atomic.LoadInt32(&hits) == 0 || len(statuses) == 0 {
		t.Fatal("download was not performed or no status was reported")
	}
	first := atomic.LoadInt32(&hits)
	if _, err := EnsureVADModel(context.Background(), VADOptions{CacheDir: dir}); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) != first {
		t.Fatal("an existing valid model must not be downloaded again")
	}
}

func TestEnsureVADModelReportsFailure(t *testing.T) {
	blob := []byte("too small")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(blob)
	}))
	defer server.Close()
	t.Setenv("VOICETRANSL_VAD_URL", server.URL)
	orig := vadSources
	vadSources = []string{server.URL}
	t.Cleanup(func() { vadSources = orig })
	_, err := EnsureVADModel(context.Background(), VADOptions{CacheDir: t.TempDir()})
	if err == nil {
		t.Fatal("a tiny response must fail")
	}
	if !strings.Contains(err.Error(), "firered-vad.gguf") || !strings.Contains(err.Error(), "下载地址") {
		t.Fatalf("error should mention the manual file: %v", err)
	}
}
