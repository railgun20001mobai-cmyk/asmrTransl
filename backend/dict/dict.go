// Package dict keeps the user's translation aids: a glossary the model is
// told about, replacements applied before a text is sent, corrections
// applied to what comes back, and the extra prompt.
package dict

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Rule replaces From with To.
type Rule struct {
	From string
	To   string
}

// Set is everything the dictionary holds.
type Set struct {
	Glossary []Rule
	Pre      []Rule
	Post     []Rule
	Prompt   string
}

// ParseRules reads rules from text, one per line, as "from=>to",
// "from=to" or "from<TAB>to". Blank lines and lines starting with # are
// left out.
func ParseRules(text string) []Rule {
	var rules []Rule
	for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		from, to, ok := splitRule(line)
		if !ok {
			continue
		}
		rules = append(rules, Rule{From: from, To: to})
	}
	return rules
}

func splitRule(line string) (string, string, bool) {
	if i := strings.Index(line, "=>"); i >= 0 {
		return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+2:]), true
	}
	if i := strings.Index(line, "\t"); i >= 0 {
		return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
	}
	if i := strings.Index(line, "="); i >= 0 {
		return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]), true
	}
	return "", "", false
}

// FormatRules writes rules as text, one "from=>to" per line.
func FormatRules(rules []Rule) string {
	var b strings.Builder
	for _, r := range rules {
		fmt.Fprintf(&b, "%s=>%s\n", r.From, r.To)
	}
	return b.String()
}

func apply(rules []Rule, text string) string {
	for _, r := range rules {
		if r.From == "" {
			continue
		}
		text = strings.ReplaceAll(text, r.From, r.To)
	}
	return text
}

// ApplyPre applies the replacements that run before a text is translated.
func (s Set) ApplyPre(text string) string { return apply(s.Pre, text) }

// ApplyPost applies the corrections that run on a translation.
func (s Set) ApplyPost(text string) string { return apply(s.Post, text) }

// GlossaryText returns the glossary as lines the model can read, or an
// empty string when there is none.
func (s Set) GlossaryText() string {
	var b strings.Builder
	for _, r := range s.Glossary {
		if r.From == "" {
			continue
		}
		fmt.Fprintf(&b, "%s => %s\n", r.From, r.To)
	}
	return b.String()
}

// Store keeps a Set in a directory, one file per part.
type Store struct {
	dir string
}

// NewStore returns the store of the dictionary files in dir.
func NewStore(dir string) *Store { return &Store{dir: dir} }

// Dir is the directory the files are in.
func (s *Store) Dir() string { return s.dir }

func (s *Store) file(name string) string { return filepath.Join(s.dir, name) }

func (s *Store) read(name string) (string, error) {
	data, err := os.ReadFile(s.file(name))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", fmt.Errorf("dict: read %s: %w", name, err)
	}
	return string(data), nil
}

// Load reads the dictionary. Missing files read as empty.
func (s *Store) Load() (Set, error) {
	var set Set
	glossary, err := s.read("glossary.txt")
	if err != nil {
		return set, err
	}
	pre, err := s.read("pre.txt")
	if err != nil {
		return set, err
	}
	post, err := s.read("post.txt")
	if err != nil {
		return set, err
	}
	prompt, err := s.read("prompt.txt")
	if err != nil {
		return set, err
	}
	set.Glossary = ParseRules(glossary)
	set.Pre = ParseRules(pre)
	set.Post = ParseRules(post)
	set.Prompt = strings.TrimSpace(prompt)
	return set, nil
}

// Save writes the dictionary, replacing the files.
func (s *Store) Save(set Set) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return fmt.Errorf("dict: create %s: %w", s.dir, err)
	}
	files := map[string]string{
		"glossary.txt": FormatRules(set.Glossary),
		"pre.txt":      FormatRules(set.Pre),
		"post.txt":     FormatRules(set.Post),
		"prompt.txt":   set.Prompt,
	}
	for name, text := range files {
		if err := os.WriteFile(s.file(name), []byte(text), 0o644); err != nil {
			return fmt.Errorf("dict: write %s: %w", name, err)
		}
	}
	return nil
}
