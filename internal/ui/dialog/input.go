package dialog

import (
	"github.com/derailed/tview"
	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/ui"
)

const inputKey = "input"

// ShowInput pops a dialog with one text field prefilled with value.
// Enter or OK passes the text to onOK, which returns true to close the dialog.
// Esc or Cancel closes the dialog without calling onOK.
func ShowInput(pages *ui.Pages, title, label, value string, onOK func(text string) bool) {
	f := tview.NewForm()
	f.SetItemPadding(0)
	f.SetButtonsAlign(tview.AlignCenter).
		SetButtonBackgroundColor(tcell.ColorDarkSlateBlue).
		SetButtonTextColor(tcell.ColorBlack.TrueColor()).
		SetLabelColor(tcell.ColorWhite.TrueColor()).
		SetFieldTextColor(tcell.ColorBlack.TrueColor()).
		SetFieldBackgroundColor(tcell.ColorLightGray)

	field := tview.NewInputField().
		SetLabel(label).
		SetText(value)
	dismiss := func() { pages.RemovePage(inputKey) }
	submit := func() {
		if onOK(field.GetText()) {
			dismiss()
		}
	}
	// Handle Enter here: the form's own Enter handling would move focus to the
	// next button after the page is gone.
	field.SetInputCapture(func(evt *tcell.EventKey) *tcell.EventKey {
		if evt.Key() == tcell.KeyEnter {
			submit()
			return nil
		}
		return evt
	})
	f.AddFormItem(field)
	f.AddButton("OK", submit)
	f.AddButton("Cancel", dismiss)
	for i := 0; i < f.GetButtonCount(); i++ {
		if b := f.GetButton(i); b != nil {
			b.SetBackgroundColorActivated(tcell.ColorDodgerBlue)
			b.SetLabelColorActivated(tcell.ColorBlack.TrueColor())
		}
	}
	f.SetFocus(0)

	modal := tview.NewModalForm("<"+title+">", f)
	modal.SetBackgroundColor(tcell.ColorBlack.TrueColor())
	modal.SetBorderColor(tcell.ColorBlue)
	modal.SetDoneFunc(func(int, string) { dismiss() })
	pages.AddPage(inputKey, modal, false, false)
	pages.ShowPage(inputKey)
}
