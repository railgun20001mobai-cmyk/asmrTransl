// Package translate sends subtitle lines to a translation model and puts
// the translations back.
package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Message is one message of a chat.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Client talks to an OpenAI-compatible chat API.
type Client struct {
	BaseURL string
	APIKey  string
	Model   string
	Proxy   string
	// Thinking asks the model for reasoning where the endpoint offers a
	// switch for it; off asks it not to, the way the original did.
	Thinking bool
	// Backend selects a dedicated local protocol: "plamo" uses
	// /completions with PFML3 prompts. Empty means chat completions.
	Backend string
	HTTP    *http.Client
}

// NewClient returns a client for the API at baseURL. An empty proxy uses
// the system's.
func NewClient(baseURL, apiKey, model, proxy string) *Client {
	transport := http.DefaultTransport
	if strings.TrimSpace(proxy) != "" {
		if u, err := url.Parse(proxy); err == nil {
			transport = &http.Transport{Proxy: http.ProxyURL(u)}
		}
	}
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey:  apiKey,
		Model:   model,
		Proxy:   proxy,
		HTTP:    &http.Client{Timeout: 5 * time.Minute, Transport: transport},
	}
}

type chatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
}

// thinkingBody is the field each provider reads to turn reasoning on or
// off, or nil when the endpoint has no such switch.
func thinkingBody(enabled bool, endpoint, model string) map[string]any {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Host == "" {
		return nil
	}
	host := strings.ToLower(u.Hostname())
	matches := func(domain string) bool { return host == domain || strings.HasSuffix(host, "."+domain) }
	port := u.Port()
	if matches("ollama.com") || port == "11434" {
		effort := "none"
		if enabled {
			effort = "medium"
		}
		return map[string]any{"reasoning_effort": effort}
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		// Translation-only fine-tunes (Sakura, GalTransl, ...) stop on
		// the first token when llama.cpp pre-fills an empty thinking
		// block. Leave the request untouched when thinking is off.
		if !enabled && IsNonReasoningFinetune(model) {
			return nil
		}
		return map[string]any{"chat_template_kwargs": map[string]any{"enable_thinking": enabled}}
	}
	for _, d := range []string{"deepseek.com", "moonshot.cn", "moonshot.ai", "bigmodel.cn", "z.ai", "volces.com"} {
		if matches(d) {
			return map[string]any{"thinking": map[string]any{"type": thinkingType(enabled)}}
		}
	}
	for _, d := range []string{"siliconflow.cn", "siliconflow.com", "aliyuncs.com"} {
		if matches(d) {
			return map[string]any{"enable_thinking": enabled}
		}
	}
	lower := strings.ToLower(model)
	for _, name := range []string{"deepseek", "kimi", "glm"} {
		if strings.Contains(lower, name) {
			return map[string]any{"thinking": map[string]any{"type": thinkingType(enabled)}}
		}
	}
	if strings.Contains(lower, "qwen") {
		return map[string]any{"enable_thinking": enabled}
	}
	return nil
}

func thinkingType(enabled bool) string {
	if enabled {
		return "enabled"
	}
	return "disabled"
}

// requestBody is the JSON the chat endpoint takes, with the provider's
// thinking switch added when it has one.
func (c *Client) requestBody(messages []Message, temperature float64) ([]byte, error) {
	extra := thinkingBody(c.Thinking, c.BaseURL, c.Model)
	if extra == nil {
		return json.Marshal(chatRequest{Model: c.Model, Messages: messages, Temperature: temperature})
	}
	body := map[string]any{
		"model":       c.Model,
		"messages":    messages,
		"temperature": temperature,
	}
	for k, v := range extra {
		body[k] = v
	}
	return json.Marshal(body)
}

type chatResponse struct {
	Choices []struct {
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Chat sends messages and returns the model's reply.
func (c *Client) Chat(ctx context.Context, messages []Message, temperature float64) (string, error) {
	if c.BaseURL == "" {
		return "", fmt.Errorf("translate: 未填写接口地址")
	}
	if c.Model == "" {
		return "", fmt.Errorf("translate: 未填写模型名称")
	}
	body, err := c.requestBody(messages, temperature)
	if err != nil {
		return "", fmt.Errorf("translate: 编码请求失败：%w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("translate: 建立请求失败：%w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("translate: 请求失败：%w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", fmt.Errorf("translate: 读取响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("translate: 接口返回 %d：%s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	var out chatResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("translate: 解析响应失败：%w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("translate: 接口报错：%s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("translate: 接口没有返回内容")
	}
	return strings.TrimSpace(out.Choices[0].Message.Content), nil
}
