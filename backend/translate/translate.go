package translate

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/dict"
	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

// Options is what a translation run needs besides the client.
type Options struct {
	SourceLanguage string
	TargetLanguage string
	BatchSize      int
	Temperature    float64
	// Concurrency is how many batches are sent at once; 0 or 1 sends
	// them one after another.
	Concurrency int
	Dict        dict.Set
}

// LanguageName gives a language code the name used in the prompt.
func LanguageName(code string) string {
	switch strings.ToLower(strings.TrimSpace(code)) {
	case "zh", "zh-cn", "zh-hans":
		return "简体中文"
	case "zh-tw", "zh-hant":
		return "繁體中文"
	case "ja":
		return "日语"
	case "en":
		return "英语"
	case "ko":
		return "韩语"
	case "ru":
		return "俄语"
	case "fr":
		return "法语"
	default:
		return code
	}
}

func systemPrompt(o Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "你是专业的字幕翻译。请把用户给出的每一行%s翻译为%s。\n", LanguageName(o.SourceLanguage), LanguageName(o.TargetLanguage))
	b.WriteString("只输出译文，每行以“序号. ”开头，行数必须与输入完全一致，不要输出任何解释或额外内容。\n")
	if g := o.Dict.GlossaryText(); g != "" {
		b.WriteString("术语表（请严格采用）：\n")
		b.WriteString(g)
	}
	if p := strings.TrimSpace(o.Dict.Prompt); p != "" {
		b.WriteString("\n补充要求：\n")
		b.WriteString(p)
		b.WriteString("\n")
	}
	return b.String()
}

var numbered = regexp.MustCompile(`^\s*(\d+)\s*[\.\)、：:]\s*(.*)$`)

// parseReply reads a reply of numbered lines into a map of index to text.
// Lines without a number are appended to the line before them.
func parseReply(reply string, count int) (map[int]string, bool) {
	out := map[int]string{}
	last := -1
	for _, line := range strings.Split(strings.ReplaceAll(reply, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if m := numbered.FindStringSubmatch(line); m != nil {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				continue
			}
			out[n] = strings.TrimSpace(m[2])
			last = n
			continue
		}
		if last > 0 {
			out[last] = strings.TrimSpace(out[last] + " " + strings.TrimSpace(line))
		}
	}
	if len(out) != count {
		return out, false
	}
	for i := 1; i <= count; i++ {
		if _, ok := out[i]; !ok {
			return out, false
		}
	}
	return out, true
}

// promptMessages builds the messages for one batch. Sakura v2 models do
// not take a system message, so the instructions and input share one user
// message; every other model keeps system + user.
func promptMessages(c *Client, o Options, content string) []Message {
	sys := systemPrompt(o)
	if IsSakuraV2Model(c.Model) {
		return []Message{{Role: "user", Content: sys + "\n\n" + content}}
	}
	return []Message{
		{Role: "system", Content: sys},
		{Role: "user", Content: content},
	}
}

// usesPLaMo reports whether the client should drive a PLaMo translation
// model through /completions with PFML3 prompts.
func (c *Client) usesPLaMo() bool {
	return strings.EqualFold(c.Backend, "plamo") || IsPLaMoModel(c.Model)
}

// TranslateCues translates the cues in place, filling Translation. It
// calls progress after each batch with how many cues are done.
func TranslateCues(ctx context.Context, c *Client, cues []subtitle.Cue, o Options, progress func(done, total int)) error {
	if len(cues) == 0 {
		return nil
	}
	if c.usesPLaMo() {
		return translatePLaMoCues(ctx, c, cues, o, progress)
	}
	batch := o.BatchSize
	if batch < 1 {
		batch = 8
	}
	workers := o.Concurrency
	if workers < 1 {
		workers = 1
	}
	jsonl := UsesJSONLPrompt(c.Model)
	total := len(cues)

	var doneMu sync.Mutex
	done := 0
	translateRange := func(start, end int) error {
		part := cues[start:end]
		lines, ok, err := translatePart(ctx, c, o, part, jsonl)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("translate: 模型返回的译文行数不对（需要 %d 行）", len(part))
		}
		for i := range part {
			part[i].Translation = o.Dict.ApplyPost(lines[i+1])
		}
		doneMu.Lock()
		done += len(part)
		now := done
		doneMu.Unlock()
		if progress != nil {
			progress(now, total)
		}
		return nil
	}

	// The page's "并发翻译" setting: each batch is independent, so several
	// can be in flight while the serial setting sends them one by one.
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once
	for start := 0; start < total; start += batch {
		if runCtx.Err() != nil {
			break
		}
		end := start + batch
		if end > total {
			end = total
		}
		sem <- struct{}{}
		if runCtx.Err() != nil {
			<-sem
			break
		}
		wg.Add(1)
		go func(start, end int) {
			defer wg.Done()
			defer func() { <-sem }()
			if err := translateRange(start, end); err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
			}
		}(start, end)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	return runCtx.Err()
}

