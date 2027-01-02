package translate

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

// anchorFor gives a deterministic three-character anchor for a line of a
// batch. The JSONL prompt asks the model to copy it verbatim so replies
// can be matched even if ids get shuffled.
func anchorFor(i int) string {
	const digits = "0123456789abcdefghijklmnopqrstuvwxyz"
	if i < 0 {
		i = 0
	}
	return "k" + string(digits[(i/36)%36]) + string(digits[i%36])
}

type jsonlInputLine struct {
	ID  int    `json:"id"`
	Src string `json:"src"`
}

// jsonlPrompt is the compact prompt for Hy-MT3 and TranslateGemma. Their
// chat templates handle JSONL far better than the numbered-line prompt,
// which otherwise yields empty replies or format noise.
func jsonlPrompt(o Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "你是专业的字幕翻译引擎。请把下面 JSONL 中每行 JSON 的 src 翻译成%s，输出翻译后的 JSONL。\n\n", LanguageName(o.TargetLanguage))
	b.WriteString("严格遵守：\n")
	b.WriteString("1. 每行以输入中相同的 3 位锚点加竖线开头，例如 k00|；\n")
	b.WriteString("2. 每行 JSON 必须包含整数 \"id\"（与输入相同）和字符串 \"dst\"（译文）；\n")
	b.WriteString("3. 键名只能是 id / dst，禁止输出 src 字段；\n")
	b.WriteString("4. 不要输出任何解释或 markdown 代码块标记。\n")
	b.WriteString("示例（仅示意格式）：k00|{\"id\": 1, \"dst\": \"译文示例\"}\n")
	if g := o.Dict.GlossaryText(); g != "" {
		b.WriteString("\n术语表（请严格采用）：\n")
		b.WriteString(g)
		b.WriteString("\n")
	}
	if p := strings.TrimSpace(o.Dict.Prompt); p != "" {
		b.WriteString("\n补充要求：\n")
		b.WriteString(p)
		b.WriteString("\n")
	}
	b.WriteString("\n待翻译的 JSONL：\n")
	return b.String()
}

func jsonlInput(part []subtitle.Cue, o Options) string {
	var b strings.Builder
	for i, cue := range part {
		payload, _ := json.Marshal(jsonlInputLine{ID: i + 1, Src: o.Dict.ApplyPre(cue.Text)})
		fmt.Fprintf(&b, "%s|%s\n", anchorFor(i), payload)
	}
	return b.String()
}

func jsonlMessages(o Options, content string) []Message {
	return []Message{{Role: "user", Content: jsonlPrompt(o) + content}}
}

// parseJSONLReply reads anchor|{"id":N,"dst":"..."} lines. It returns a
// map from 1-based line number to the translation text.
func parseJSONLReply(reply string, part []subtitle.Cue) (map[int]string, bool) {
	out := map[int]string{}
	for _, raw := range strings.Split(strings.ReplaceAll(reply, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "```") {
			continue
		}
		bar := strings.Index(line, "|")
		if bar < 0 {
			continue
		}
		anchor := strings.TrimSpace(line[:bar])
		obj := strings.TrimSpace(line[bar+1:])
		start := strings.Index(obj, "{")
		end := strings.LastIndex(obj, "}")
		if start < 0 || end <= start {
			continue
		}
		var parsed struct {
			ID  int    `json:"id"`
			Dst string `json:"dst"`
		}
		if err := json.Unmarshal([]byte(obj[start:end+1]), &parsed); err != nil {
			continue
		}
		if parsed.ID < 1 || parsed.ID > len(part) {
			continue
		}
		if anchor != "" && anchor != anchorFor(parsed.ID-1) {
			continue
		}
		if strings.TrimSpace(parsed.Dst) == "" {
			continue
		}
		out[parsed.ID] = parsed.Dst
	}
	if len(out) != len(part) {
		return out, false
	}
	for i := 1; i <= len(part); i++ {
		if _, ok := out[i]; !ok {
			return out, false
		}
	}
	return out, true
}
