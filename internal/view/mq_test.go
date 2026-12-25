package view

import (
	"context"
	"errors"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMQ(t *testing.T) {
	mq := NewMQ("mq")
	require.Nil(t, mq.Init(makeCtx()))
	assert.Equal(t, "mq", mq.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyC:        "Copy Console URL",
		ui.KeyShiftI:   "Sort Broker-Id",
		ui.KeyShiftN:   "Sort Name",
		ui.KeyShiftG:   "Sort Engine",
		ui.KeyShiftM:   "Sort Deployment-Mode",
		ui.KeyShiftS:   "Sort State",
		ui.KeyShiftT:   "Sort Created",
	} {
		a, ok := mq.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
	assert.Equal(t, 13, len(mq.Hints()))
}

// App-level bindings run before the view's, and in tcell v2.13 a typed
// capital letter is the Ctrl key of that letter (e.g. 'C' is Ctrl-C, Quit).
// No MQ key may be taken at app level.
func TestMQKeysFreeAtAppLevel(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	mq := NewMQ("mq")
	require.Nil(t, mq.Init(ctx))

	for k, a := range mq.Actions() {
		if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
			continue
		}
		_, taken := app.HasAction(k)
		assert.False(t, taken, "%s (%s) is bound at app level", tcell.KeyNames[k], a.Description)
	}
}

// With no broker selected, c does nothing.
func TestMQCopyNoSelection(t *testing.T) {
	app := NewApp()
	mq := NewMQ("mq")
	require.Nil(t, mq.Init(context.WithValue(context.Background(), internal.KeyApp, app)))
	assert.Nil(t, mq.(*MQ).copyConsoleURLCmd(keyEvt('c')))
	assert.Empty(t, app.Flash().Channel())
}

func TestCopyConsoleURL(t *testing.T) {
	var copied []string
	orig := writeClipboard
	t.Cleanup(func() { writeClipboard = orig })
	stubClipboard := func(err error) {
		copied = nil
		writeClipboard = func(s string) error {
			copied = append(copied, s)
			return err
		}
	}

	for name, tc := range map[string]struct {
		urls    []string
		err     error
		clipErr error
		level   model.FlashLevel
		msg     string
		copied  []string
	}{
		"single instance": {
			urls:   []string{"https://b-1-1.mq.us-east-1.amazonaws.com:8162"},
			level:  model.FlashInfo,
			msg:    "Console URL copied: https://b-1-1.mq.us-east-1.amazonaws.com:8162",
			copied: []string{"https://b-1-1.mq.us-east-1.amazonaws.com:8162"},
		},
		"active/standby": {
			urls:   []string{"https://b-1-1:8162", "https://b-1-2:8162"},
			level:  model.FlashInfo,
			msg:    "Console URL copied: https://b-1-1:8162; other instance: https://b-1-2:8162",
			copied: []string{"https://b-1-1:8162"},
		},
		"no URL yet": {
			level: model.FlashWarn,
			msg:   "Broker b-1 has no web console URL yet (is it running?)",
		},
		"describe failed": {
			err:   errors.New("NotFoundException: gone"),
			level: model.FlashErr,
			msg:   "Console URL of broker b-1: NotFoundException: gone",
		},
		"no clipboard: URL still shown": {
			urls:    []string{"https://b-1-1:8162"},
			clipErr: errors.New("no xclip"),
			level:   model.FlashErr,
			msg:     "Console URL https://b-1-1:8162 (could not copy it to the clipboard: no xclip)",
			copied:  []string{"https://b-1-1:8162"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			stubClipboard(tc.clipErr)
			app := NewApp()
			copyConsoleURL(app, "b-1", tc.urls, tc.err)

			require.Len(t, app.Flash().Channel(), 1)
			m := <-app.Flash().Channel()
			assert.Equal(t, tc.level, m.Level)
			assert.Equal(t, tc.msg, m.Text)
			assert.Equal(t, tc.copied, copied)
		})
	}
}

// A list that fails (e.g. Amazon MQ on LocalStack community) is flashed
// instead of leaving a silent empty view.
func TestMQListFailureFlashed(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	mq := NewMQ("mq")
	require.Nil(t, mq.Init(ctx))

	mq.Start()

	require.Len(t, app.Flash().Channel(), 1)
	m := <-app.Flash().Channel()
	assert.Equal(t, model.FlashErr, m.Level)
	assert.Equal(t, "Listing mq failed: no AWS session in context", m.Text)
	assert.Equal(t, 0, mq.GetTable().GetRowCount())
}
