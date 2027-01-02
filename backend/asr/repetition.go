package asr

import (
	"regexp"
	"strings"
)

const (
	maxRepeat          = 4
	maxRepeatSeparated = 3
)

var repeatSepRe = regexp.MustCompile(`[、，, \t\n\r\f\x{3000}]+`)

// CollapseRepetitions shortens extreme repetition inside one subtitle
// line, the way the fork's repetition_clean.py does: a short unit
// repeated back to back is capped at four copies, and copies separated by
// commas or spaces at three. Normal sentences pass through unchanged.
func CollapseRepetitions(text string) string {
	if text == "" {
		return text
	}
	// 1) repeated tokens separated by 、，, or whitespace
	var tokens, seps []string
	pos := 0
	for _, m := range repeatSepRe.FindAllStringIndex(text, -1) {
		tokens = append(tokens, text[pos:m[0]])
		seps = append(seps, text[m[0]:m[1]])
		pos = m[1]
	}
	tokens = append(tokens, text[pos:])
	n := len(tokens)
	var b strings.Builder
	for i := 0; i < n; {
		j := i
		if tokens[i] != "" {
			for j+1 < n && tokens[j+1] == tokens[i] && j < len(seps) && seps[j] == seps[i] {
				j++
			}
		}
		count := j - i + 1
		if count > maxRepeatSeparated {
			for k := 0; k < maxRepeatSeparated; k++ {
				b.WriteString(tokens[i])
				if k < maxRepeatSeparated-1 {
					b.WriteString(seps[i])
				}
			}
			if j < len(seps) {
				b.WriteString(seps[j])
			}
		} else {
			for k := i; k <= j; k++ {
				b.WriteString(tokens[k])
				if k < len(seps) {
					b.WriteString(seps[k])
				}
			}
		}
		i = j + 1
	}
	return collapseRepeatedUnits(b.String())
}

func collapseRepeatedUnits(text string) string {
	for {
		runes := []rune(text)
		var b strings.Builder
		i := 0
		for i < len(runes) {
			matched := false
			for unit := 1; unit <= 6 && i+unit*3 <= len(runes); unit++ {
				count := 1
				for i+(count+1)*unit <= len(runes) && runesEqual(runes[i:i+unit], runes[i+count*unit:i+(count+1)*unit]) {
					count++
				}
				if count < 3 {
					continue
				}
				times := count
				if times > maxRepeat {
					times = maxRepeat
				}
				unitText := string(runes[i : i+unit])
				for k := 0; k < times; k++ {
					b.WriteString(unitText)
				}
				i += count * unit
				matched = true
				break
			}
			if !matched {
				b.WriteRune(runes[i])
				i++
			}
		}
		next := b.String()
		if next == text {
			return next
		}
		text = next
	}
}

func runesEqual(a, b []rune) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
