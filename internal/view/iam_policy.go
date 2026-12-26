package view

import (
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/ui"
)

// IamPolicy is the view of the managed and inline policies of the account.
type IamPolicy struct {
	ResourceViewer
}

// NewIamPolicy returns a new IAM policy viewer.
func NewIamPolicy(resource string) ResourceViewer {
	var ip IamPolicy
	ip.ResourceViewer = NewBrowser(resource)
	ip.AddBindKeysFn(ip.bindKeys)
	return &ip
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (ip *IamPolicy) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftN:    ui.NewKeyAction("Sort Policy-Name", ip.GetTable().SortColCmd("Policy-Name", true), true),
		ui.KeyShiftY:    ui.NewKeyAction("Sort Type", ip.GetTable().SortColCmd("Type", true), true),
		ui.KeyShiftA:    ui.NewKeyAction("Sort Attached-To", ip.GetTable().SortColCmd("Attached-To", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", ip.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", ip.App().PrevCmd, false),
	})
	bindPolicyKeys(ip, aa)
}

// bindPolicyKeys adds the keys of a list of IAM policies whose row IDs are
// aws.IAMPolicyKeys: Enter shows the policy document and d the metadata of the
// selected policy.
func bindPolicyKeys(v ResourceViewer, aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		tcell.KeyEnter: ui.NewKeyAction("View Document", func(evt *tcell.EventKey) *tcell.EventKey {
			if id := selectedPolicy(v.GetTable()); id != "" {
				describeWithDetails(v.App(), internal.PolicyDocument, internal.LowercaseIamPolicy, id)
				v.App().Flash().Info("Document of IAM policy: " + id)
			}
			return nil
		}, true),
		ui.KeyD: ui.NewKeyAction("Details", func(evt *tcell.EventKey) *tcell.EventKey {
			if id := selectedPolicy(v.GetTable()); id != "" {
				describeResource(v.App(), v.GetTable().GetModel(), internal.LowercaseIamPolicy, id)
				v.App().Flash().Info("IAM policy: " + id)
			}
			return nil
		}, true),
	})
}

// selectedPolicy returns the row ID of the selected policy, "" when there is
// none.
func selectedPolicy(t *Table) string {
	id, ok := t.GetRowID(t.GetSelectedRowIndex())
	if !ok || t.GetSelectedItem() == "" {
		return ""
	}
	return id
}
