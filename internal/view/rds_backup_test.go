package view

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewRDSBackup(t *testing.T) {
	v := NewRDSBackup("rds:b")
	require.Nil(t, v.Init(makeCtx()))
	assert.Equal(t, "rds:b", v.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyShiftI:   "Sort Snapshot-ID",
		ui.KeyShiftO:   "Sort Source",
		ui.KeyShiftK:   "Sort Kind",
		ui.KeyShiftY:   "Sort Type",
		ui.KeyShiftG:   "Sort Engine",
		ui.KeyShiftS:   "Sort Status",
		ui.KeyShiftT:   "Sort Created",
	} {
		a, ok := v.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
}

// Without a viewer the generic browser would open, with no Enter describe;
// without a registry entry the DAO and renderer would be nil.
func TestRDSBackupRegistered(t *testing.T) {
	m := loadCustomViewers()
	v, ok := m[internal.LowercaseRDSBackup]
	require.True(t, ok)
	_, isBackup := v.viewerFn("rds:b").(*RDSBackup)
	assert.True(t, isBackup)

	meta, ok := model.Registry[internal.LowercaseRDSBackup]
	require.True(t, ok)
	assert.NotNil(t, meta.DAO)
	assert.NotNil(t, meta.Renderer)
}

// App-level bindings run before the view's, and in tcell v2.13 a typed
// capital letter is the Ctrl key of that letter (e.g. 'C' is Ctrl-C, Quit).
// No backup view key may be taken at app level.
func TestRDSBackupKeysFreeAtAppLevel(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	v := NewRDSBackup("rds:b")
	require.Nil(t, v.Init(ctx))

	for k, a := range v.Actions() {
		if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
			continue
		}
		_, taken := app.HasAction(k)
		assert.False(t, taken, "%s (%s) is bound at app level", tcell.KeyNames[k], a.Description)
	}
}

func TestRDSBackupsKey(t *testing.T) {
	rds := NewRDS("rds")
	require.Nil(t, rds.Init(makeCtx()))
	a, ok := rds.Actions()[ui.KeyB]
	require.True(t, ok, "b is bound in the RDS view")
	assert.Equal(t, "View Backups", a.Description)
	assert.True(t, a.Visible, "b is shown in the key hints")

	var found bool
	for _, h := range rds.Hints() {
		if h.Mnemonic == "b" && h.Description == "View Backups" {
			found = true
		}
	}
	assert.True(t, found, "b in the RDS hints: %v", rds.Hints())
}

// The b key reads the instance, cluster and engine of the selected row.
func TestRDSBackupSourceOfRow(t *testing.T) {
	assert.Equal(t, aws.RDSBackupSource{InstanceId: "orders-db", Engine: "postgres"},
		rdsBackupSource("orders-db", "", "postgres 16.3"))
	assert.Equal(t, aws.RDSBackupSource{InstanceId: "shop-aurora-1", ClusterId: "shop-aurora", Engine: "aurora-mysql"},
		rdsBackupSource("shop-aurora-1", "shop-aurora", "aurora-mysql 8.0.mysql_aurora.3.05.2"))
	assert.Equal(t, aws.RDSBackupSource{InstanceId: "new-db"}, rdsBackupSource("new-db", "", ""))
}

// Drilling down from a DB instance filters only the backup view it opens.
// The source must not stay in the app context, or a later :rds:b would stay
// filtered.
func TestRDSShowBackupsScopesSource(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	rds := NewRDS("rds")
	require.Nil(t, rds.Init(ctx))
	src := aws.RDSBackupSource{InstanceId: "shop-aurora-1", ClusterId: "shop-aurora", Engine: "aurora-mysql"}

	rds.(*RDS).showBackups(src)

	assert.Nil(t, app.GetContext().Value(internal.RDSBackupSource), "the app context is restored")
	top, ok := app.Content.Top().(*RDSBackup)
	require.True(t, ok, "top view = %T, want *RDSBackup", app.Content.Top())
	b := top.ResourceViewer.(*Browser)
	assert.Equal(t, src, b.prepareContext().Value(internal.RDSBackupSource))
	assert.Equal(t, internal.LowercaseRDSBackup, top.Resource())
}

// A list that fails (e.g. RDS on LocalStack community) is flashed instead of
// leaving a silent empty view.
func TestRDSBackupListFailureFlashed(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	v := NewRDSBackup("rds:b")
	require.Nil(t, v.Init(ctx))

	v.Start()

	require.Len(t, app.Flash().Channel(), 1)
	m := <-app.Flash().Channel()
	assert.Equal(t, model.FlashErr, m.Level)
	assert.Equal(t, "Listing rds:b failed: no AWS session in context", m.Text)
	assert.Equal(t, 0, v.GetTable().GetRowCount())
}
