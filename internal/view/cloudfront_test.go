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

func TestNewCloudFront(t *testing.T) {
	cf := NewCloudFront("cloudfront")
	require.Nil(t, cf.Init(makeCtx()))
	assert.Equal(t, "cloudfront", cf.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyC:        "Copy Domain Name",
		ui.KeyShiftI:   "Sort ID",
		ui.KeyShiftN:   "Sort Domain-Name",
		ui.KeyShiftA:   "Sort Aliases",
		ui.KeyShiftO:   "Sort Origins",
		ui.KeyShiftS:   "Sort Status",
		ui.KeyShiftM:   "Sort Comment",
		ui.KeyShiftT:   "Sort Last-Modified",
	} {
		a, ok := cf.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
}

// The cloudfront resource has a dedicated viewer: without it the generic
// browser would open, with no Enter describe and no c.
func TestCloudFrontRegistered(t *testing.T) {
	m := loadCustomViewers()
	v, ok := m[internal.LowercaseCloudFront]
	require.True(t, ok)
	_, isCF := v.viewerFn("cloudfront").(*CloudFront)
	assert.True(t, isCF)

	meta, ok := model.Registry[internal.LowercaseCloudFront]
	require.True(t, ok)
	assert.NotNil(t, meta.DAO)
	assert.NotNil(t, meta.Renderer)
}

// App-level bindings run before the view's, and in tcell v2.13 a typed
// capital letter is the Ctrl key of that letter (e.g. 'C' is Ctrl-C, Quit).
// No CloudFront key may be taken at app level.
func TestCloudFrontKeysFreeAtAppLevel(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	cf := NewCloudFront("cloudfront")
	require.Nil(t, cf.Init(ctx))

	for k, a := range cf.Actions() {
		if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
			continue
		}
		_, taken := app.HasAction(k)
		assert.False(t, taken, "%s (%s) is bound at app level", tcell.KeyNames[k], a.Description)
	}
}

// With no distribution selected, c does nothing.
func TestCloudFrontCopyNoSelection(t *testing.T) {
	app := NewApp()
	cf := NewCloudFront("cloudfront")
	require.Nil(t, cf.Init(context.WithValue(context.Background(), internal.KeyApp, app)))
	assert.Nil(t, cf.(*CloudFront).copyDomainCmd(keyEvt('c')))
	assert.Empty(t, app.Flash().Channel())
}

func TestCopyDomainName(t *testing.T) {
	var copied []string
	orig := writeClipboard
	t.Cleanup(func() { writeClipboard = orig })

	for name, tc := range map[string]struct {
		domain  string
		clipErr error
		level   model.FlashLevel
		msg     string
		copied  []string
	}{
		"copied": {
			domain: "d111.cloudfront.net",
			level:  model.FlashInfo,
			msg:    "Domain name copied: d111.cloudfront.net",
			copied: []string{"d111.cloudfront.net"},
		},
		"no domain": {
			level: model.FlashWarn,
			msg:   "Distribution E1 has no domain name",
		},
		"no clipboard: domain still shown": {
			domain:  "d111.cloudfront.net",
			clipErr: errors.New("no xclip"),
			level:   model.FlashErr,
			msg:     "Domain name d111.cloudfront.net (could not copy it to the clipboard: no xclip)",
			copied:  []string{"d111.cloudfront.net"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			copied = nil
			writeClipboard = func(s string) error {
				copied = append(copied, s)
				return tc.clipErr
			}
			app := NewApp()
			copyDomainName(app, "E1", tc.domain)

			require.Len(t, app.Flash().Channel(), 1)
			m := <-app.Flash().Channel()
			assert.Equal(t, tc.level, m.Level)
			assert.Equal(t, tc.msg, m.Text)
			assert.Equal(t, tc.copied, copied)
		})
	}
}

// A list that fails (e.g. CloudFront on LocalStack community) is flashed
// instead of leaving a silent empty view.
func TestCloudFrontListFailureFlashed(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	cf := NewCloudFront("cloudfront")
	require.Nil(t, cf.Init(ctx))

	cf.Start()

	require.Len(t, app.Flash().Channel(), 1)
	m := <-app.Flash().Channel()
	assert.Equal(t, model.FlashErr, m.Level)
	assert.Equal(t, "Listing cloudfront failed: no AWS session in context", m.Text)
	assert.Equal(t, 0, cf.GetTable().GetRowCount())
}
