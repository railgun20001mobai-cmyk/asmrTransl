package subtitle

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
)

const truncatedSRT = "1\r\n00:00:02,970 --> 00:00:12,970\r\nんちゅ…こっち、えへへ…そろそろ私も入れたい。\r\n\r\n" +
	"2\r\n00:00:13,690 --> 00:00:15,290\r\nびちゃびちゃビュービュー"

func TestDecodeTextRepairsTruncatedLineTail(t *testing.T) {
	broken := append([]byte(truncatedSRT), []byte("ー")[:len("ー")-1]...)
	broken = append(broken, []byte("\r\n\r\n")...)
	text, enc, repaired := DecodeText(broken)
	if enc != "utf-8" || repaired < 1 {
		t.Fatalf("encoding %q repaired %d", enc, repaired)
	}
	if !strings.Contains(text, "んちゅ…こっち") || !strings.Contains(text, "びちゃびちゃビュービュー") {
		t.Fatalf("text lost content: %q", text)
	}
	if strings.ContainsRune(text, utf8.RuneError) {
		t.Fatalf("repaired text still has replacement characters: %q", text)
	}
	if strings.Contains(text, "ビュービューー") {
		t.Fatalf("a truncated character must be dropped, not duplicated: %q", text)
	}
}

func TestDecodeTextKeepsValidUTF8(t *testing.T) {
	text, enc, repaired := DecodeText([]byte(truncatedSRT))
	if enc != "utf-8" || repaired != 0 || text != truncatedSRT {
		t.Fatalf("valid input changed: %q %q %d", text, enc, repaired)
	}
}

func TestDecodeTextGB18030OnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("legacy code pages are decoded through the Windows API")
	}
	// "你好，世界…\r\n" in GB18030/GBK.
	legacy := []byte{0xC4, 0xE3, 0xBA, 0xC3, 0xA3, 0xAC, 0xCA, 0xC0, 0xBD, 0xE7, 0xA1, 0xAD, '\r', '\n'}
	text, enc, _ := DecodeText(legacy)
	if enc != "gb18030" {
		t.Fatalf("encoding %q", enc)
	}
	if !strings.HasPrefix(text, "你好，世界…") {
		t.Fatalf("text %q", text)
	}
}

func TestReadFileParsesBrokenSRT(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "broken.srt")
	broken := append([]byte(truncatedSRT), []byte("ー")[:len("ー")-1]...)
	if err := os.WriteFile(path, append(broken, []byte("\r\n\r\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	cues, err := ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cues) != 2 || !strings.Contains(cues[0].Text, "んちゅ") {
		t.Fatalf("cues %+v", cues)
	}
}

func TestDecodeStreamLine(t *testing.T) {
	// UTF-8 "ななな" read as latin-1 once more and stored as UTF-8.
	raw := []byte("ななな")
	mojibake := make([]byte, 0, len(raw)*2)
	for _, b := range raw {
		mojibake = append(mojibake, []byte(string(rune(b)))...)
	}
	if got := DecodeStreamLine(mojibake); got != "ななな" {
		t.Fatalf("double encoded line decoded to %q", got)
	}
	if looksDoubleEncoded("こんにちは、いい天気ですね。") {
		t.Fatal("normal Japanese must not be mistaken for mojibake")
	}
	// A multibyte character cut at the end of a pipe read.
	cut := []byte("ビュー")
	cut = cut[:len(cut)-1]
	got := DecodeStreamLine(cut)
	if got != "ビュ" || strings.ContainsRune(got, utf8.RuneError) {
		t.Fatalf("cut line decoded to %q", got)
	}
	if runtime.GOOS == "windows" {
		if got := DecodeStreamLine([]byte{0xD6, 0xD0, 0xCE, 0xC4}); got != "中文" {
			t.Fatalf("GBK line decoded to %q", got)
		}
	}
}
