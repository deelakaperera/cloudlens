package view

import (
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/ui"
)

// cloudFrontDomainCol is the Domain-Name column of the distribution list.
const cloudFrontDomainCol = 1

// CloudFront is the CloudFront distribution view. CloudFront is global: the
// list is the same whichever region is selected.
type CloudFront struct {
	ResourceViewer
}

// NewCloudFront returns a new CloudFront distribution viewer.
func NewCloudFront(resource string) ResourceViewer {
	var c CloudFront
	c.ResourceViewer = NewBrowser(resource)
	c.AddBindKeysFn(c.bindKeys)
	return &c
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (c *CloudFront) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftI:    ui.NewKeyAction("Sort ID", c.GetTable().SortColCmd("ID", true), true),
		ui.KeyShiftN:    ui.NewKeyAction("Sort Domain-Name", c.GetTable().SortColCmd("Domain-Name", true), true),
		ui.KeyShiftA:    ui.NewKeyAction("Sort Aliases", c.GetTable().SortColCmd("Aliases", true), true),
		ui.KeyShiftO:    ui.NewKeyAction("Sort Origins", c.GetTable().SortColCmd("Origins", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort Status", c.GetTable().SortColCmd("Status", true), true),
		ui.KeyShiftM:    ui.NewKeyAction("Sort Comment", c.GetTable().SortColCmd("Comment", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Last-Modified", c.GetTable().SortColCmd("Last-Modified", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", c.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", c.enterCmd, true),
		ui.KeyC:         ui.NewKeyAction("Copy Domain Name", c.copyDomainCmd, true),
	})
}

func (c *CloudFront) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	id := c.GetTable().GetSelectedItem()
	if id != "" {
		f := describeResource
		if c.GetTable().enterFn != nil {
			f = c.GetTable().enterFn
		}
		f(c.App(), c.GetTable().GetModel(), c.Resource(), id)
		c.App().Flash().Info("Distribution: " + id)
	}
	return nil
}

// copyDomainCmd copies the CloudFront domain name (xxx.cloudfront.net) of
// the selected distribution. It never changes, so the listed one is used.
func (c *CloudFront) copyDomainCmd(evt *tcell.EventKey) *tcell.EventKey {
	t := c.GetTable()
	id := t.GetSelectedItem()
	if id == "" {
		return nil
	}
	copyDomainName(c.App(), id, t.GetSelectedCell(cloudFrontDomainCol))
	return nil
}

// copyDomainName copies the domain name of a distribution to the clipboard
// and flashes it, so it can also be read off the status bar.
func copyDomainName(app *App, id, domain string) {
	if domain == "" {
		app.Flash().Warnf("Distribution %s has no domain name", id)
		return
	}
	if err := writeClipboard(domain); err != nil {
		app.Flash().Errf("Domain name %s (could not copy it to the clipboard: %v)", domain, err)
		return
	}
	app.Flash().Infof("Domain name copied: %s", domain)
}
