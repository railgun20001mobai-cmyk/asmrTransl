// Package subtitle reads and writes the subtitle files the app works with.
package subtitle

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Cue is one subtitle line: when it shows, what was said and, once
// translated, what it says in the target language.
type Cue struct {
	Index       int
	Start       time.Duration
	End         time.Duration
	Text        string
	Translation string
}

// Content is which text of a cue an output file holds.
type Content int

// The three kinds of output.
const (
	// ContentOriginal writes the transcribed text only.
	ContentOriginal Content = iota
	// ContentTranslated writes the translation only.
	ContentTranslated
	// ContentBilingual writes both, the original first.
	ContentBilingual
)

// ParseContent names a content kind: "original", "translated" or
// "bilingual".
func ParseContent(name string) Content {
	switch name {
	case "translated":
		return ContentTranslated
	case "bilingual":
		return ContentBilingual
	default:
		return ContentOriginal
	}
}

var srtTime = regexp.MustCompile(`^(\d+):(\d{2}):(\d{2})[,.](\d{1,3})$`)

// ParseSRTTimestamp reads a timestamp such as 00:01:02,500.
func ParseSRTTimestamp(s string) (time.Duration, error) {
	s = strings.TrimSpace(s)
	m := srtTime.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("subtitle: bad timestamp %q", s)
	}
	h, _ := strconv.Atoi(m[1])
	mi, _ := strconv.Atoi(m[2])
	se, _ := strconv.Atoi(m[3])
	ms, _ := strconv.Atoi(m[4])
	for len(m[4]) < 3 {
		ms *= 10
	}
	return time.Duration(h)*time.Hour + time.Duration(mi)*time.Minute +
		time.Duration(se)*time.Second + time.Duration(ms)*time.Millisecond, nil
}

// FormatSRTTimestamp writes a timestamp such as 00:01:02,500.
func FormatSRTTimestamp(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := d.Milliseconds()
	ms := total % 1000
	total /= 1000
	s := total % 60
	total /= 60
	m := total % 60
	h := total / 60
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}

// FormatLRCTimestamp writes a timestamp such as 01:02.500.
func FormatLRCTimestamp(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := d.Milliseconds()
	ms := total % 1000
	total /= 1000
	s := total % 60
	m := total / 60
	return fmt.Sprintf("%02d:%02d.%03d", m, s, ms)
}

// ParseSRT reads SRT text. Cues keep their order and get new indexes.
func ParseSRT(text string) ([]Cue, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	blocks := strings.Split(text, "\n\n")
	var cues []Cue
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
			continue
		}
		// The first line is the index when it is a number; some writers
		// leave it out.
		if _, err := strconv.Atoi(strings.TrimSpace(lines[0])); err == nil && len(lines) > 1 {
			lines = lines[1:]
		}
		if len(lines) == 0 {
			continue
		}
		arrow := strings.Index(lines[0], "-->")
		if arrow < 0 {
			continue
		}
		start, err := ParseSRTTimestamp(lines[0][:arrow])
		if err != nil {
			return nil, err
		}
		endText := strings.TrimSpace(lines[0][arrow+3:])
		if sp := strings.IndexAny(endText, " \t"); sp > 0 {
			endText = endText[:sp]
		}
		end, err := ParseSRTTimestamp(endText)
		if err != nil {
			return nil, err
		}
		body := strings.TrimSpace(strings.Join(lines[1:], "\n"))
		cues = append(cues, Cue{Start: start, End: end, Text: body})
	}
	Renumber(cues)
	return cues, nil
}

// ParseVTT reads WebVTT text as cues.
func ParseVTT(text string) ([]Cue, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var cues []Cue
	var lines []string
	flush := func() error {
		if len(lines) == 0 {
			return nil
		}
		defer func() { lines = nil }()
		arrow := -1
		for i, l := range lines {
			if strings.Contains(l, "-->") {
				arrow = i
				break
			}
		}
		if arrow < 0 {
			return nil
		}
		parts := strings.SplitN(lines[arrow], "-->", 2)
		start, err := ParseSRTTimestamp(strings.TrimSpace(parts[0]))
		if err != nil {
			return err
		}
		endText := strings.TrimSpace(parts[1])
		if sp := strings.IndexAny(endText, " \t"); sp > 0 {
			endText = endText[:sp]
		}
		end, err := ParseSRTTimestamp(endText)
		if err != nil {
			return err
		}
		body := strings.TrimSpace(strings.Join(lines[arrow+1:], "\n"))
		cues = append(cues, Cue{Start: start, End: end, Text: body})
		return nil
	}
	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" {
			if err := flush(); err != nil {
				return nil, err
			}
			continue
		}
		if strings.HasPrefix(line, "WEBVTT") || strings.HasPrefix(line, "NOTE") {
			continue
		}
		lines = append(lines, line)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if err := flush(); err != nil {
		return nil, err
	}
	Renumber(cues)
	return cues, nil
}

