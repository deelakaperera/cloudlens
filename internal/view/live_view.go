package view

import (
	"context"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render/details"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/rs/zerolog/log"
	"github.com/sahilm/fuzzy"
)

const liveViewTitleFmt = "[fg:bg:b] %s([hilite:bg:b]%s[fg:bg:-])[fg:bg:-] "

// noDetailsHint replaces an empty details page.
const noDetailsHint = "(no details: press j for the JSON)\n"

// LiveView represents a live text viewer.
type LiveView struct {
	*tview.Flex

	title        string
	resource     string
	model        model.ResourceViewer
	text         *tview.TextView
	actions      ui.KeyActions
	app          *App
	cmdBuff      *model.FishBuff
	search       ui.TextSearch
	raw          string
	content      string
	cancel       context.CancelFunc
	fullScreen   bool
	managedField bool
	autoRefresh  bool
	// details shows the rendered details instead of the raw JSON. It is the
	// default; KeyJ toggles the raw JSON.
	details bool
	// failed is set while the view shows a describe error instead of content.
	failed bool
}

// NewLiveView returns a live viewer.
func NewLiveView(app *App, title string, m model.ResourceViewer) *LiveView {
	v := LiveView{
		Flex:    tview.NewFlex(),
		text:    tview.NewTextView(),
		app:     app,
		title:   title,
		actions: make(ui.KeyActions),
		cmdBuff: model.NewFishBuff('/', model.FilterBuffer),
		model:   m,
		details: true,
	}
	v.AddItem(v.text, 0, 1, true)

	return &v
}

// Init initializes the viewer.
func (v *LiveView) Init(_ context.Context) error {
	if v.title != "" {
		v.SetBorder(true)
	}
	// Details are not wrapped, so their tables stay aligned; JSON wraps.
	v.text.SetScrollable(true).SetWrap(!v.details).SetRegions(true)
	v.text.SetDynamicColors(true)
	v.text.SetHighlightColor(tcell.ColorOrange)
	v.SetTitleColor(tcell.ColorAqua)
	v.SetInputCapture(v.keyboard)
	v.SetBorderPadding(0, 0, 1, 1)

	v.cmdBuff.AddListener(v)

	v.bindKeys()
	v.SetInputCapture(v.keyboard)
	v.model.AddListener(v)
	v.updateTitle()
	return nil
}

// InCmdMode checks if prompt is active.
func (v *LiveView) InCmdMode() bool {
	return v.cmdBuff.InCmdMode()
}

// ResourceFailed notifies when their is an issue.
func (v *LiveView) ResourceFailed(err error) {
	v.failed = true
	v.text.SetTextAlign(tview.AlignCenter)
	x, _, w, _ := v.GetRect()
	v.text.SetText(cowTalk(err.Error(), x+w))
}

// ResourceChanged notifies when the described resource changes.
func (v *LiveView) ResourceChanged(lines []string, _ fuzzy.Matches) {
	raw := strings.Join(lines, "\n")
	v.app.QueueUpdateDraw(func() {
		v.update(raw)
	})
}

// update shows newly described JSON in the current mode.
func (v *LiveView) update(raw string) {
	v.failed = false
	v.text.SetTextAlign(tview.AlignLeft)
	if v.text.GetText(true) == "" {
		v.text.ScrollToBeginning()
	}
	v.raw = raw
	v.setContent(v.display(raw))
}

// display returns the text to show for the described JSON in the current
// mode: its rendered details, or the JSON itself.
func (v *LiveView) display(raw string) string {
	if !v.details {
		return raw
	}
	if out := details.Render(v.resource, raw); out != details.NoDetails {
		return out
	}
	// Details is the default mode: point at the JSON rather than show nothing.
	return noDetailsHint
}

// setContent sets the plain text on display. The '/' search runs over it, so
// a view that shows another form of the resource passes that text here.
func (v *LiveView) setContent(text string) {
	v.content = text
	v.render(false)
}

