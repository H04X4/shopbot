// Package htmltext turns store descriptions (simple HTML) into plain text
// with paragraphs and bullet points.
package htmltext

import (
	"html"
	"regexp"
	"strings"
)

var (
	scriptRe  = regexp.MustCompile(`(?is)<(script|style)[^>]*>.*?</(script|style)>`)
	breakRe   = regexp.MustCompile(`(?i)<br\s*/?>`)
	blockRe   = regexp.MustCompile(`(?i)</(p|div|h[1-6]|ul|ol|table|tr)>`)
	itemRe    = regexp.MustCompile(`(?i)<li[^>]*>`)
	tagRe     = regexp.MustCompile(`<[^>]*>`)
	spacesRe  = regexp.MustCompile(`[ \t\x{00a0}]+`)
	newlineRe = regexp.MustCompile(`\n{3,}`)
)

// ToText converts HTML to readable text.
func ToText(s string) string {
	s = scriptRe.ReplaceAllString(s, "")
	s = breakRe.ReplaceAllString(s, "\n")
	s = blockRe.ReplaceAllString(s, "\n\n")
	s = itemRe.ReplaceAllString(s, "\n• ")
	s = tagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = spacesRe.ReplaceAllString(s, " ")

	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	s = strings.Join(lines, "\n")
	s = newlineRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

// Truncate cuts text to max runes on a word boundary.
func Truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	cut := string(r[:max])
	if i := strings.LastIndexAny(cut, " \n"); i > max/2 {
		cut = cut[:i]
	}
	return strings.TrimSpace(cut) + "…"
}
