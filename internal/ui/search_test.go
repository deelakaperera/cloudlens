package ui

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
	"github.com/stretchr/testify/assert"
)

const describeJSON = `{
  "VpcId": "vpc-0a1b",
  "CidrBlock": "10.0.0.0/16",
  "Tags": [
    {
      "Key": "Name",
      "Value": "prod-core"
    },
    {
      "Key": "Team",
      "Value": "[platform] [red::b] [x[] [\"id\"] name"
    }
  ]
}`

func TestTextSearchCount(t *testing.T) {
	uu := map[string]struct {
		q     string
		count int
	}{
		"none":             {q: "", count: 0},
		"case_insensitive": {q: "NAME", count: 2},
		"many_per_line":    {q: "0", count: 5},
		"regex":            {q: `"(key|value)"`, count: 4},
		"anchor":           {q: `^\s*"tags"`, count: 1},
		"invalid_literal":  {q: "[platform", count: 1},
		"escaped_bracket":  {q: `\[x\[\]`, count: 1},
		"bracket_literal":  {q: "[", count: 6},
		"empty_matches":    {q: "z*", count: 0},
		"no_match":         {q: "nope", count: 0},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			var s TextSearch
			s.SetQuery(u.q)
			s.Markup(describeJSON)
			assert.Equal(t, u.count, s.Count())
			assert.Equal(t, u.q, s.Query())
		})
	}
}

func TestTextSearchNextPrevWrap(t *testing.T) {
	var s TextSearch
	s.SetQuery("value")
	s.Markup(describeJSON)
	assert.Equal(t, 2, s.Count())
	assert.Equal(t, 0, s.Current())

	s.Next()
	assert.Equal(t, 1, s.Current())
	s.Next()
	assert.Equal(t, 0, s.Current())
	s.Prev()
	assert.Equal(t, 1, s.Current())

	// A new query starts again at the first match.
	s.SetQuery("key")
	s.Markup(describeJSON)
	assert.Equal(t, 0, s.Current())

	// No match: no current match, Next/Prev are no-ops.
	s.SetQuery("nope")
	s.Markup(describeJSON)
	s.Next()
	s.Prev()
	assert.Equal(t, -1, s.Current())
}

func TestTextSearchKeepsCurrentOnNewText(t *testing.T) {
	var s TextSearch
	s.SetQuery("value")
	s.Markup(describeJSON)
	s.Next()

	// Same matches after a refresh: the current match stays.
	s.Markup(describeJSON)
	assert.Equal(t, 1, s.Current())

	// Fewer matches: the current match falls back to the first one.
	s.Markup(`{"Value": 1}`)
	assert.Equal(t, 1, s.Count())
	assert.Equal(t, 0, s.Current())
}

func TestTextSearchMarkupNoQueryIsEscapedText(t *testing.T) {
	var s TextSearch
	lines, styles := drawMarkup(t, s.Markup(describeJSON))
	assert.Equal(t, strings.Split(describeJSON, "\n"), lines)
	for _, row := range styles {
		for _, st := range row {
			assert.Equal(t, cellPlain, st)
		}
	}
}

func TestTextSearchMarkupHighlights(t *testing.T) {
	uu := map[string]struct {
		q       string
		next    int
		marks   []string
		current string
	}{
		"words": {
			q:       "name",
			marks:   []string{`      "Key": "^^^^",`, `      "Value": "[platform] [red::b] [x[] [\"id\"] ^^^^"`},
			current: "Name",
		},
		"brackets_in_match": {
			q:       `\[red::b\]`,
			marks:   []string{`      "Value": "[platform] ^^^^^^^^ [x[] [\"id\"] name"`},
			current: "[red::b]",
		},
		"match_inside_tag_like_text": {
			q:       `platform|x|\bid\b`,
			next:    2,
			marks:   []string{`      "Value": "[^^^^^^^^] [red::b] [^[] [\"^^\"] name"`},
			current: "id",
		},
		"invalid_regex_bracket": {
			q:       `[x[`,
			marks:   []string{`      "Value": "[platform] [red::b] ^^^] [\"id\"] name"`},
			current: "[x[",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			var s TextSearch
			s.SetQuery(u.q)
			s.Markup(describeJSON)
			for i := 0; i < u.next; i++ {
				s.Next()
			}
			lines, styles := drawMarkup(t, s.Markup(describeJSON))

			// The text on screen is the JSON, unchanged.
			assert.Equal(t, strings.Split(describeJSON, "\n"), lines)

			// Matches are colored, and only matches.
			var marked []string
			var current string
			for y, row := range styles {
				var mark strings.Builder
				hit := false
				for x, st := range row {
					switch st {
					case cellPlain:
						mark.WriteRune([]rune(lines[y])[x])
					case cellCurrent:
						current += string([]rune(lines[y])[x])
						hit = true
						mark.WriteByte('^')
					case cellMatch:
						hit = true
						mark.WriteByte('^')
					}
				}
				if hit {
					marked = append(marked, mark.String())
				}
			}
			assert.Equal(t, u.marks, marked)
			assert.Equal(t, u.current, current)
		})
	}
}

