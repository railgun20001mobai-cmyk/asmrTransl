package dict

import (
	"path/filepath"
	"testing"
)

func TestParseRules(t *testing.T) {
	rules := ParseRules("# 注释\n\nこんにちは=>你好\n世界\t世界\n名前=名字\n")
	if len(rules) != 3 {
		t.Fatalf("parsed %d rules, want 3", len(rules))
	}
	if rules[0].From != "こんにちは" || rules[0].To != "你好" {
		t.Fatalf("first rule %+v", rules[0])
	}
	if rules[1].From != "世界" || rules[1].To != "世界" {
		t.Fatalf("second rule %+v", rules[1])
	}
	if rules[2].To != "名字" {
		t.Fatalf("third rule %+v", rules[2])
	}
}

func TestParseRulesSkipsLinesWithoutSeparator(t *testing.T) {
	if got := ParseRules("没有分隔符\n"); len(got) != 0 {
		t.Fatalf("parsed %+v", got)
	}
}

func TestFormatRulesRoundTrip(t *testing.T) {
	rules := []Rule{{From: "a", To: "b"}, {From: "c", To: "d"}}
	back := ParseRules(FormatRules(rules))
	if len(back) != 2 || back[1].From != "c" || back[1].To != "d" {
		t.Fatalf("round trip gave %+v", back)
	}
}

func TestApply(t *testing.T) {
	set := Set{
		Pre:  []Rule{{From: "先生", To: "老师"}},
		Post: []Rule{{From: "你好吗", To: "你好"}},
	}
	if got := set.ApplyPre("先生，您好"); got != "老师，您好" {
		t.Fatalf("pre gave %q", got)
	}
	if got := set.ApplyPost("你好吗？"); got != "你好？" {
		t.Fatalf("post gave %q", got)
	}
}

func TestGlossaryText(t *testing.T) {
	set := Set{Glossary: []Rule{{From: "a", To: "b"}, {From: "", To: "c"}}}
	got := set.GlossaryText()
	if got != "a => b\n" {
		t.Fatalf("glossary %q", got)
	}
	if (Set{}).GlossaryText() != "" {
		t.Fatal("an empty glossary must write nothing")
	}
}

func TestStoreRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "dict")
	store := NewStore(dir)
	set, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(set.Glossary) != 0 || set.Prompt != "" {
		t.Fatalf("an empty store must load empty, got %+v", set)
	}
	set = Set{
		Glossary: []Rule{{From: "a", To: "b"}},
		Pre:      []Rule{{From: "c", To: "d"}},
		Post:     []Rule{{From: "e", To: "f"}},
		Prompt:   "语气口语化",
	}
	if err := store.Save(set); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Glossary) != 1 || got.Glossary[0].To != "b" || len(got.Pre) != 1 || len(got.Post) != 1 {
		t.Fatalf("loaded %+v", got)
	}
	if got.Prompt != "语气口语化" {
		t.Fatalf("prompt %q", got.Prompt)
	}
	if store.Dir() != dir {
		t.Fatalf("dir %q", store.Dir())
	}
}
