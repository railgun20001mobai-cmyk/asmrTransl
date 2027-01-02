package asr

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/railgun20001mobai-cmyk/asmrTransl/backend/subtitle"
)

// UsesCohereFix reports whether the selected backend or model needs the
// Cohere sentence-segmentation workaround: --split-on-punct produces
// single-character fragments on Japanese continuous text there.
func UsesCohereFix(backend, model string) bool {
	name := strings.ToLower(strings.TrimSpace(backend))
	if name == "cohere" || name == "cohere_v2" {
		return true
	}
	base := strings.ToLower(filepath.Base(strings.ReplaceAll(model, `\`, "/")))
	return strings.Contains(base, "cohere-transcribe")
}

var (
	sentenceEndRe  = regexp.MustCompile(`[。！？!?]+[」』”’）)\]]*$`)
	sentencePartRe = regexp.MustCompile(`[^。！？!?]*[。！？!?]+[」』”’）)\]]*|[^。！？!?]+$`)
	progressRe     = regexp.MustCompile(`(?i)progress\s*=\s*(\d+)\s*%`)
)

// ParseProgress extracts the percentage CrispASR prints with
// --print-progress ("progress =  42% (10/24 slices)").
func ParseProgress(line string) (int, bool) {
	m := progressRe.FindStringSubmatch(line)
	if m == nil {
		return 0, false
	}
	var n int
	for _, r := range m[1] {
		n = n*10 + int(r-'0')
	}
	if n < 0 {
		n = 0
	}
	if n > 100 {
		n = 100
	}
	return n, true
}

type wordOffsets struct {
	From float64 `json:"from"`
	To   float64 `json:"to"`
}

type fullWord struct {
	Text    string       `json:"text"`
	Offsets *wordOffsets `json:"offsets"`
	T0      *float64     `json:"t0"`
	T1      *float64     `json:"t1"`
}

type fullSegment struct {
	Text    string       `json:"text"`
	Offsets *wordOffsets `json:"offsets"`
	Words   []fullWord   `json:"words"`
}

type row struct {
	text       string
	start, end time.Duration
}

func wordTime(w fullWord, start bool) time.Duration {
	if w.Offsets != nil {
		ms := w.Offsets.From
		if !start {
			ms = w.Offsets.To
		}
		return seconds(ms / 1000.0)
	}
	v := w.T0
	if !start {
		v = w.T1
	}
	if v != nil {
		return seconds(*v / 100.0)
	}
	return 0
}

func seconds(v float64) time.Duration {
	if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return time.Duration(math.Round(v*1000)) * time.Millisecond
}

func runeLen(s string) int { return len([]rune(s)) }

// splitWordText splits one word's text at sentence punctuation,
// distributing its span by character count.
func splitWordText(text string, start, end time.Duration) []row {
	parts := sentencePartRe.FindAllString(text, -1)
	parts = nonEmpty(parts)
	if len(parts) <= 1 {
		return []row{{text: text, start: start, end: end}}
	}
	total := 0
	weights := make([]int, len(parts))
	for i, p := range parts {
		weights[i] = runeLen(p)
		if weights[i] < 1 {
			weights[i] = 1
		}
		total += weights[i]
	}
	duration := end - start
	if duration < 0 {
		duration = 0
	}
	out := make([]row, 0, len(parts))
	cur := start
	for i, part := range parts {
		pieceEnd := end
		if i < len(parts)-1 {
			pieceEnd = cur + time.Duration(float64(duration)*float64(weights[i])/float64(total))
		}
		out = append(out, row{text: part, start: cur, end: pieceEnd})
		cur = pieceEnd
	}
	return out
}

func nonEmpty(in []string) []string {
	out := in[:0]
	for _, s := range in {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

func groupSegment(seg fullSegment) []row {
	text := strings.TrimSpace(seg.Text)
	if len(seg.Words) == 0 {
		start, end := time.Duration(0), time.Duration(0)
		if seg.Offsets != nil {
			start = seconds(seg.Offsets.From / 1000.0)
			end = seconds(seg.Offsets.To / 1000.0)
		}
		rows := splitWordText(text, start, end)
		for i := range rows {
			rows[i].text = strings.TrimSpace(rows[i].text)
		}
		return filterRows(rows)
	}
	var pieces []row
	for _, w := range seg.Words {
		if w.Text == "" {
			continue
		}
		start, end := wordTime(w, true), wordTime(w, false)
		if end < start {
			end = start
		}
		pieces = append(pieces, splitWordText(w.Text, start, end)...)
	}
	var rows []row
	var current strings.Builder
	var curStart, curEnd time.Duration
	hasCurrent := false
	for _, piece := range pieces {
		if !hasCurrent {
			curStart = piece.start
			hasCurrent = true
		}
		current.WriteString(piece.text)
		curEnd = piece.end
		if sentenceEndRe.MatchString(strings.TrimRight(current.String(), " \t\r\n")) {
			text := strings.TrimSpace(current.String())
			if text != "" {
				rows = append(rows, row{text: text, start: curStart, end: curEnd})
			}
			current.Reset()
			hasCurrent = false
		}
	}
	if tail := strings.TrimSpace(current.String()); tail != "" {
		rows = append(rows, row{text: tail, start: curStart, end: curEnd})
	}
	if len(rows) == 0 && text != "" {
		start, end := time.Duration(0), time.Duration(0)
		if seg.Offsets != nil {
			start = seconds(seg.Offsets.From / 1000.0)
			end = seconds(seg.Offsets.To / 1000.0)
		}
		rows = append(rows, row{text: text, start: start, end: end})
	}
	return rows
}

func filterRows(rows []row) []row {
	out := rows[:0]
	for _, r := range rows {
		if strings.TrimSpace(r.text) != "" {
			out = append(out, r)
		}
	}
	return out
}

// segmentsFromFullJSON converts a CrispASR --output-json-full payload
// into sentence-level rows with monotonic, non-overlapping timings.
func segmentsFromFullJSON(data []byte) []row {
	var list []fullSegment
	var top struct {
		Transcription []fullSegment `json:"transcription"`
		Segments      []fullSegment `json:"segments"`
	}
	if json.Unmarshal(data, &list) != nil {
		if json.Unmarshal(data, &top) != nil {
			return nil
		}
		list = top.Transcription
		if len(list) == 0 {
			list = top.Segments
		}
	}
	var rows []row
	for _, seg := range list {
		rows = append(rows, groupSegment(seg)...)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].start == rows[j].start {
			return rows[i].end < rows[j].end
		}
		return rows[i].start < rows[j].start
	})
	for i := range rows {
		if rows[i].end <= rows[i].start {
			rows[i].end = rows[i].start + 100*time.Millisecond
		}
		if i+1 < len(rows) && rows[i].end > rows[i+1].start {
			adjust := rows[i+1].start
			if adjust < rows[i].start+50*time.Millisecond {
				adjust = rows[i].start + 50*time.Millisecond
			}
			rows[i].end = adjust
		}
	}
	return rows
}

// splitTextSentences splits a single line of text into sentences and
// distributes the cue's duration proportionally by character count.
func splitTextSentences(text string, start, end time.Duration) []row {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return nil
	}
	parts := nonEmpty(sentencePartRe.FindAllString(text, -1))
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	parts = nonEmpty(parts)
	if len(parts) <= 1 {
		return []row{{text: text, start: start, end: end}}
	}
	total := 0
	weights := make([]int, len(parts))
	for i, p := range parts {
		weights[i] = runeLen(strings.Join(strings.Fields(p), ""))
		if weights[i] < 1 {
			weights[i] = 1
		}
		total += weights[i]
	}
	duration := end - start
	if duration < 0 {
		duration = 0
	}
	rows := make([]row, 0, len(parts))
	cur := start
	for i, part := range parts {
		pieceEnd := end
		if i < len(parts)-1 {
			pieceEnd = cur + time.Duration(float64(duration)*float64(weights[i])/float64(total))
		}
		rows = append(rows, row{text: part, start: cur, end: pieceEnd})
		cur = pieceEnd
	}
	return rows
}

// RebuildCohereCues rebuilds sentence-level cues for Cohere output. It
// uses word timestamps from the --output-json-full JSON when present and
// falls back to proportionally splitting each existing cue's text.
func RebuildCohereCues(cues []subtitle.Cue, jsonPath string) []subtitle.Cue {
	if jsonPath != "" {
		if data, err := os.ReadFile(jsonPath); err == nil {
			if rows := segmentsFromFullJSON(data); len(rows) > 0 {
				out := make([]subtitle.Cue, 0, len(rows))
				for _, r := range rows {
					out = append(out, subtitle.Cue{Start: r.start, End: r.end, Text: r.text})
				}
				subtitle.Renumber(out)
				return out
			}
		}
	}
	var out []subtitle.Cue
	for _, cue := range cues {
		for _, r := range splitTextSentences(cue.Text, cue.Start, cue.End) {
			out = append(out, subtitle.Cue{Start: r.start, End: r.end, Text: r.text})
		}
	}
	if len(out) == 0 {
		return cues
	}
	subtitle.Renumber(out)
	return out
}
