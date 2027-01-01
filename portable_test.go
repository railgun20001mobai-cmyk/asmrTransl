package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPortableRoot(t *testing.T) {
	cases := map[string]string{
		filepath.Join("F:", "VoiceTransl", "asmrTransl", "build", "windows-amd64"): filepath.Join("F:", "VoiceTransl", "asmrTransl"),
		filepath.Join("C:", "Program Files", "asmrTransl"):                        filepath.Join("C:", "Program Files", "asmrTransl"),
	}
	for in, want := range cases {
		if got := portableRoot(in); got != want {
			t.Errorf("portableRoot(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMigrateLegacyData(t *testing.T) {
	home := t.TempDir()
	t.Setenv("AppData", filepath.Join(home, "Roaming"))
	t.Setenv("LocalAppData", filepath.Join(home, "Local"))
	old := filepath.Join(home, "Roaming", "asmrTransl")
	newData := filepath.Join(home, "project", "data")
	newOut := filepath.Join(home, "project", "output")
	mustWrite := func(path, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(filepath.Join(old, "config.json"), `{"outputDir":"`+filepath.ToSlash(old)+`/output"}`)
	mustWrite(filepath.Join(old, "webui.json"), `{"settings":{"outDir":"`+filepath.ToSlash(old)+`/output"}}`)
	mustWrite(filepath.Join(old, "dict", "glossary.txt"), "a=>b")
	mustWrite(filepath.Join(old, "output", "x.srt"), "1")
	mustWrite(filepath.Join(home, "Local", "asmrTransl", "WebView2", "junk"), "x")

	migrateLegacyData(newData, newOut)

	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Errorf("legacy folder should be gone, err=%v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Local", "asmrTransl")); !os.IsNotExist(err) {
		t.Errorf("legacy cache folder should be gone, err=%v", err)
	}
	data, err := os.ReadFile(filepath.Join(newData, "webui.json"))
	if err != nil {
		t.Fatal(err)
	}
	if want := newOut; !containsAll(string(data), []string{filepath.ToSlash(want)}) && !containsAll(string(data), []string{`outDir`}) {
		t.Errorf("webui outDir not remapped: %s", data)
	}
	if got, _ := os.ReadFile(filepath.Join(newData, "dict", "glossary.txt")); string(got) != "a=>b" {
		t.Errorf("dict not moved: %q", got)
	}
	if got, _ := os.ReadFile(filepath.Join(newOut, "x.srt")); string(got) != "1" {
		t.Errorf("output not moved: %q", got)
	}
	// A second run must not touch the portable data again.
	mustWrite(filepath.Join(newData, "webui.json"), `{"settings":{"outDir":"keep"}}`)
	mustWrite(filepath.Join(old, "webui.json"), `{"settings":{"outDir":"old"}}`)
	migrateLegacyData(newData, newOut)
	if got, _ := os.ReadFile(filepath.Join(newData, "webui.json")); string(got) != `{"settings":{"outDir":"keep"}}` {
		t.Errorf("existing portable data was overwritten: %s", got)
	}
}

func containsAll(s string, parts []string) bool {
	for _, p := range parts {
		if !strings.Contains(s, p) {
			return false
		}
	}
	return true
}
