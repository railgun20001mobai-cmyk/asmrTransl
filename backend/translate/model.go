package translate

import (
	"path/filepath"
	"strings"
)

// nonReasoningHints name translation-specialist fine-tunes that answer
// directly and never write a thinking block. llama.cpp implements
// "thinking off" by pre-filling an empty thinking block in the chat
// template; those models then stop at the first token and return an empty
// translation. The request must leave the switch out for them.
var nonReasoningHints = []string{"sakura", "galtransl", "honyaku", "translate-gemma"}

// IsNonReasoningFinetune reports whether a model file name belongs to a
// translation fine-tune that should not receive a thinking switch.
func IsNonReasoningFinetune(model string) bool {
	name := strings.ToLower(strings.TrimSpace(model))
	for _, hint := range nonReasoningHints {
		if strings.Contains(name, hint) {
			return true
		}
	}
	return false
}

// baseName returns the file name of a model path without folders.
func baseName(model string) string {
	name := strings.ReplaceAll(strings.TrimSpace(model), `\`, "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}

// IsSakuraModel reports whether the model file is a Sakura translation
// model.
func IsSakuraModel(model string) bool {
	return strings.Contains(strings.ToLower(baseName(model)), "sakura")
}

// IsSakuraV2Model reports whether the model file is a Sakura v2.x series
// model (for example sakura-14b-qwen3-v2.0beta1-q6k.gguf). Those drop the
// system prompt and expect earlier turns as user(original)/assistant
// (translation) pairs.
func IsSakuraV2Model(model string) bool {
	name := strings.ToLower(baseName(model))
	if !strings.Contains(name, "sakura") {
		return false
	}
	for i := 0; ; {
		j := strings.Index(name[i:], "v2")
		if j < 0 {
			return false
		}
		j += i
		before := j == 0 || name[j-1] == '-' || name[j-1] == '_'
		after := j + 2
		afterOK := after == len(name) || name[after] == '-' || name[after] == '_' || name[after] == '.'
		if before && afterOK {
			return true
		}
		i = j + 2
	}
}

// IsPLaMoModel reports whether the model file is a PLaMo translation
// model. PLaMo is a translation specialist driven through /v1/completions
// with PFML3 prompts rather than chat messages.
func IsPLaMoModel(model string) bool {
	return strings.Contains(strings.ToLower(baseName(model)), "plamo")
}

// UsesJSONLPrompt reports whether a local model family needs the compact
// JSONL prompt instead of the numbered-line prompt: Hy-MT3 and
// TranslateGemma tend to emit empty output or format noise otherwise.
func UsesJSONLPrompt(model string) bool {
	name := strings.ToLower(baseName(model))
	return strings.Contains(name, "hy-mt3") || strings.Contains(name, "translategemma")
}

// ModelBaseName is the file name of a model, for logging and matching.
func ModelBaseName(model string) string { return filepath.Base(baseName(model)) }