// ParseLRC reads LRC text. A line without a timestamp is ignored.
func ParseLRC(text string) ([]Cue, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	var cues []Cue
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		end := strings.Index(line, "]")
		if end < 0 {
			continue
		}
		stamp := line[1:end]
		body := strings.TrimSpace(line[end+1:])
		parts := strings.Split(stamp, ":")
		if len(parts) != 2 {
			continue
		}
		minutes, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		secParts := strings.SplitN(parts[1], ".", 2)
		seconds, err := strconv.Atoi(secParts[0])
		if err != nil {
			continue
		}
		ms := 0
		if len(secParts) == 2 {
			frac := secParts[1]
			for len(frac) < 3 {
				frac += "0"
			}
			ms, _ = strconv.Atoi(frac[:3])
		}
		start := time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second + time.Duration(ms)*time.Millisecond
		cues = append(cues, Cue{Start: start, End: start, Text: body})
	}
	Sort(cues)
	for i := range cues {
		if i+1 < len(cues) {
			cues[i].End = cues[i+1].Start
		} else {
			cues[i].End = cues[i].Start + 3*time.Second
		}
	}
	Renumber(cues)
	return cues, nil
}

// ReadFile reads a subtitle file by its extension: .srt, .vtt, .lrc or
// plain text, which becomes one cue per non-empty line.
func ReadFile(path string) ([]Cue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("subtitle: read %s: %w", path, err)
	}
	text, _, _ := DecodeText(data)
	switch strings.ToLower(filepathExt(path)) {
	case ".srt":
		return ParseSRT(text)
	case ".vtt":
		return ParseVTT(text)
	case ".lrc":
		return ParseLRC(text)
	default:
		var cues []Cue
		at := time.Duration(0)
		for _, line := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			cues = append(cues, Cue{Start: at, End: at + 3*time.Second, Text: line})
			at += 3 * time.Second
		}
		Renumber(cues)
		return cues, nil
	}
}

func filepathExt(path string) string {
	if i := strings.LastIndex(path, "."); i >= 0 {
		return path[i:]
	}
	return ""
}

// Sort orders cues by their start time.
func Sort(cues []Cue) {
	sort.SliceStable(cues, func(i, j int) bool { return cues[i].Start < cues[j].Start })
}

// Renumber gives cues the indexes 1..n.
func Renumber(cues []Cue) {
	for i := range cues {
		cues[i].Index = i + 1
	}
}

// Shift moves every cue later by offset.
func Shift(cues []Cue, offset time.Duration) {
	for i := range cues {
		cues[i].Start += offset
		cues[i].End += offset
	}
}

func cueText(c Cue, content Content) string {
	switch content {
	case ContentTranslated:
		if c.Translation == "" {
			return c.Text
		}
		return c.Translation
	case ContentBilingual:
		if c.Translation == "" {
			return c.Text
		}
		return c.Text + "\n" + c.Translation
	default:
		return c.Text
	}
}

// WriteSRT returns the cues as SRT text.
func WriteSRT(cues []Cue, content Content) string {
	var b strings.Builder
	for i, c := range cues {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, FormatSRTTimestamp(c.Start), FormatSRTTimestamp(c.End), cueText(c, content))
	}
	return b.String()
}

// WriteLRC returns the cues as LRC text. A bilingual file writes the
// original and the translation as two lines of the same timestamp.
func WriteLRC(cues []Cue, content Content) string {
	var b strings.Builder
	for _, c := range cues {
		stamp := FormatLRCTimestamp(c.Start)
		switch content {
		case ContentBilingual:
			if c.Translation == "" {
				fmt.Fprintf(&b, "[%s] %s\n", stamp, c.Text)
				continue
			}
			fmt.Fprintf(&b, "[%s] %s\n[%s] %s\n", stamp, c.Text, stamp, c.Translation)
		default:
			fmt.Fprintf(&b, "[%s] %s\n", stamp, cueText(c, content))
		}
	}
	return b.String()
}

// Write returns the cues in the given format.
func Write(cues []Cue, format string, content Content) string {
	if format == "lrc" {
		return WriteLRC(cues, content)
	}
	return WriteSRT(cues, content)
}

// Save writes the cues to path in the given format.
func Save(path, format string, cues []Cue, content Content) error {
	if err := os.WriteFile(path, []byte(Write(cues, format, content)), 0o644); err != nil {
		return fmt.Errorf("subtitle: write %s: %w", path, err)
	}
	return nil
}