// render redraws the content with the search matches highlighted. scroll
// brings the current match into view.
func (v *LiveView) render(scroll bool) {
	v.text.SetText(v.search.Markup(v.content))
	if v.search.Current() < 0 {
		v.text.Highlight()
	} else {
		v.text.Highlight(ui.SearchRegion)
		if scroll {
			v.text.ScrollToHighlight()
		}
	}
	v.updateTitle()
}

func (v *LiveView) updateTitle() {
	title := v.model.GetPath()
	if !v.details {
		// No color tags: derailed/tview draws a stray "…" on any title that has them.
		title += " <json>"
	}
	if q := v.search.Query(); q != "" {
		title += " " + ui.QueryTitle(q, v.search.Current()+1, v.search.Count())
	}
	v.SetTitle(title)
}

// BufferChanged searches as the query is typed.
func (v *LiveView) BufferChanged(_, _ string) {
	v.queueSearch()
}

// BufferCompleted searches once the query is accepted or cleared.
func (v *LiveView) BufferCompleted(_, _ string) {
	v.queueSearch()
}

// BufferActive indicates the buff activity changed.
func (v *LiveView) BufferActive(state bool, k model.BufferKind) {
	v.app.BufferActive(state, k)
}

// queueSearch applies the query on the UI goroutine: buffer events can also
// fire from the buffer's key-entry timer goroutine. Queued updates may run out
// of order, so each one reads the buffer's current text.
func (v *LiveView) queueSearch() {
	v.app.QueueUpdateDraw(func() {
		v.applySearch(v.cmdBuff.GetText())
	})
}

// applySearch highlights the matches of q and scrolls to the first one.
func (v *LiveView) applySearch(q string) {
	if q == v.search.Query() {
		return
	}
	v.search.SetQuery(q)
	v.render(true)
}

func (v *LiveView) bindKeys() {
	v.actions.Set(ui.KeyActions{
		tcell.KeyEscape: ui.NewKeyAction("Back", v.resetCmd, false),
		ui.KeySlash:     ui.NewKeyAction("Search", v.activateCmd, true),
		ui.KeyN:         ui.NewKeyAction("Next Match", v.nextCmd, true),
		ui.KeyShiftN:    ui.NewKeyAction("Prev Match", v.prevCmd, true),
		ui.KeyJ:         ui.NewKeyAction("Toggle Json", v.toggleJsonCmd, true),
		ui.KeyF:         ui.NewKeyAction("Toggle FullScreen", v.toggleFullScreenCmd, true),
		ui.KeyR:         ui.NewKeyAction("Toggle Auto-Refresh", v.toggleRefreshCmd, true),
		ui.KeyC:         ui.NewKeyAction("Copy Json", v.copyJson, true),
	})
}

// ToggleRefreshCmd is used for pausing the refreshing of data on config map and secrets.
func (v *LiveView) toggleRefreshCmd(evt *tcell.EventKey) *tcell.EventKey {
	v.autoRefresh = !v.autoRefresh
	if v.autoRefresh {
		v.Start()
		v.app.Flash().Info("Auto-refresh is enabled")
		return nil
	}
	v.Stop()
	v.app.Flash().Info("Auto-refresh is disabled")

	return nil
}

func (v *LiveView) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	if a, ok := v.actions[ui.AsKey(evt)]; ok {
		return a.Action(evt)
	}

	return evt
}

// copyJson copies the resource JSON as described, without search markup.
func (v *LiveView) copyJson(evt *tcell.EventKey) *tcell.EventKey {
	if err := clipboard.WriteAll(v.raw); err != nil {
		v.app.Flash().Err(err)
		return nil
	}
	v.app.Flash().Info("Text Copied to Clipboard.")
	return nil
}

// StylesChanged notifies the skin changed.
// func (v *LiveView) StylesChanged(s *config.Styles) {
// 	v.SetBackgroundColor(v.app.Styles.BgColor())
// 	v.text.SetTextColor(v.app.Styles.FgColor())
// 	v.SetBorderFocusColor(v.app.Styles.Frame().Border.FocusColor.Color())
// 	v.ResourceChanged(v.model.Peek(), nil)
// }

// Actions returns menu actions.
func (v *LiveView) Actions() ui.KeyActions {
	return v.actions
}

// Name returns the component name.
func (v *LiveView) Name() string { return v.title }