// Random documents full of tag-like text must render unchanged, with exactly
// the literal matches colored.
func TestTextSearchMarkupRandom(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	const alphabet = `[]":-#ab`
	for i := 0; i < 500; i++ {
		// Describe JSON ends with "}"; a TextView holds back a trailing open tag.
		doc := randString(r, alphabet, 30) + "}"
		q := randString(r, `ab"-`, 1+r.Intn(2))

		var s TextSearch
		s.SetQuery(q)
		lines, styles := drawMarkup(t, s.Markup(doc))
		if !assert.Equal(t, []string{doc}, lines, "doc %q query %q", doc, q) {
			return
		}

		want := make([]bool, len(doc))
		n := 0
		for p := 0; p+len(q) <= len(doc); {
			if doc[p:p+len(q)] == q {
				for j := p; j < p+len(q); j++ {
					want[j] = true
				}
				p += len(q)
				n++
				continue
			}
			p++
		}
		assert.Equal(t, n, s.Count(), "doc %q query %q", doc, q)
		for x := range doc {
			assert.Equal(t, want[x], styles[0][x] != cellPlain, "doc %q query %q col %d", doc, q, x)
		}
	}
}

func TestQueryTitle(t *testing.T) {
	assert.Equal(t, "[seagreen::b]</a[b[]> [1/2][aqua::b] ", QueryTitle("a[b]", 1, 2))
}

// Helpers...

type cellKind int

const (
	cellPlain cellKind = iota
	cellMatch
	cellCurrent
)

// drawMarkup draws markup the way the describe view does (with the search
// region highlighted) and returns the screen lines and the kind of each cell.
func drawMarkup(t *testing.T, markup string) ([]string, [][]cellKind) {
	t.Helper()
	const w, h = 120, 30
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	defer scr.Fini()
	scr.SetSize(w, h)

	tv := tview.NewTextView()
	tv.SetScrollable(true).SetWrap(false).SetRegions(true)
	tv.SetDynamicColors(true)
	tv.SetRect(0, 0, w, h)
	tv.SetText(markup)
	tv.Highlight(SearchRegion)
	tv.Draw(scr)

	n := strings.Count(markup, "\n") + 1
	lines := make([]string, 0, n)
	kinds := make([][]cellKind, 0, n)
	for y := 0; y < n; y++ {
		var line []rune
		var kk []cellKind
		for x := 0; x < w; x++ {
			r, _, st, _ := scr.GetContent(x, y)
			fg, bg, _ := st.Decompose()
			k := cellPlain
			switch {
			case fg == tcell.ColorBlack && bg == tcell.ColorYellow:
				k = cellMatch
			case fg == tcell.ColorBlack && bg == tcell.ColorOrange:
				k = cellCurrent
			}
			line, kk = append(line, r), append(kk, k)
		}
		end := len(line)
		for end > 0 && line[end-1] == ' ' && kk[end-1] == cellPlain {
			end--
		}
		lines, kinds = append(lines, string(line[:end])), append(kinds, kk[:end])
	}

	return lines, kinds
}

func randString(r *rand.Rand, alphabet string, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(b)
}

// The describe view wraps long lines. Bracketed words that tview would not
// parse as tags must render unchanged wherever the wrap point falls.
func TestTextSearchMarkupWrapped(t *testing.T) {
	docs := []string{
		`"Description": "allow [office] vpn from the corporate range"`,
		`"Value": "[platform] team [https] public [] [[x]]"`,
	}
	for _, doc := range docs {
		for _, q := range []string{"", "office|team", `\[https\]`} {
			var s TextSearch
			s.SetQuery(q)
			markup := s.Markup(doc)
			for w := 5; w <= 70; w++ {
				assert.Equal(t, doc, drawWrapped(t, markup, w), "query %q width %d", q, w)
			}
		}
	}
}

// drawWrapped draws a one-line markup wrapped at width w and returns the rows
// joined back together.
func drawWrapped(t *testing.T, markup string, w int) string {
	t.Helper()
	const h = 40
	scr := tcell.NewSimulationScreen("UTF-8")
	if err := scr.Init(); err != nil {
		t.Fatal(err)
	}
	defer scr.Fini()
	scr.SetSize(w, h)

	tv := tview.NewTextView()
	tv.SetScrollable(true).SetWrap(true).SetRegions(true)
	tv.SetDynamicColors(true)
	tv.SetRect(0, 0, w, h)
	tv.SetText(markup)
	tv.Highlight(SearchRegion)
	tv.Draw(scr)

	var b strings.Builder
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, _, _, _ := scr.GetContent(x, y)
			b.WriteRune(r)
		}
	}

	return strings.TrimRight(b.String(), " ")
}
