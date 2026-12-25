package view

import (
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/stretchr/testify/assert"
)

// In tcell v2.13 typed capitals equal Ctrl keys ('C' == tcell.KeyCtrlC,
// 'E' == tcell.KeyCtrlE). While a prompt is open they must reach the prompt as
// text instead of running the app's Quit or ToggleHeader bindings.
func TestAppKeyboardLetsPromptTypeCapitals(t *testing.T) {
	_, app := newTestLiveView(t)
	app.App.Init()
	app.bindKeys()

	buff := model.NewFishBuff('/', model.FilterBuffer)
	app.ResetPrompt(buff)

	for _, r := range []rune{'C', 'E', 'Q', 'U'} {
		evt := tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)
		assert.Equal(t, evt, app.keyboard(evt), string(r))
	}

	// Real Ctrl keys still reach the app bindings.
	assert.Nil(t, app.keyboard(tcell.NewEventKey(tcell.KeyCtrlE, 0, tcell.ModCtrl)))
}
