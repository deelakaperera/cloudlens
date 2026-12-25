package view

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRDS(t *testing.T) {
	rds := NewRDS("rds")
	require.Nil(t, rds.Init(makeCtx()))
	assert.Equal(t, "rds", rds.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyShiftI:   "Sort DB-Identifier",
		ui.KeyShiftL:   "Sort Cluster",
		ui.KeyShiftG:   "Sort Engine",
		ui.KeyShiftA:   "Sort Class",
		ui.KeyShiftS:   "Sort Status",
		ui.KeyShiftT:   "Sort Created",
	} {
		a, ok := rds.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
}

// The rds resource has a dedicated viewer: without it the generic browser
// would open, with no Enter describe.
func TestRDSRegistered(t *testing.T) {
	m := loadCustomViewers()
	v, ok := m[internal.LowercaseRDS]
	require.True(t, ok)
	_, isRDS := v.viewerFn("rds").(*RDS)
	assert.True(t, isRDS)

	meta, ok := model.Registry[internal.LowercaseRDS]
	require.True(t, ok)
	assert.NotNil(t, meta.DAO)
	assert.NotNil(t, meta.Renderer)
}

// App-level bindings run before the view's, and in tcell v2.13 a typed
// capital letter is the Ctrl key of that letter (e.g. 'C' is Ctrl-C, Quit).
// No RDS key may be taken at app level.
func TestRDSKeysFreeAtAppLevel(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	rds := NewRDS("rds")
	require.Nil(t, rds.Init(ctx))

	for k, a := range rds.Actions() {
		if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
			continue
		}
		_, taken := app.HasAction(k)
		assert.False(t, taken, "%s (%s) is bound at app level", tcell.KeyNames[k], a.Description)
	}
}

// A list that fails (e.g. RDS on LocalStack community) is flashed instead of
// leaving a silent empty view.
func TestRDSListFailureFlashed(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	rds := NewRDS("rds")
	require.Nil(t, rds.Init(ctx))

	rds.Start()

	require.Len(t, app.Flash().Channel(), 1)
	m := <-app.Flash().Channel()
	assert.Equal(t, model.FlashErr, m.Level)
	assert.Equal(t, "Listing rds failed: no AWS session in context", m.Text)
	assert.Equal(t, 0, rds.GetTable().GetRowCount())
}
