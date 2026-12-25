package view

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/rs/zerolog/log"
)

const (
	DefaultRefreshRate = time.Second * 20
)

// Table represents a table viewer.
type Table struct {
	*ui.Table

	app        *App
	enterFn    EnterFunc
	bindKeysFn []BindKeysFunc
	filterBuff *model.FishBuff
}

// NewTable returns a new viewer.
func NewTable(res string) *Table {
	t := Table{
		Table:      ui.NewTable(res),
		filterBuff: model.NewFishBuff('/', model.FilterBuffer),
	}
	return &t
}

// Init initializes the component.
func (t *Table) Init(ctx context.Context) (err error) {
	if t.app, err = extractApp(ctx); err != nil {
		return err
	}

	t.Table.Init(ctx)
	t.SetInputCapture(t.keyboard)
	t.filterBuff.AddListener(t.app.App)
	t.filterBuff.AddListener(t)
	t.bindKeys()
	t.GetModel().SetRefreshRate(DefaultRefreshRate)

	return nil
}

// App returns the current app handle.
func (t *Table) App() *App {
	return t.app
}

// Start runs the component.
func (t *Table) Start() {
}

// Stop terminates the component.
func (t *Table) Stop() {
}

// SetEnterFn specifies the default enter behavior.
func (t *Table) SetEnterFn(f EnterFunc) {
	t.enterFn = f
}

func (t *Table) keyboard(evt *tcell.EventKey) *tcell.EventKey {
	key := evt.Key()
	if key == tcell.KeyUp || key == tcell.KeyDown {
		return evt
	}

	// Esc drops an active filter before it means "Back".
	if key == tcell.KeyEscape && t.Filter() != "" {
		t.filterBuff.ClearText(true)
		return nil
	}

	if a, ok := t.Actions()[ui.AsKey(evt)]; ok {
		return a.Action(evt)
	}

	return evt
}

func (t *Table) bindKeys() {
	t.Actions().Add(ui.KeyActions{
		tcell.KeyCtrlW: ui.NewKeyAction("Toggle Wide", t.toggleWideCmd, false),
		ui.KeyHelp:     ui.NewKeyAction("Help", t.App().helpCmd, true),
		ui.KeyZ:        ui.NewKeyAction("CSV", t.importAsCSV, true),
		ui.KeySlash:    ui.NewKeyAction("Filter", t.activateFilterCmd, true),
	})
}

// activateFilterCmd opens the prompt to filter the loaded rows, vim-style.
func (t *Table) activateFilterCmd(evt *tcell.EventKey) *tcell.EventKey {
	if t.app.InCmdMode() {
		return evt
	}
	t.app.ResetPrompt(t.filterBuff)
	// Redraw the prompt: it keeps listening while hidden, so it may hold stale text.
	t.filterBuff.SetText(t.filterBuff.GetText(), "")

	return nil
}

// BufferChanged applies the filter as it is typed.
func (t *Table) BufferChanged(_, _ string) {
	t.applyFilter()
}

// BufferCompleted applies the filter once input is accepted or cleared.
func (t *Table) BufferCompleted(_, _ string) {
	t.applyFilter()
}

// BufferActive indicates the filter prompt opened or closed.
func (*Table) BufferActive(bool, model.BufferKind) {}

// applyFilter updates the rows on the UI goroutine: buffer events can also
// fire from the buffer's key-entry timer goroutine. Queued updates may run out
// of order, so each one reads the buffer's current text.
func (t *Table) applyFilter() {
	t.app.QueueUpdateDraw(func() {
		t.SetFilter(t.filterBuff.GetText())
	})
}

// Name returns the table name.
func (t *Table) Name() string { return t.Table.Resource() }

// AddBindKeysFn adds additional key bindings.
func (t *Table) AddBindKeysFn(f BindKeysFunc) {
	t.bindKeysFn = append(t.bindKeysFn, f)
}

func (t *Table) toggleWideCmd(evt *tcell.EventKey) *tcell.EventKey {
	t.ToggleWide()
	return nil
}
func (t *Table) importAsCSV(evt *tcell.EventKey) *tcell.EventKey {

	var tableData [][]string
	rowCount := t.GetRowCount()
	colCount := t.GetColumnCount()
	for i := 0; i < rowCount; i++ {
		var row []string
		for j := 0; j < colCount; j++ {
			text := t.GetCell(i, j).Text
			text = decolorize(text)
			row = append(row, text)
		}
		tableData = append(tableData, row)
	}
	// The title also carries the active filter, so name the file after the resource.
	resName := strings.ToUpper(t.Resource())

	usr, err := user.Current()
	if err != nil {
		log.Info().Msg(fmt.Sprintf("error in getting the machine's user: %v", err))
	}
	path := usr.HomeDir + "/cloudlens/csv/"
	err = os.MkdirAll(path, os.ModePerm)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("error in creating csv directory: %v", err))
	}

	var profile, region, projectID string
	var fileSuffix string
	cloud := t.app.context.Value(internal.KeySelectedCloud).(string)
	switch cloud {
	case internal.AWS:
		_, profile = t.app.profile().GetCurrentOption()
		_, region = t.app.region().GetCurrentOption()

		if resName == "S3" || strings.Contains(resName, "IAM") {
			fileSuffix = resName + "-" + profile + ".csv"
		} else {
			fileSuffix = resName + "-" + profile + "-" + region + ".csv"
		}
	case internal.GCP:
		_, projectID = t.app.project().GetCurrentOption()
		fileSuffix = resName + "-" + projectID + ".csv"
	}

	path = filepath.Join(path + "/" + fileSuffix)

	file, err := os.Create(path)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("error in creating csv file: %v", err))
	}
	writer := csv.NewWriter(file)
	for _, record := range tableData {
		err := writer.Write(record)
		if err != nil {
			log.Info().Msg(fmt.Sprintf("error in writing records to csv file: %v", err))
		}
	}
	writer.Flush()
	t.app.Flash().Info("CSV file created and CSV file path copied to clipboard.")
	clipboard.WriteAll(path)
	return nil
}

func decolorize(input string) string {
	input = strings.Replace(input, "↑", "", 1)
	input = strings.Replace(input, "↓", "", 1)
	re := regexp.MustCompile(`\[.*?\]`)
	return re.ReplaceAllString(input, "")
}