// Start starts the view updater.
func (v *LiveView) Start() {
	if v.autoRefresh {
		var ctx context.Context
		ctx, v.cancel = context.WithCancel(v.defaultCtx())

		if err := v.model.Watch(ctx); err != nil {
			log.Error().Err(err).Msgf("LiveView watcher failed")
		}
		return
	}
	if err := v.model.Refresh(v.app.context); err != nil {
		log.Error().Err(err).Msgf("refresh failed")
	}
}

// defaultCtx derives from the app context: describe DAOs read the cloud
// session from it, and without one auto-refresh blanks the view.
func (v *LiveView) defaultCtx() context.Context {
	return context.WithValue(v.app.GetContext(), internal.KeyFactory, v.app)
}

// Stop terminates the updater.
func (v *LiveView) Stop() {
	if v.cancel != nil {
		v.cancel()
		v.cancel = nil
	}
	// v.app.Styles.RemoveListener(v)
}

// Hints returns menu hints.
func (v *LiveView) Hints() model.MenuHints {
	return v.actions.Hints()
}

// ExtraHints returns additional hints.
func (v *LiveView) ExtraHints() map[string]string {
	return nil
}

// func (v *LiveView) toggleManagedCmd(evt *tcell.EventKey) *tcell.EventKey {
// 	if v.app.InCmdMode() {
// 		return evt
// 	}

// 	v.managedField = !v.managedField
// 	v.model.SetOptions(v.defaultCtx(), map[string]bool{model.ManagedFieldsOpts: v.managedField})

// 	return nil
// }

func (v *LiveView) toggleFullScreenCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}

	v.fullScreen = !v.fullScreen
	v.SetFullScreen(v.fullScreen)
	v.Box.SetBorder(!v.fullScreen)
	if v.fullScreen {
		v.Box.SetBorderPadding(0, 0, 0, 0)
	} else {
		v.Box.SetBorderPadding(0, 0, 1, 1)
	}

	return nil
}

// toggleJsonCmd switches between the rendered details and the raw JSON.
// The '/' search stays active and runs over the text now shown. Details are
// not wrapped, so their tables stay aligned; Left/Right scroll them.
// The key replaces tview's vim-style 'j' (line down); Down still scrolls.
func (v *LiveView) toggleJsonCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}
	v.details = !v.details
	v.text.SetWrap(!v.details)
	if v.failed {
		// Keep the error on screen; the next successful load uses the new mode.
		v.updateTitle()
		return nil
	}
	v.text.ScrollToBeginning()
	v.setContent(v.display(v.raw))
	if v.search.Current() >= 0 {
		v.text.ScrollToHighlight()
	}

	return nil
}

// activateCmd opens the prompt to search the text, vim-style.
func (v *LiveView) activateCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.app.InCmdMode() {
		return evt
	}
	v.app.ResetPrompt(v.cmdBuff)
	// Redraw the prompt: it keeps listening while hidden, so it may hold stale text.
	v.cmdBuff.SetText(v.cmdBuff.GetText(), "")

	return nil
}

func (v *LiveView) nextCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.search.Query() == "" {
		return evt
	}
	v.search.Next()
	v.render(true)

	return nil
}

func (v *LiveView) prevCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.search.Query() == "" {
		return evt
	}
	v.search.Prev()
	v.render(true)

	return nil
}

// resetCmd drops an active search before it means "Back".
func (v *LiveView) resetCmd(evt *tcell.EventKey) *tcell.EventKey {
	if v.search.Query() != "" || !v.cmdBuff.Empty() {
		v.cmdBuff.ClearText(true)
		v.applySearch("")
		return nil
	}

	return v.app.PrevCmd(evt)
}

// func (v *LiveView) saveCmd(evt *tcell.EventKey) *tcell.EventKey {
// 	if path, err := saveYAML(v.app.Config.K9s.GetScreenDumpDir(), v.app.Config.K9s.CurrentContextDir(), v.title, v.text.GetText(true)); err != nil {
// 		v.app.Flash().Err(err)
// 	} else {
// 		v.app.Flash().Infof("Log %s saved successfully!", path)
// 	}

// 	return nil
// }
