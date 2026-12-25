package view

import (
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/ui"
)

// RDSBackup is the RDS backup view: DB snapshots and DB cluster snapshots.
type RDSBackup struct {
	ResourceViewer
}

// NewRDSBackup returns a new RDS backup viewer.
func NewRDSBackup(resource string) ResourceViewer {
	var r RDSBackup
	r.ResourceViewer = NewBrowser(resource)
	r.AddBindKeysFn(r.bindKeys)
	return &r
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (r *RDSBackup) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftI:    ui.NewKeyAction("Sort Snapshot-ID", r.GetTable().SortColCmd("Snapshot-ID", true), true),
		ui.KeyShiftO:    ui.NewKeyAction("Sort Source", r.GetTable().SortColCmd("Source", true), true),
		ui.KeyShiftK:    ui.NewKeyAction("Sort Kind", r.GetTable().SortColCmd("Kind", true), true),
		ui.KeyShiftY:    ui.NewKeyAction("Sort Type", r.GetTable().SortColCmd("Type", true), true),
		ui.KeyShiftG:    ui.NewKeyAction("Sort Engine", r.GetTable().SortColCmd("Engine", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort Status", r.GetTable().SortColCmd("Status", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", r.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", r.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", r.enterCmd, true),
	})
}

// enterCmd describes the selected backup. The describe path is the row ID
// (aws.RDSBackupKey), not the Snapshot-ID cell: DB snapshots and DB cluster
// snapshots can share an identifier.
func (r *RDSBackup) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	t := r.GetTable()
	key, ok := t.GetRowID(t.GetSelectedRowIndex())
	if !ok || key == "" || t.GetSelectedItem() == "" {
		return nil
	}
	f := describeResource
	if t.enterFn != nil {
		f = t.enterFn
	}
	f(r.App(), t.GetModel(), r.Resource(), key)
	r.App().Flash().Info("Snapshot: " + t.GetSelectedItem())
	return nil
}
