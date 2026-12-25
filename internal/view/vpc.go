package view

import (
	"context"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/ui"
)

type VPC struct {
	ResourceViewer
}

// NewPod returns a new viewer.
func NewVPC(resource string) ResourceViewer {
	var v VPC
	v.ResourceViewer = NewBrowser(resource)
	v.AddBindKeysFn(v.bindKeys)
	return &v
}

func (v *VPC) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftI:    ui.NewKeyAction("Sort VPC-Id", v.GetTable().SortColCmd("VPC-Id", true), true),
		ui.KeyShiftN:    ui.NewKeyAction("Sort Name", v.GetTable().SortColCmd("Name", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort VPC-State", v.GetTable().SortColCmd("VPC-State", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", v.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", v.enterCmd, true),
		ui.KeyS:         ui.NewKeyAction("View Subnets", v.subnetCmd, true),
	})
}

func (v *VPC) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	vpcId := v.GetTable().GetSelectedItem()
	if vpcId != "" {
		f := describeResource
		if v.GetTable().enterFn != nil {
			f = v.GetTable().enterFn
		}
		f(v.App(), v.GetTable().GetModel(), v.Resource(), vpcId)
		v.App().Flash().Info("VPC Id: " + vpcId)
	}

	return nil
}

func (v *VPC) subnetCmd(evt *tcell.EventKey) *tcell.EventKey {
	vpcId := v.GetTable().GetSelectedItem()
	if vpcId != "" {
		v.showSubnets(vpcId)
	}
	return nil
}

// showSubnets opens the subnet view filtered to vpcId. The VPC id is scoped to
// that view only: the app context is restored afterwards, so a later :subnet
// command still lists every subnet in the region.
func (v *VPC) showSubnets(vpcId string) {
	app := v.App()
	prev := app.GetContext()
	app.SetContext(context.WithValue(prev, internal.VpcId, vpcId))
	defer app.SetContext(prev)
	app.Flash().Info("VPC ID: " + vpcId)
	if err := app.inject(NewSubnet("subnet")); err != nil {
		app.Flash().Err(err)
	}
}
