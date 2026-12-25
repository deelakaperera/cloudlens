package ui

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/derailed/tview"
)

const (
	// SearchRegion is the TextView region that wraps the current search match.
	// Highlight it, then ScrollToHighlight, to bring the match into view.
	SearchRegion = "search"

	// matchTag colors every search match (vim hlsearch style).
	matchTag = "[black:yellow:]"
	// currentMatchTag colors the current match. The TextView draws highlighted
	// regions inverted, so this shows as black on orange.
	currentMatchTag = "[orange:black:b]"
	resetTag        = "[-:-:-]"
)

// tagLike matches text that a TextView with dynamic colors and regions parses
// as markup: color tags, region tags and escaped brackets (the patterns of
// tview's util.go).
var tagLike = regexp.MustCompile(`\[([a-zA-Z]+|#[0-9a-zA-Z]{6}|\-)?:([a-zA-Z]+|#[0-9a-zA-Z]{6}|\-)?:([lbdru]+|\-)?\]` +
	`|\["[a-zA-Z0-9_,;: \-\.]*"\]` +
	`|\[[a-zA-Z0-9_,;: \-\."#]+\[\[*\]`)

// escapeText escapes only the text tview would parse as markup. tview.Escape
// also escapes plain words such as [office], and the TextView drops a
// character when a line wraps inside such an escape.
func escapeText(s string) string {
	return tagLike.ReplaceAllStringFunc(s, tview.Escape)
}

// compileQuery compiles a '/' query: a case-insensitive regular expression.
// When q is not a valid expression (e.g. while it is still being typed) it is
// matched as a literal substring.
func compileQuery(q string) *regexp.Regexp {
	rx, err := regexp.Compile("(?i)" + q)
	if err != nil {
		rx = regexp.MustCompile("(?i)" + regexp.QuoteMeta(q))
	}
	return rx
}

// QueryTitle formats the '/' query part of a view title: </query> [a/b].
func QueryTitle(q string, a, b int) string {
	return fmt.Sprintf("[seagreen::b]%s[aqua::b] ", tview.Escape(fmt.Sprintf("</%s> [%d/%d]", q, a, b)))
}

// TextSearch finds the matches of a '/' query in a plain-text document and
// renders the document as TextView markup with every match highlighted.
// It holds no document itself: callers pass the text they display, so the
// same search works on any content a view shows.
type TextSearch struct {
	query   string
	rx      *regexp.Regexp
	count   int
	current int
}

// SetQuery sets the query and makes the first match current. "" clears it.
func (s *TextSearch) SetQuery(q string) {
	s.query, s.current, s.count, s.rx = q, 0, 0, nil
	if q != "" {
		s.rx = compileQuery(q)
	}
}

// Query returns the active query, or "" when none is set.
func (s *TextSearch) Query() string {
	return s.query
}

// Count returns the number of matches found by the last Markup call.
func (s *TextSearch) Count() int {
	return s.count
}

// Current returns the 0-based index of the current match, or -1 when there is
// no match.
func (s *TextSearch) Current() int {
	if s.count == 0 {
		return -1
	}
	return s.current
}

// Next makes the next match current, wrapping to the first one.
func (s *TextSearch) Next() {
	if s.count > 0 {
		s.current = (s.current + 1) % s.count
	}
}

// Prev makes the previous match current, wrapping to the last one.
func (s *TextSearch) Prev() {
	if s.count > 0 {
		s.current = (s.current - 1 + s.count) % s.count
	}
}

// Markup returns text escaped for a TextView with dynamic colors and regions
// enabled. Each match of the query is colored; the current one is also wrapped
// in the SearchRegion region. Matches never span lines and empty matches are
// skipped. Markup updates Count and keeps the current match in range, so it
// can be called again after the text changes (e.g. on refresh).
func (s *TextSearch) Markup(text string) string {
	if s.rx == nil {
		s.count = 0
		return escapeText(text)
	}

	lines := strings.Split(text, "\n")
	locs := make([][][]int, len(lines))
	s.count = 0
	for i, l := range lines {
		for _, loc := range s.rx.FindAllStringIndex(l, -1) {
			if loc[0] < loc[1] {
				locs[i] = append(locs[i], loc)
			}
		}
		s.count += len(locs[i])
	}
	if s.current >= s.count {
		s.current = 0
	}

	var b strings.Builder
	n := 0
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		pos := 0
		for _, loc := range locs[i] {
			// Escape each piece on its own: the inserted tags start with `["` or
			// `[<color>:`, so they cannot complete a tag split across pieces.
			b.WriteString(escapeText(l[pos:loc[0]]))
			if n == s.current {
				b.WriteString(`["` + SearchRegion + `"]` + currentMatchTag)
			} else {
				b.WriteString(matchTag)
			}
			b.WriteString(escapeText(l[loc[0]:loc[1]]))
			b.WriteString(resetTag)
			if n == s.current {
				b.WriteString(`[""]`)
			}
			pos = loc[1]
			n++
		}
		b.WriteString(escapeText(l[pos:]))
	}

	return b.String()
}
