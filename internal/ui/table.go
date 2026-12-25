package ui

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render"
	"github.com/rs/zerolog/log"
)

// Table represents tabular data.
type Table struct {
	resource string
	sortCol  SortColumn
	header   render.Header
	*SelectTable
	actions KeyActions
	wide    bool
	toast   bool
	filter  string
	matched int
	total   int
	title   string
}

// NewTable returns a new table view.
func NewTable(res string) *Table {
	return &Table{
		SelectTable: &SelectTable{
			Table: tview.NewTable(),
			model: model.NewTable(res),
			marks: make(map[string]struct{}),
		},
		resource: res,
		actions:  make(KeyActions),
	}
}

// Init initializes the component.
func (t *Table) Init(ctx context.Context) {
	t.SetFixed(1, 0)
	t.SetBorder(true)
	t.SetBorderColor(tcell.ColorLightSkyBlue)
	t.SetBorderFocusColor(tcell.ColorDeepSkyBlue)
	t.SetBorderPadding(0, 0, 1, 1)
	t.SetSelectable(true, false)
	t.SetSelectionChangedFunc(t.selectionChanged)
	t.SetBackgroundColor(tcell.ColorDefault)
	t.Select(1, 0)
}

func (t *Table) Resource() string { return t.resource }

// ResetToast resets toast flag.
func (t *Table) ResetToast() {
	t.toast = false
	t.Refresh()
}

// ToggleToast toggles to show toast resources.
func (t *Table) ToggleToast() {
	t.toast = !t.toast
	t.Refresh()
}

// ToggleWide toggles wide col display.
func (t *Table) ToggleWide() {
	t.wide = !t.wide
	t.Refresh()
}

// Filter returns the active row filter, or "" when none is set.
func (t *Table) Filter() string {
	return t.filter
}

// SetFilter keeps only the rows whose visible cells match q and moves the
// selection to the first match. q is a case-insensitive regular expression;
// when q is not a valid expression (e.g. while it is still being typed) it is
// matched as a literal substring. An empty q shows all rows.
func (t *Table) SetFilter(q string) {
	if q == t.filter {
		return
	}
	t.filter = q
	t.Select(1, 0)
	t.ScrollToBeginning()
	t.Refresh()
}

// Actions returns active menu bindings.
func (t *Table) Actions() KeyActions {
	return t.actions
}

// Hints returns the view hints.
func (t *Table) Hints() model.MenuHints {
	return t.actions.Hints()
}

// Update table content.
func (t *Table) Update(data *render.TableData) {
	t.header = data.Header
	t.doUpdate(data)
	t.UpdateTitle()
}

func (t *Table) doUpdate(data *render.TableData) {
	cols := t.header.Columns(t.wide)

	custData := data.Customize(cols, t.wide)
	t.Clear()
	var col int
	for _, h := range custData.Header {
		t.AddHeaderCell(col, h)
		col++
	}

	rows := filterRows(custData.RowEvents, custData.Header, t.filter)
	t.matched, t.total = len(rows), len(custData.RowEvents)

	colIndex := custData.Header.IndexOf(t.sortCol.name, false)
	rows.Sort(
		colIndex,
		custData.Header.IsTimeCol(colIndex),
		custData.Header.IsMetricsCol(colIndex),
		t.sortCol.asc,
	)

	for row, re := range rows {
		idx, _ := data.RowEvents.FindIndex(re.Row.ID)
		t.buildRow(row+1, re, data.RowEvents[idx], custData.Header)
	}
	t.updateSelection(true)
	if r, _ := t.GetSelection(); r > len(rows) {
		t.Select(max(len(rows), 1), 0)
	}
}

// filterRows returns the rows whose visible fields match q (see SetFilter).
func filterRows(rows render.RowEvents, h render.Header, q string) render.RowEvents {
	if q == "" {
		return rows
	}
	rx, err := regexp.Compile("(?i)" + q)
	if err != nil {
		rx = regexp.MustCompile("(?i)" + regexp.QuoteMeta(q))
	}

	out := make(render.RowEvents, 0, len(rows))
	for _, re := range rows {
		for c, field := range re.Row.Fields {
			if c < len(h) && h[c].Hide {
				continue
			}
			if rx.MatchString(field) {
				out = append(out, re)
				break
			}
		}
	}

	return out
}

func (t *Table) buildRow(r int, re, ore render.RowEvent, h render.Header) {

	marked := t.IsMarked(re.Row.ID)
	var col int
	for c, field := range re.Row.Fields {
		if c >= len(h) {
			log.Error().Msgf("field/header overflow detected for %q -- %d::%d. Check your mappings!", t.resource, c, len(h))
			continue
		}

		if h[c].Hide {
			col++
			continue
		}

		cell := tview.NewTableCell(field)
		cell.SetAttributes(tcell.AttrNone)
		cell.SetTextColor(tcell.ColorSkyblue)
		cell.SetExpansion(1)
		cell.SetAlign(h[c].Align)
		if marked {
			cell.SetTextColor(tcell.ColorOrangeRed)
		}
		if col == 0 {
			cell.SetReference(re.Row.ID)
		}

		t.SetCell(r, col, cell)
		col++
	}
}

// AddHeaderCell configures a table cell header.
func (t *Table) AddHeaderCell(col int, h render.HeaderColumn) {
	if h.Hide {
		return
	}
	sort := h.Name == t.sortCol.name
	//c := tview.NewTableCell(sortIndicator(sort, t.sortCol.asc, h))
	c := tview.NewTableCell(sortIndicator(sort, t.sortCol.asc, h))
	c.SetTextColor(tcell.ColorBeige)
	c.SetAttributes(tcell.AttrBold)
	c.SetExpansion(1)
	c.SetAlign(h.Align)
	t.SetCell(0, col, c)
}

// ClearMarks clear out marked items.
func (t *Table) ClearMarks() {
	t.SelectTable.ClearMarks()
	t.Refresh()
}

// Refresh update the table data.
func (t *Table) Refresh() {
	data := t.model.Peek()
	if len(data.Header) == 0 {
		return
	}
	// BOZO!! Really want to tell model reload now. Refactor!
	t.Update(data)
}

// SetTitle sets a custom title, such as a drill-down path, that replaces the
// resource name. Refreshes keep it and append the active filter.
func (t *Table) SetTitle(title string) *tview.Box {
	t.title = title
	t.UpdateTitle()
	return t.Box
}

// UpdateTitle refreshes the table title.
func (t *Table) UpdateTitle() {
	title := t.title
	if title == "" {
		title = fmt.Sprintf("[aqua::b] %s ", strings.ToUpper(t.Resource()))
	} else if t.filter != "" {
		title += " "
	}
	if t.filter != "" {
		title += fmt.Sprintf("[seagreen::b]%s[aqua::b] ", tview.Escape(fmt.Sprintf("</%s> [%d/%d]", t.filter, t.matched, t.total)))
	}
	t.Box.SetTitle(title)
}

// SortColCmd designates a sorted column.
func (t *Table) SortColCmd(name string, asc bool) func(evt *tcell.EventKey) *tcell.EventKey {
	return func(evt *tcell.EventKey) *tcell.EventKey {
		t.sortCol.asc = !t.sortCol.asc
		if t.sortCol.name != name {
			t.sortCol.asc = asc
		}
		t.sortCol.name = name
		t.Refresh()
		return nil
	}
}
