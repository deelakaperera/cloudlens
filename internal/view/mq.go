package view

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/one2nc/cloudlens/internal/ui"
)

// Seams for tests: the clipboard and the console URL lookup.
var (
	writeClipboard = clipboard.WriteAll
	mqConsoleURLs  = aws.GetMQConsoleURLs
)

// MQ is the Amazon MQ broker view.
type MQ struct {
	ResourceViewer
}

// NewMQ returns a new Amazon MQ broker viewer.
func NewMQ(resource string) ResourceViewer {
	var m MQ
	m.ResourceViewer = NewBrowser(resource)
	m.AddBindKeysFn(m.bindKeys)
	return &m
}

// bindKeys avoids Shift letters whose Ctrl twin is bound (C, D, E, P, Q, R,
// U, W): in tcell v2.13 a typed 'C' is tcell.KeyCtrlC, i.e. Quit.
func (m *MQ) bindKeys(aa ui.KeyActions) {
	aa.Add(ui.KeyActions{
		ui.KeyShiftI:    ui.NewKeyAction("Sort Broker-Id", m.GetTable().SortColCmd("Broker-Id", true), true),
		ui.KeyShiftN:    ui.NewKeyAction("Sort Name", m.GetTable().SortColCmd("Name", true), true),
		ui.KeyShiftG:    ui.NewKeyAction("Sort Engine", m.GetTable().SortColCmd("Engine", true), true),
		ui.KeyShiftM:    ui.NewKeyAction("Sort Deployment-Mode", m.GetTable().SortColCmd("Deployment-Mode", true), true),
		ui.KeyShiftS:    ui.NewKeyAction("Sort State", m.GetTable().SortColCmd("State", true), true),
		ui.KeyShiftT:    ui.NewKeyAction("Sort Created", m.GetTable().SortColCmd("Created", true), true),
		tcell.KeyEscape: ui.NewKeyAction("Back", m.App().PrevCmd, false),
		tcell.KeyEnter:  ui.NewKeyAction("View", m.enterCmd, true),
		ui.KeyC:         ui.NewKeyAction("Copy Console URL", m.copyConsoleURLCmd, true),
	})
}

func (m *MQ) enterCmd(evt *tcell.EventKey) *tcell.EventKey {
	id := m.GetTable().GetSelectedItem()
	if id != "" {
		f := describeResource
		if m.GetTable().enterFn != nil {
			f = m.GetTable().enterFn
		}
		f(m.App(), m.GetTable().GetModel(), m.Resource(), id)
		m.App().Flash().Info("Broker ID: " + id)
	}
	return nil
}

// copyConsoleURLCmd copies the web console URL of the selected broker. It
// describes the broker afresh, off the UI goroutine: the list is loaded once,
// and a broker that was still being created then may have a URL by now.
func (m *MQ) copyConsoleURLCmd(evt *tcell.EventKey) *tcell.EventKey {
	id := m.GetTable().GetSelectedItem()
	if id == "" {
		return nil
	}
	app := m.App()
	cfg, ok := app.GetContext().Value(internal.KeySession).(awsV2.Config)
	if !ok {
		app.Flash().Err(fmt.Errorf("no AWS session to look up broker %s", id))
		return nil
	}
	app.Flash().Infof("Looking up the console URL of broker %s...", id)
	go func() {
		urls, err := mqConsoleURLs(cfg, id)
		app.QueueUpdateDraw(func() {
			copyConsoleURL(app, id, urls, err)
		})
	}()
	return nil
}

// copyConsoleURL copies the first console URL of a broker to the clipboard
// and flashes it, so it can also be read off the status bar. An active/standby
// broker has a URL per instance; only the active one serves the console.
func copyConsoleURL(app *App, id string, urls []string, err error) {
	if err != nil {
		app.Flash().Errf("Console URL of broker %s: %v", id, err)
		return
	}
	if len(urls) == 0 {
		app.Flash().Warnf("Broker %s has no web console URL yet (is it running?)", id)
		return
	}
	others := ""
	if len(urls) > 1 {
		others = "; other instance: " + strings.Join(urls[1:], ", ")
	}
	if err := writeClipboard(urls[0]); err != nil {
		app.Flash().Errf("Console URL %s%s (could not copy it to the clipboard: %v)", urls[0], others, err)
		return
	}
	app.Flash().Infof("Console URL copied: %s%s", urls[0], others)
}
