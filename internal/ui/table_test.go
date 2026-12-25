package ui

import (
	"context"
	"testing"

	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render"
	"github.com/stretchr/testify/assert"
)

// fakeTabular serves fixed rows instead of listing a cloud resource.
type fakeTabular struct {
	*model.Table
	data *render.TableData
}

func (f fakeTabular) Peek() *render.TableData { return f.data.Clone() }
func (f fakeTabular) Empty() bool             { return f.data.Empty() }
func (f fakeTabular) Count() int              { return f.data.Count() }

func newFilterTable(rows ...render.Row) *Table {
	data := render.NewTableData()
	data.SetHeader(render.Header{
		{Name: "Name"},
		{Name: "State"},
		{Name: "Secret", Hide: true},
	})
	data.Update(rows)

	t := NewTable("ec2")
	t.Init(context.Background())
	t.SetModel(fakeTabular{Table: model.NewTable("ec2"), data: data})
	t.Refresh()
	return t
}

func row(name, state, secret string) render.Row {
	return render.Row{ID: name, Fields: render.Fields{name, state, secret}}
}

func visibleNames(t *Table) []string {
	var names []string
	for r := 1; r < t.GetRowCount(); r++ {
		names = append(names, t.GetCell(r, 0).Text)
	}
	return names
}

func TestTableFilter(t *testing.T) {
	rows := []render.Row{
		row("web-1", "running", "x"),
		row("Web-2", "stopped", "x"),
		row("db-1", "running", "x"),
		row("mydb", "running", "x"),
		row("web(old)", "terminated", "needle"),
	}

	uu := map[string]struct {
		filter string
		want   []string
	}{
		"empty shows all": {
			filter: "",
			want:   []string{"web-1", "Web-2", "db-1", "mydb", "web(old)"},
		},
		"case insensitive": {
			filter: "WEB-",
			want:   []string{"web-1", "Web-2"},
		},
		"regex anchor": {
			filter: "^db",
			want:   []string{"db-1"},
		},
		"regex alternation": {
			filter: "mydb|stopped",
			want:   []string{"Web-2", "mydb"},
		},
		"matches any visible column": {
			filter: "terminated",
			want:   []string{"web(old)"},
		},
		"invalid regex falls back to literal": {
			filter: "web(",
			want:   []string{"web(old)"},
		},
		"hidden column is not searched": {
			filter: "needle",
			want:   nil,
		},
		"no match": {
			filter: "zzz",
			want:   nil,
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			tb := newFilterTable(rows...)
			tb.SetFilter(u.filter)
			assert.Equal(t, u.filter, tb.Filter())
			assert.Equal(t, u.want, visibleNames(tb))
		})
	}
}

func TestTableFilterTitle(t *testing.T) {
	tb := newFilterTable(row("web-1", "running", ""), row("db-1", "running", ""), row("web-2", "running", ""))
	assert.Equal(t, "[aqua::b] EC2 ", tb.GetTitle())

	tb.SetFilter("web")
	assert.Equal(t, "[aqua::b] EC2 [seagreen::b]</web> [2/3][aqua::b] ", tb.GetTitle())

	// Tag-like input is shown as typed, not parsed as a color tag.
	tb.SetFilter("[zq]")
	assert.Equal(t, "[aqua::b] EC2 [seagreen::b]</[zq[]> [0/3][aqua::b] ", tb.GetTitle())

	tb.SetFilter("")
	assert.Equal(t, "[aqua::b] EC2 ", tb.GetTitle())
	assert.Equal(t, 4, tb.GetRowCount())
}

func TestTableFilterKeepsCustomTitle(t *testing.T) {
	tb := newFilterTable(row("a.log", "", ""), row("b.txt", "", ""))
	tb.SetTitle("s3://logs")
	assert.Equal(t, "s3://logs", tb.GetTitle())

	tb.SetFilter("b")
	assert.Equal(t, "s3://logs [seagreen::b]</b> [1/2][aqua::b] ", tb.GetTitle())

	tb.SetFilter("")
	assert.Equal(t, "s3://logs", tb.GetTitle())
}

func TestTableFilterSelection(t *testing.T) {
	tb := newFilterTable(row("a-1", "", ""), row("b-1", "", ""), row("c-1", "", ""), row("c-2", "", ""))
	tb.Select(3, 0)
	assert.Equal(t, "c-1", tb.GetSelectedItem())

	// A new filter moves the selection to the first match.
	tb.SetFilter("c-")
	assert.Equal(t, "c-1", tb.GetSelectedItem())
	tb.Select(2, 0)
	assert.Equal(t, "c-2", tb.GetSelectedItem())

	// A refresh keeps the filter and a still-valid selection.
	tb.Refresh()
	assert.Equal(t, []string{"c-1", "c-2"}, visibleNames(tb))
	assert.Equal(t, "c-2", tb.GetSelectedItem())

	// No match leaves nothing selectable.
	tb.SetFilter("zzz")
	assert.Equal(t, "", tb.GetSelectedItem())
}

func TestTableFilterClampsSelection(t *testing.T) {
	tb := newFilterTable(row("a-1", "", ""), row("b-1", "", ""), row("c-1", "", ""))
	tb.SetFilter("a")
	// Simulate a selection left past the filtered rows, then a refresh.
	tb.Select(3, 0)
	tb.Refresh()
	r, _ := tb.GetSelection()
	assert.Equal(t, 1, r)
	assert.Equal(t, "a-1", tb.GetSelectedItem())
}
