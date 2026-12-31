package translate

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

func TestParseReply(t *testing.T) {
	lines, ok := parseReply("1. 你好\n2. 世界\n", 2)
	if !ok || lines[1] != "你好" || lines[2] != "世界" {
		t.Fatalf("parsed %v, ok %v", lines, ok)
	}
}

func TestParseReplyKeepsContinuationLines(t *testing.T) {
	lines, ok := parseReply("1. 你好\n还有一行\n2. 世界\n", 2)
	if !ok || lines[1] != "你好 还有一行" {
		t.Fatalf("parsed %v, ok %v", lines, ok)
	}
}

func TestParseReplyRejectsWrongCount(t *testing.T) {
	if _, ok := parseReply("1. 你好\n", 2); ok {
		t.Fatal("a reply with too few lines must be refused")
	}
	if _, ok := parseReply("1. 你好\n2. 世界\n3. 多余\n", 2); ok {
		t.Fatal("a reply with too many lines must be refused")
	}
}

func TestLanguageName(t *testing.T) {
	if LanguageName("ja") != "日语" || LanguageName("zh-CN") != "简体中文" || LanguageName("en") != "英语" {
		t.Fatal("language names are wrong")
	}
	if LanguageName("xx") != "xx" {
		t.Fatal("an unknown code must pass through")
	}
}

func TestSystemPromptCarriesGlossaryAndPrompt(t *testing.T) {
	got := systemPrompt(Options{
		SourceLanguage: "ja",
		TargetLanguage: "zh-CN",
		Dict: dict.Set{
			Glossary: []dict.Rule{{From: "先生", To: "老师"}},
			Prompt:   "语气口语化",
		},
	})
	if !strings.Contains(got, "日语") || !strings.Contains(got, "简体中文") {
		t.Fatalf("prompt %q", got)
	}
	if !strings.Contains(got, "先生 => 老师") || !strings.Contains(got, "语气口语化") {
		t.Fatalf("prompt %q", got)
	}
}

func TestTranslateCuesAppliesDictionary(t *testing.T) {
	var seen string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body := make([]byte, r.ContentLength)
		_, _ = r.Body.Read(body)
		seen = string(body)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 老师好\n"}}},
		})
	}))
	defer server.Close()

	cues := []subtitle.Cue{{Text: "先生、こんにちは"}}
	client := NewClient(server.URL, "key", "model", "")
	err := TranslateCues(context.Background(), client, cues, Options{
		SourceLanguage: "ja",
		TargetLanguage: "zh-CN",
		BatchSize:      1,
		Dict: dict.Set{
			Pre:  []dict.Rule{{From: "先生", To: "老师"}},
			Post: []dict.Rule{{From: "老师好", To: "您好"}},
		},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seen, "老师、こんにちは") {
		t.Fatalf("the request must carry the replaced text, got %q", seen)
	}
	if cues[0].Translation != "您好" {
		t.Fatalf("translation %q, want 您好", cues[0].Translation)
	}
	if cues[0].Text != "先生、こんにちは" {
		t.Fatalf("the original text must stay, got %q", cues[0].Text)
	}
}

func TestTranslateCuesReportsProgress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 一\n2. 二\n"}}},
		})
	}))
	defer server.Close()

	cues := []subtitle.Cue{{Text: "a"}, {Text: "b"}}
	done, total := 0, 0
	err := TranslateCues(context.Background(), NewClient(server.URL, "", "m", ""), cues, Options{BatchSize: 2}, func(d, t int) {
		done, total = d, t
	})
	if err != nil {
		t.Fatal(err)
	}
	if done != 2 || total != 2 {
		t.Fatalf("progress %d/%d, want 2/2", done, total)
	}
}

func TestChatReportsHTTPErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("no key"))
	}))
	defer server.Close()
	if _, err := NewClient(server.URL, "", "m", "").Chat(context.Background(), []Message{{Role: "user", Content: "x"}}, 0); err == nil {
		t.Fatal("an error status must be reported")
	}
}

func TestChatNeedsAddressAndModel(t *testing.T) {
	if _, err := NewClient("", "", "m", "").Chat(context.Background(), nil, 0); err == nil {
		t.Fatal("a missing address must be reported")
	}
	if _, err := NewClient("http://x", "", "", "").Chat(context.Background(), nil, 0); err == nil {
		t.Fatal("a missing model must be reported")
	}
}

func TestBuildServerCommand(t *testing.T) {
	command, err := BuildServerCommand(ServerOptions{
		Executable: "llama-server",
		ModelPath:  `C:\models\a.gguf`,
		Template:   "llama/llama-server -m llama/$model_file -ngl $num_layers --port $port",
		GPULayers:  20,
	}, 8080)
	if err != nil {
		t.Fatal(err)
	}
	if command[0] != "llama-server" {
		t.Fatalf("executable %q", command[0])
	}
	joined := strings.Join(command, " ")
	if !strings.Contains(joined, `C:\models\a.gguf`) {
		t.Fatalf("model missing in %q", joined)
	}
	if !strings.Contains(joined, "-ngl 20") || !strings.Contains(joined, "--port 8080") {
		t.Fatalf("layers or port missing in %q", joined)
	}
}

func TestBuildServerCommandRejectsPlaceholders(t *testing.T) {
	_, err := BuildServerCommand(ServerOptions{
		Executable: "llama-server",
		ModelPath:  "a.gguf",
		Template:   "llama-server -m $model_file --host $host",
	}, 1)
	if err == nil {
		t.Fatal("an unresolved placeholder must be reported")
	}
}

func TestBuildServerCommandRejectsEmptyTemplate(t *testing.T) {
	if _, err := BuildServerCommand(ServerOptions{Executable: "x", ModelPath: "y", Template: "  "}, 1); err == nil {
		t.Fatal("an empty template must be reported")
	}
}

func TestStartServerNeedsModel(t *testing.T) {
	if _, err := StartServer(context.Background(), ServerOptions{Executable: "x"}); err == nil {
		t.Fatal("a missing model must be reported")
	}
	if _, err := StartServer(context.Background(), ServerOptions{Executable: "x", ModelPath: filepath.Join(t.TempDir(), "none.gguf")}); err == nil {
		t.Fatal("a model that does not exist must be reported")
	}
}

func TestFreePort(t *testing.T) {
	port, err := FreePort()
	if err != nil {
		t.Fatal(err)
	}
	if port <= 0 {
		t.Fatalf("port %d", port)
	}
}

func TestModelDir(t *testing.T) {
	if got := ModelDir("app"); got != filepath.Join("app", "llama") {
		t.Fatalf("model dir %q", got)
	}
}

func TestTranslateText(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"role": "assistant", "content": "1. 你好\n"}}},
		})
	}))
	defer server.Close()
	got, err := TranslateText(context.Background(), NewClient(server.URL, "", "m", ""), "こんにちは", Options{BatchSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got != "你好" {
		t.Fatalf("translation %q", got)
	}
}

func TestServerStopIsSafeWhenNotStarted(t *testing.T) {
	s := &Server{}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if s.BaseURL() != "" {
		t.Fatal("an unstarted server has no address")
	}
}

func TestWaitReadyTimesOut(t *testing.T) {
	s := &Server{port: 1, baseURL: "http://127.0.0.1:1/v1"}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.WaitReady(ctx, 500*time.Millisecond); err == nil {
		t.Fatal("a server that never answers must be reported")
	}
}
