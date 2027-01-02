package subtitle

import (
	"encoding/binary"
	"os"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// tailSlack is how close to the end of a line a UTF-8 error must be to
// count as a truncated character. CrispASR's byte-level tokenizer can
// stop in the middle of a character at the end of a line; damage further
// inside the line is not a truncation.
const tailSlack = 4

// repairUTF8Line trims an incomplete UTF-8 sequence at the end of one
// line. It returns the original slice when the line is valid or damaged
// away from the end.
func repairUTF8Line(raw []byte) ([]byte, bool) {
	if utf8.Valid(raw) {
		return raw, false
	}
	// Find the first invalid byte.
	bad := len(raw)
	for i := 0; i < len(raw); {
		r, size := utf8.DecodeRune(raw[i:])
		if r == utf8.RuneError && size == 1 {
			bad = i
			break
		}
		i += size
	}
	if bad < len(raw)-tailSlack {
		return raw, false
	}
	for cut := 1; cut <= 3 && cut < len(raw); cut++ {
		head := raw[:len(raw)-cut]
		if utf8.Valid(head) {
			return head, true
		}
	}
	return raw, false
}

func decodeUTF8WithRepair(data []byte) (string, int, bool) {
	lines := strings.Split(string(data), "\n")
	repaired := 0
	for i, line := range lines {
		body := []byte(line)
		cr := false
		if len(body) > 0 && body[len(body)-1] == '\r' {
			body = body[:len(body)-1]
			cr = true
		}
		fixed, changed := repairUTF8Line(body)
		if changed {
			repaired++
			line = string(fixed)
			if cr {
				line += "\r"
			}
			lines[i] = line
		}
	}
	text := strings.Join(lines, "\n")
	if !utf8.ValidString(text) {
		return "", repaired, false
	}
	return text, repaired, true
}

// undoDoubleEncoding turns a UTF-8 string that was decoded as latin-1
// back into the original text.
func undoDoubleEncoding(text string) string {
	raw := make([]byte, 0, len(text))
	for _, r := range text {
		if r > 0xFF {
			return text
		}
		raw = append(raw, byte(r))
	}
	if !utf8.Valid(raw) {
		return text
	}
	return string(raw)
}

// looksDoubleEncoded detects the classic UTF-8-read-as-latin-1 signature:
// C1 control characters (U+0080..U+009F) or a run of "ã"/"Â" bytes. Real
// Japanese or Chinese subtitles never contain those.
func looksDoubleEncoded(text string) bool {
	controls := 0
	for _, r := range text {
		if r >= 0x80 && r <= 0x9f {
			controls++
		}
	}
	if controls >= 2 {
		return true
	}
	return controls >= 1 && (strings.ContainsRune(text, 'ã') || strings.ContainsRune(text, 'Â'))
}

func maybeUndoDoubleEncoding(text string) string {
	if !looksDoubleEncoded(text) {
		return text
	}
	restored := undoDoubleEncoding(text)
	if restored != text && !looksDoubleEncoded(restored) {
		return restored
	}
	return text
}

// DecodeStreamLine decodes one line captured from a child process. It
// never fails: truncated tails are trimmed before legacy encodings are
// tried, so a cut multibyte character does not turn the line into latin-1
// mojibake.
func DecodeStreamLine(data []byte) string {
	if utf8.Valid(data) {
		return maybeUndoDoubleEncoding(string(data))
	}
	if fixed, changed := repairUTF8Line(data); changed && utf8.Valid(fixed) {
		return maybeUndoDoubleEncoding(string(fixed))
	}
	if text, _, ok := decodeLegacy(data); ok {
		return text
	}
	return strings.ToValidUTF8(maybeUndoDoubleEncoding(string(data)), "\uFFFD")
}

// DecodeText decodes subtitle bytes and returns the text, the detected
// encoding and how many lines had a truncated UTF-8 tail repaired. It
// never errors: an unusable file yields replacement characters so one bad
// byte cannot abort a whole batch.
func DecodeText(data []byte) (text, encoding string, repaired int) {
	// UTF-16 with BOM.
	if len(data) >= 2 && ((data[0] == 0xFF && data[1] == 0xFE) || (data[0] == 0xFE && data[1] == 0xFF)) {
		var order binary.ByteOrder = binary.LittleEndian
		start := 2
		if data[0] == 0xFE && data[1] == 0xFF {
			order = binary.BigEndian
		}
		units := make([]uint16, 0, (len(data)-start)/2)
		for i := start; i+1 < len(data); i += 2 {
			units = append(units, order.Uint16(data[i:i+2]))
		}
		return string(utf16.Decode(units)), "utf-16", 0
	}
	// UTF-8 with optional BOM.
	trimmed := data
	if len(trimmed) >= 3 && trimmed[0] == 0xEF && trimmed[1] == 0xBB && trimmed[2] == 0xBF {
		trimmed = trimmed[3:]
	}
	if utf8.Valid(trimmed) {
		return maybeUndoDoubleEncoding(string(trimmed)), "utf-8", 0
	}
	if fixed, count, ok := decodeUTF8WithRepair(trimmed); ok {
		return maybeUndoDoubleEncoding(fixed), "utf-8", count
	}
	if text, enc, ok := decodeLegacy(trimmed); ok {
		return text, enc, 0
	}
	text = strings.ToValidUTF8(string(trimmed), "\uFFFD")
	return text, "utf-8", strings.Count(text, "\uFFFD")
}

// repairUTF8File rewrites path as valid UTF-8 when it is not already.
// It reports whether the file changed.
func repairUTF8File(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	if utf8.Valid(raw) && !strings.HasPrefix(string(raw), "\ufeff") {
		return false
	}
	text, _, _ := DecodeText(raw)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return false
	}
	return true
}
