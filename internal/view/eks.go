package view

import (
	"context"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/ui"
)

// EKS is the EKS cluster view.
type EKS struct {
	ResourceViewer
}

// NewEKS returns a new EKS cluster viewer.
func NewEKS(resource string) ResourceViewer {
	var e EKS
	e.ResourceViewer = NewBrowser(resource)
	e.AddBindKeysFn(e.bindKeys)
	return &e
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (e *EKS) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftN:    ui.NewKeyAction("Sort Name", e.GetTable().SortColCmd("Name", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort Status", e.GetTable().SortColCmd("Status", true), true),
		ui.KeyShiftV:    ui.NewKeyAction("Sort Version", e.GetTable().SortColCmd("Version", true), true),
		ui.KeyShiftG:    ui.NewKeyAction("Sort Node-Groups", e.GetTable().SortColCmd("Node-Groups", false), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", e.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", e.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", e.enterCmd, true),
		ui.KeyN:         ui.NewKeyAction("View Node Groups", e.nodegroupsCmd, true),
	})
}

func (e *EKS) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	name := e.GetTable().GetSelectedItem()
	if name != "" {
		f := describeResource
		if e.GetTable().enterFn != nil {
			f = e.GetTable().enterFn
		}
		f(e.App(), e.GetTable().GetModel(), e.Resource(), name)
		e.App().Flash().Info("EKS cluster: " + name)
	}
	return nil
}

// nodegroupsCmd opens the managed node groups of the selected cluster.
func (e *EKS) nodegroupsCmd(evt *tcell.EventKey) *tcell.EventKey {
	name := strings.TrimSpace(e.GetTable().GetSelectedItem())
	if name == "" {
		return nil
	}
	e.showNodegroups(name)
	return nil
}

// showNodegroups opens the node group view filtered to cluster. The filter
// is scoped to that view only: the app context is restored afterwards, so a
// later :eks:n command still lists the node groups of every cluster.
func (e *EKS) showNodegroups(cluster string) {
	app := e.App()
	prev := app.GetContext()
	app.SetContext(context.WithValue(prev, internal.EKSNodegroupCluster, cluster))
	defer app.SetContext(prev)
	app.Flash().Info("Node groups of EKS cluster " + cluster)
	if err := app.inject(NewEKSNodegroup(internal.LowercaseEKSNodegroup)); err != nil {
		app.Flash().Err(err)
	}
}

// EKSNodegroup is the EKS managed node group view.
type EKSNodegroup struct {
	ResourceViewer
}

// NewEKSNodegroup returns a new EKS node group viewer.
func NewEKSNodegroup(resource string) ResourceViewer {
	var n EKSNodegroup
	n.ResourceViewer = NewBrowser(resource)
	n.AddBindKeysFn(n.bindKeys)
	return &n
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (n *EKSNodegroup) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftN:    ui.NewKeyAction("Sort Name", n.GetTable().SortColCmd("Name", true), true),
		ui.KeyShiftL:    ui.NewKeyAction("Sort Cluster", n.GetTable().SortColCmd("Cluster", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort Status", n.GetTable().SortColCmd("Status", true), true),
		ui.KeyShiftY:    ui.NewKeyAction("Sort Capacity", n.GetTable().SortColCmd("Capacity", true), true),
		ui.KeyShiftI:    ui.NewKeyAction("Sort Instance-Types", n.GetTable().SortColCmd("Instance-Types", true), true),
		ui.KeyShiftA:    ui.NewKeyAction("Sort AMI-Type", n.GetTable().SortColCmd("AMI-Type", true), true),
		ui.KeyShiftV:    ui.NewKeyAction("Sort Version", n.GetTable().SortColCmd("Version", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", n.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", n.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", n.enterCmd, true),
	})
}

// enterCmd describes the selected node group. The describe path is the row
// ID (aws.EKSNodegroupKey, "<cluster>/<node group>"), not the Name cell:
// node group names are unique only within their cluster.
func (n *EKSNodegroup) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	t := n.GetTable()
	key, ok := t.GetRowID(t.GetSelectedRowIndex())
	if !ok || key == "" || t.GetSelectedItem() == "" {
		return nil
	}
	f := describeResource
	if t.enterFn != nil {
		f = t.enterFn
	}
	f(n.App(), t.GetModel(), n.Resource(), key)
	n.App().Flash().Info("Node group: " + key)
	return nil
}
