package translate

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

// plamoLangCode turns an app language code into the code PFML3 uses.
func plamoLangCode(language string) string {
	code := strings.ToLower(strings.TrimSpace(language))
	code = strings.ReplaceAll(code, "_", "-")
	switch code {
	case "zh", "zh-cn", "zh-hans", "cmn":
		return "zh-hans"
	case "zh-tw", "zh-hant", "zh-hk":
		return "zh-hant"
	case "ja", "jp":
		return "ja"
	case "en":
		return "en"
	case "ko":
		return "ko"
	case "ru":
		return "ru"
	case "fr":
		return "fr"
	}
	if i := strings.Index(code, "-"); i > 0 {
		return code[:i]
	}
	return code
}

// escapePlamoText prevents source text from injecting PFML3 control
// tokens into the prompt.
func escapePlamoText(text string) string {
	if !strings.Contains(text, "<|plamo:") {
		return text
	}
	return strings.ReplaceAll(text, "<|plamo:", "<| plamo:")
}

// BuildPFML3Prompt builds the per-line translation prompt for a PLaMo
// translation model. history holds earlier source/translation pairs and
// glossary holds term pairs.
func BuildPFML3Prompt(text, sourceLang, targetLang string, history [][2]string, glossary [][2]string) string {
	src := plamoLangCode(sourceLang)
	tgt := plamoLangCode(targetLang)
	inputTag := "<|plamo:tag|>input"
	if src != "" {
		inputTag += "<|plamo:key|>lang<|plamo:val|>" + src
	}
	outputTag := "<|plamo:tag|>output<|plamo:key|>lang<|plamo:val|>" + tgt
	var b strings.Builder
	b.WriteString("<|plamo:tag|>dataset<|plamo:msg|>translation")
	for _, pair := range history {
		if pair[0] == "" || pair[1] == "" {
			continue
		}
		b.WriteString(inputTag)
		b.WriteString("<|plamo:msg|>")
		b.WriteString(escapePlamoText(pair[0]))
		b.WriteString(outputTag)
		b.WriteString("<|plamo:msg|>")
		b.WriteString(escapePlamoText(pair[1]))
	}
	if len(glossary) > 0 {
		b.WriteString("<|plamo:tag|>glossary")
		for _, rule := range glossary {
			if rule[0] == "" || rule[1] == "" {
				continue
			}
			b.WriteString("<|plamo:index|>")
			b.WriteString(escapePlamoText(rule[0]))
			b.WriteString("<|plamo:item|>")
			b.WriteString(escapePlamoText(rule[1]))
		}
	}
	b.WriteString(inputTag)
	b.WriteString("<|plamo:msg|>")
	b.WriteString(escapePlamoText(text))
	b.WriteString(outputTag)
	b.WriteString("<|plamo:msg|>")
	return b.String()
}

func cleanPlamoReply(reply string) string {
	value := strings.TrimSpace(reply)
	for _, marker := range []string{"<|plamo:tag|>", "<|plamo:bos|>"} {
		if i := strings.Index(value, marker); i >= 0 {
			value = value[:i]
		}
	}
	return strings.TrimSpace(value)
}

// Completion calls the OpenAI-compatible /completions endpoint of a local
// server with a raw prompt, which is what PLaMo translation models need.
func (c *Client) Completion(ctx context.Context, prompt string, maxTokens int, stop []string) (string, error) {
	if c.BaseURL == "" {
		return "", fmt.Errorf("translate: 未填写接口地址")
	}
	body := map[string]any{
		"model":       c.Model,
		"prompt":      prompt,
		"max_tokens":  maxTokens,
		"temperature": 0,
		"top_p":       1,
		"stream":      false,
		"stop":        stop,
	}
	data, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("translate: 编码请求失败：%w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/completions", bytes.NewReader(data))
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
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", fmt.Errorf("translate: 读取响应失败：%w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return "", fmt.Errorf("translate: 接口返回 %d：%s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Choices []struct {
			Text string `json:"text"`
		} `json:"choices"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return "", fmt.Errorf("translate: 解析响应失败：%w", err)
	}
	if out.Error != nil && out.Error.Message != "" {
		return "", fmt.Errorf("translate: 接口报错：%s", out.Error.Message)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("translate: 接口没有返回内容")
	}
	return out.Choices[0].Text, nil
}

// translatePLaMoCues drives a PLaMo model sentence by sentence with
// PFML3 prompts, keeping up to four prior pairs as context. A sentence
// that still fails after three tries becomes "(Failed)原文", as the fork
// does, so one bad line does not lose the whole run.
func translatePLaMoCues(ctx context.Context, c *Client, cues []subtitle.Cue, o Options, progress func(done, total int)) error {
	glossary := make([][2]string, 0, len(o.Dict.Glossary))
	for _, rule := range o.Dict.Glossary {
		glossary = append(glossary, [2]string{rule.From, rule.To})
	}
	var history [][2]string
	total := len(cues)
	for i := range cues {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		src := o.Dict.ApplyPre(cues[i].Text)
		prompt := BuildPFML3Prompt(src, o.SourceLanguage, o.TargetLanguage, history, glossary)
		maxTokens := len([]rune(src))*4 + 32
		if maxTokens < 64 {
			maxTokens = 64
		}
		var translated string
		for attempt := 0; attempt < 3; attempt++ {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			reply, err := c.Completion(ctx, prompt, maxTokens, []string{"<|plamo:tag|>", "<|plamo:bos|>"})
			if err == nil {
				translated = cleanPlamoReply(reply)
				if translated != "" {
					break
				}
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt+1) * 150 * time.Millisecond):
			}
		}
		if translated == "" {
			cues[i].Translation = "(Failed)" + cues[i].Text
		} else {
			cues[i].Translation = o.Dict.ApplyPost(translated)
			history = append(history, [2]string{src, translated})
			if len(history) > 4 {
				history = history[len(history)-4:]
			}
		}
		if progress != nil {
			progress(i+1, total)
		}
	}
	return nil
}
