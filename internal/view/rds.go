package view

import (
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/ui"
)

// RDS is the RDS DB instance view.
type RDS struct {
	ResourceViewer
}

// NewRDS returns a new RDS DB instance viewer.
func NewRDS(resource string) ResourceViewer {
	var r RDS
	r.ResourceViewer = NewBrowser(resource)
	r.AddBindKeysFn(r.bindKeys)
	return &r
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (r *RDS) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftI:    ui.NewKeyAction("Sort DB-Identifier", r.GetTable().SortColCmd("DB-Identifier", true), true),
		ui.KeyShiftL:    ui.NewKeyAction("Sort Cluster", r.GetTable().SortColCmd("Cluster", true), true),
		ui.KeyShiftG:    ui.NewKeyAction("Sort Engine", r.GetTable().SortColCmd("Engine", true), true),
		ui.KeyShiftA:    ui.NewKeyAction("Sort Class", r.GetTable().SortColCmd("Class", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort Status", r.GetTable().SortColCmd("Status", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", r.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", r.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", r.enterCmd, true),
	})
}

func (r *RDS) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	id := r.GetTable().GetSelectedItem()
	if id != "" {
		f := describeResource
		if r.GetTable().enterFn != nil {
			f = r.GetTable().enterFn
		}
		f(r.App(), r.GetTable().GetModel(), r.Resource(), id)
		r.App().Flash().Info("DB instance: " + id)
	}
	return nil
}