// translatePart sends one batch and parses the reply, retrying once with
// the numbering spelled out again before giving up.
func translatePart(ctx context.Context, c *Client, o Options, part []subtitle.Cue, jsonl bool) (map[int]string, bool, error) {
	if jsonl {
		content := jsonlInput(part, o)
		msgs := jsonlMessages(o, content)
		reply, err := c.Chat(ctx, msgs, o.Temperature)
		if err != nil {
			return nil, false, err
		}
		lines, ok := parseJSONLReply(reply, part)
		if ok {
			return lines, true, nil
		}
		retry := append(append([]Message{}, msgs...),
			Message{Role: "assistant", Content: reply},
			Message{Role: "user", Content: fmt.Sprintf("上一条回复不符合要求。请重新输出 %d 行，每行严格为：锚点|{\"id\":序号,\"dst\":\"译文\"}，序号从 1 到 %d。", len(part), len(part))},
		)
		reply, rerr := c.Chat(ctx, retry, o.Temperature)
		if rerr != nil {
			return nil, false, rerr
		}
		lines, ok = parseJSONLReply(reply, part)
		if !ok {
			return nil, false, fmt.Errorf("translate: 模型返回的译文行数不对（需要 %d 行）：%s", len(part), strings.TrimSpace(reply))
		}
		return lines, true, nil
	}

	var b strings.Builder
	for i, cue := range part {
		fmt.Fprintf(&b, "%d. %s\n", i+1, o.Dict.ApplyPre(cue.Text))
	}
	msgs := promptMessages(c, o, b.String())
	reply, err := c.Chat(ctx, msgs, o.Temperature)
	if err != nil {
		return nil, false, err
	}
	lines, ok := parseReply(reply, len(part))
	if ok {
		return lines, true, nil
	}
	if IsSakuraV2Model(c.Model) {
		// v2 expects paired user/assistant history; retry with a fresh
		// single user message instead of an unmatched correction turn.
		msgs = []Message{{Role: "user", Content: systemPrompt(o) + "\n\n" + b.String() +
			fmt.Sprintf("\n\n上一条回复格式不对。请重新输出 %d 行，每行以“序号. ”开头，序号从 1 到 %d。", len(part), len(part))}}
	} else {
		msgs = append(append([]Message{}, msgs...),
			Message{Role: "assistant", Content: reply},
			Message{Role: "user", Content: fmt.Sprintf("上一条回复的格式不对。请重新输出 %d 行，每行以“序号. ”开头，序号从 1 到 %d。", len(part), len(part))},
		)
	}
	retry, rerr := c.Chat(ctx, msgs, o.Temperature)
	if rerr != nil {
		return nil, false, rerr
	}
	lines, ok = parseReply(retry, len(part))
	if !ok {
		return nil, false, fmt.Errorf("translate: 模型返回的译文行数不对（需要 %d 行）：%s", len(part), strings.TrimSpace(reply))
	}
	return lines, true, nil
}

// TranslateText translates one text, for the connection test.
func TranslateText(ctx context.Context, c *Client, text string, o Options) (string, error) {
	cues := []subtitle.Cue{{Text: text}}
	if err := TranslateCues(ctx, c, cues, o, nil); err != nil {
		return "", err
	}
	return cues[0].Translation, nil
}
