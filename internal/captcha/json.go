package captcha

import (
	"regexp"
	"strings"
)

// thinkRe matches reasoning-model scratchpad blocks (<think>…</think> or
// <thinking>…</thinking>). These can themselves contain JSON-looking objects,
// so they are stripped before the brace scan to avoid grabbing the wrong object.
var thinkRe = regexp.MustCompile(`(?s)<think(?:ing)?>.*?</think(?:ing)?>`)

// extractJSON returns the first balanced {...} object found in s, or s unchanged
// if no opening brace is present. It scans by brace depth so prose, markdown
// fences, or an example object before the real one do not corrupt parsing.
// Braces inside JSON string literals do not count, so a captcha answer such as
// "a}b" survives (lean4/CaptchaSolver/Json.lean).
// Reasoning-model <think>…</think> blocks are stripped first so a JSON-looking
// object inside the scratchpad is not mistaken for the answer.
func extractJSON(s string) string {
	s = thinkRe.ReplaceAllString(s, "")
	start := strings.IndexByte(s, '{')
	if start < 0 {
		return s
	}
	depth := 0
	inStr, esc := false, false
	for i := start; i < len(s); i++ {
		c := s[i]
		if inStr {
			switch {
			case esc:
				esc = false
			case c == '\\':
				esc = true
			case c == '"':
				inStr = false
			}
			continue
		}
		switch c {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return s[start:]
}
