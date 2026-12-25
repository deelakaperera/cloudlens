package view

import (
	"context"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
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
		ui.KeyB:         ui.NewKeyAction("View Backups", r.backupsCmd, true),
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

// backupsCmd opens the backups of the selected DB instance. The cluster and
// engine come from the Cluster and Engine ("<engine> <version>") columns.
func (r *RDS) backupsCmd(evt *tcell.EventKey) *tcell.EventKey {
	t := r.GetTable()
	id := t.GetSelectedItem()
	if id == "" {
		return nil
	}
	r.showBackups(rdsBackupSource(id, t.GetSelectedCell(1), t.GetSelectedCell(2)))
	return nil
}

// rdsBackupSource is the backup source of a DB instance row: its identifier,
// Cluster cell and Engine cell ("<engine> <version>").
func rdsBackupSource(id, cluster, engineCell string) aws.RDSBackupSource {
	engine, _, _ := strings.Cut(strings.TrimSpace(engineCell), " ")
	return aws.RDSBackupSource{InstanceId: id, ClusterId: strings.TrimSpace(cluster), Engine: engine}
}

// showBackups opens the backup view filtered to src. The source is scoped to
// that view only: the app context is restored afterwards, so a later :rds:b
// command still lists every backup in the region.
func (r *RDS) showBackups(src aws.RDSBackupSource) {
	app := r.App()
	prev := app.GetContext()
	app.SetContext(context.WithValue(prev, internal.RDSBackupSource, src))
	defer app.SetContext(prev)
	if src.ClusterId != "" {
		app.Flash().Info("Backups of DB instance " + src.InstanceId + " (cluster " + src.ClusterId + ")")
	} else {
		app.Flash().Info("Backups of DB instance " + src.InstanceId)
	}
	if err := app.inject(NewRDSBackup(internal.LowercaseRDSBackup)); err != nil {
		app.Flash().Err(err)
	}
}
