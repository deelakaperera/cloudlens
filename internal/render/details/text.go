package details

import (
	"sort"
	"strings"

	"github.com/mattn/go-runewidth"
)

// page builds the plain-text details: section headings, key/value blocks
// and box-drawn tables. It writes no markup: the describe view escapes the
// text and runs its '/' search over it as it does over JSON.
type page struct {
	b strings.Builder
	// underHeading is set right after a heading: no gap goes there.
	underHeading bool
}

func (p *page) String() string {
	return strings.TrimRight(p.b.String(), "\n") + "\n"
}

// gap separates two blocks with one blank line.
func (p *page) gap() {
	s := p.b.String()
	if p.underHeading || s == "" || strings.HasSuffix(s, "\n\n") {
		return
	}
	p.b.WriteString("\n")
}

// line writes s at the indent. Each line of a multi-line s is indented.
func (p *page) line(indent int, s string) {
	p.underHeading = false
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		p.b.WriteString(strings.Repeat(" ", indent))
		p.b.WriteString(clean(l))
		p.b.WriteString("\n")
	}
}

// heading writes a section title underlined to its width.
func (p *page) heading(indent int, title string) {
	p.gap()
	title = clean(title)
	p.line(indent, title)
	p.line(indent, strings.Repeat("─", runewidth.StringWidth(title)))
	p.underHeading = true
}

// field is one key/value line of a block.
type field struct {
	key, val string
}

// fields writes key/value pairs with the values aligned. Pairs with an empty
// value are left out. A multi-line value continues under its first line.
func (p *page) fields(indent int, ff []field) {
	w := 0
	for _, f := range ff {
		if f.val == "" {
			continue
		}
		if kw := runewidth.StringWidth(clean(f.key)); kw > w {
			w = kw
		}
	}
	for _, f := range ff {
		if f.val == "" {
			continue
		}
		lines := strings.Split(strings.ReplaceAll(f.val, "\r\n", "\n"), "\n")
		p.line(indent, pad(clean(f.key), w)+"   "+clean(lines[0]))
		for _, l := range lines[1:] {
			p.line(indent+w+3, clean(l))
		}
	}
}

// table writes a box-drawn table. With no rows it writes "(none)".
func (p *page) table(indent int, headers []string, rows [][]string) {
	if len(rows) == 0 {
		p.line(indent, "(none)")
		return
	}
	widths := make([]int, len(headers))
	cells := make([][]string, 0, len(rows)+1)
	for _, r := range append([][]string{headers}, rows...) {
		c := make([]string, len(headers))
		for i := range c {
			if i < len(r) {
				c[i] = clean(r[i])
			}
			if cw := runewidth.StringWidth(c[i]); cw > widths[i] {
				widths[i] = cw
			}
		}
		cells = append(cells, c)
	}
	border := func(l, m, r string) {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = strings.Repeat("─", w+2)
		}
		p.line(indent, l+strings.Join(parts, m)+r)
	}
	row := func(r []string) {
		parts := make([]string, len(widths))
		for i, w := range widths {
			parts[i] = " " + pad(r[i], w) + " "
		}
		p.line(indent, "│"+strings.Join(parts, "│")+"│")
	}
	border("┌", "┬", "┐")
	row(cells[0])
	border("├", "┼", "┤")
	for _, r := range cells[1:] {
		row(r)
	}
	border("└", "┴", "┘")
}

// tags writes a Tags section: a Key/Value table sorted by key.
func (p *page) tags(indent int, title string, rows [][]string) {
	sorted := append([][]string(nil), rows...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i][0] < sorted[j][0] })
	p.heading(indent, title)
	p.table(indent, []string{"Key", "Value"}, sorted)
}

// pad right-pads s with spaces to display width w.
func pad(s string, w int) string {
	if d := w - runewidth.StringWidth(s); d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

// clean makes s safe for one line of a table or field: line breaks and other
// control characters become spaces.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, s)
}
