package translate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

func TestThinkingSkipsNonReasoningFinetunesWhenOff(t *testing.T) {
	for _, model := range []string{"sakura-14b-qwen3-v1.5-q6k.gguf", "Sakura-1.5B", "galtransl-8b", "translate-gemma-4b"} {
		if body := thinkingBody(false, "http://localhost:8989", model); body != nil {
			t.Errorf("%s: off must not send a thinking switch, got %v", model, body)
		}
		if body := thinkingBody(true, "http://localhost:8989", model); body == nil {
			t.Errorf("%s: on must still send the switch", model)
		}
	}
	if body := thinkingBody(false, "http://localhost:8989", "Qwen3-8B.gguf"); body == nil {
		t.Fatal("a general reasoning model must keep the switch")
	}
	if body := thinkingBody(false, "https://api.deepseek.com", "deepseek-chat"); body == nil {
		t.Fatal("remote providers keep their protocol")
	}
}

func TestSakuraV2DropsSystemMessage(t *testing.T) {
	var bodies []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		raw, _ := json.Marshal(req.Messages)
		bodies = append(bodies, string(raw))
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 你好\n"}}},
		})
	}))
	defer server.Close()

	cues := []subtitle.Cue{{Text: "こんにちは"}}
	client := NewClient(server.URL, "", "sakura-14b-qwen3-v2.0beta1-q6k.gguf", "")
	if err := TranslateCues(context.Background(), client, cues, Options{SourceLanguage: "ja", TargetLanguage: "zh-cn", BatchSize: 4}, nil); err != nil {
		t.Fatal(err)
	}
	if cues[0].Translation != "你好" {
		t.Fatalf("translation %q", cues[0].Translation)
	}
	if len(bodies) != 1 || strings.Contains(bodies[0], `"role":"system"`) {
		t.Fatalf("v2 request must not carry a system message: %v", bodies)
	}

	// v1 models keep the system prompt.
	bodies = nil
	client = NewClient(server.URL, "", "sakura-14b-qwen3-v1.5-q6k.gguf", "")
	if err := TranslateCues(context.Background(), client, []subtitle.Cue{{Text: "こんにちは"}}, Options{BatchSize: 4}, nil); err != nil {
		t.Fatal(err)
	}
	if len(bodies) != 1 || !strings.Contains(bodies[0], `"role":"system"`) {
		t.Fatalf("v1 request lost its system message: %v", bodies)
	}
}

func TestSakuraV2Detection(t *testing.T) {
	for _, name := range []string{"sakura-14b-qwen3-v2.0beta1-q6k.gguf", `E:\models\sakura-14b-qwen3-v2-iq4xs.gguf`, "sakura_v2.gguf"} {
		if !IsSakuraV2Model(name) {
			t.Errorf("%s should be v2", name)
		}
	}
	for _, name := range []string{"sakura-14b-qwen3-v1.5-q6k.gguf", "qwen3-v2.0.gguf", "plamo-3-translate.gguf"} {
		if IsSakuraV2Model(name) {
			t.Errorf("%s should not be v2", name)
		}
	}
}

func TestJSONLPromptForHyMT3(t *testing.T) {
	var prompt string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 0 {
			prompt = req.Messages[len(req.Messages)-1].Content
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "k00|{\"id\":1,\"dst\":\"你好\"}\n"}}},
		})
	}))
	defer server.Close()

	cues := []subtitle.Cue{{Text: "こんにちは"}}
	client := NewClient(server.URL, "", "Hy-MT3-7B-Q4_K_M.gguf", "")
	if err := TranslateCues(context.Background(), client, cues, Options{SourceLanguage: "ja", TargetLanguage: "zh-cn", BatchSize: 4}, nil); err != nil {
		t.Fatal(err)
	}
	if cues[0].Translation != "你好" {
		t.Fatalf("translation %q", cues[0].Translation)
	}
	if !strings.Contains(prompt, "JSONL") || !strings.Contains(prompt, `k00|{"id":1,"src":"こんにちは"}`) {
		t.Fatalf("prompt %q", prompt)
	}
}

func TestPLaMoUsesCompletionsAndHistory(t *testing.T) {
	var mu sync.Mutex
	var prompts []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/completions" {
			t.Errorf("path %s", r.URL.Path)
		}
		var req struct {
			Prompt string `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		prompts = append(prompts, req.Prompt)
		n := len(prompts)
		mu.Unlock()
		text := "译文一<|plamo:tag|>"
		if n > 1 {
			text = "译文二"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"text": text}},
		})
	}))
	defer server.Close()

	cues := []subtitle.Cue{{Text: "一"}, {Text: "二"}}
	client := NewClient(server.URL, "", "plamo-3-translate.gguf", "")
	client.Backend = "plamo"
	if err := TranslateCues(context.Background(), client, cues, Options{SourceLanguage: "ja", TargetLanguage: "zh-cn"}, nil); err != nil {
		t.Fatal(err)
	}
	if cues[0].Translation != "译文一" || cues[1].Translation != "译文二" {
		t.Fatalf("cues %+v", cues)
	}
	if len(prompts) != 2 {
		t.Fatalf("calls %d", len(prompts))
	}
	if !strings.Contains(prompts[0], "<|plamo:tag|>dataset<|plamo:msg|>translation") ||
		!strings.Contains(prompts[0], "<|plamo:key|>lang<|plamo:val|>zh-hans") {
		t.Fatalf("prompt %q", prompts[0])
	}
	if !strings.Contains(prompts[1], "<|plamo:msg|>一") || !strings.Contains(prompts[1], "<|plamo:msg|>译文一") {
		t.Fatalf("second prompt must carry the first pair as history: %q", prompts[1])
	}
}

func TestBuildServerCommandModelDefaults(t *testing.T) {
	cases := []struct {
		model string
		want  []string
	}{
		{"TranslateGemma-4B-Q4_K_M.gguf", []string{"--no-jinja", "--chat-template", "gemma", "-c", "8192"}},
		{"Hy-MT3-7B-Q4_K_M.gguf", []string{"-c", "8192"}},
		{"plamo-3-translate-8b.i1-Q6_K.gguf", []string{"-c", "8192", "--no-jinja", "--chat-template", "chatml"}},
	}
	for _, c := range cases {
		command, err := BuildServerCommand(ServerOptions{
			Executable: "llama-server",
			ModelPath:  c.model,
			Template:   "llama-server -m $model_file -ngl $num_layers --port $port",
		}, 8080)
		if err != nil {
			t.Fatal(err)
		}
		joined := strings.Join(command, " ")
		for _, want := range c.want {
			if !strings.Contains(joined, want) {
				t.Errorf("%s: command %q lacks %q", c.model, joined, want)
			}
		}
	}
	// A template that already sets these is left alone.
	command, err := BuildServerCommand(ServerOptions{
		Executable: "llama-server",
		ModelPath:  "Hy-MT3.gguf",
		Template:   "llama-server -m $model_file --ctx-size 4096",
	}, 8080)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(strings.Join(command, " "), "4096") != 1 || strings.Contains(strings.Join(command, " "), "8192") {
		t.Fatalf("user context size must win: %v", command)
	}
}
