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

func TestNewEKS(t *testing.T) {
	v := NewEKS("eks")
	require.Nil(t, v.Init(makeCtx()))
	assert.Equal(t, "eks", v.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyN:        "View Node Groups",
		ui.KeyShiftN:   "Sort Name",
		ui.KeyShiftS:   "Sort Status",
		ui.KeyShiftV:   "Sort Version",
		ui.KeyShiftG:   "Sort Node-Groups",
		ui.KeyShiftT:   "Sort Created",
	} {
		a, ok := v.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}

	var found bool
	for _, h := range v.Hints() {
		if h.Mnemonic == "n" && h.Description == "View Node Groups" {
			found = true
		}
	}
	assert.True(t, found, "n in the EKS hints: %v", v.Hints())
}

func TestNewEKSNodegroup(t *testing.T) {
	v := NewEKSNodegroup("eks:n")
	require.Nil(t, v.Init(makeCtx()))
	assert.Equal(t, "eks:n", v.Name())

	for k, desc := range map[tcell.Key]string{
		tcell.KeyEnter: "View",
		ui.KeyShiftN:   "Sort Name",
		ui.KeyShiftL:   "Sort Cluster",
		ui.KeyShiftS:   "Sort Status",
		ui.KeyShiftY:   "Sort Capacity",
		ui.KeyShiftI:   "Sort Instance-Types",
		ui.KeyShiftA:   "Sort AMI-Type",
		ui.KeyShiftV:   "Sort Version",
		ui.KeyShiftT:   "Sort Created",
	} {
		a, ok := v.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
}

// Without a viewer the generic browser would open, with no Enter describe
// and no n drill-down; without a registry entry the DAO and renderer would
// be nil.
func TestEKSRegistered(t *testing.T) {
	m := loadCustomViewers()
	v, ok := m[internal.LowercaseEKS]
	require.True(t, ok)
	_, isEKS := v.viewerFn("eks").(*EKS)
	assert.True(t, isEKS)

	v, ok = m[internal.LowercaseEKSNodegroup]
	require.True(t, ok)
	_, isNodegroup := v.viewerFn("eks:n").(*EKSNodegroup)
	assert.True(t, isNodegroup)

	for _, res := range []string{internal.LowercaseEKS, internal.LowercaseEKSNodegroup} {
		meta, ok := model.Registry[res]
		require.True(t, ok, res)
		assert.NotNil(t, meta.DAO, res)
		assert.NotNil(t, meta.Renderer, res)
	}
}

// App-level bindings run before the view's, and in tcell v2.13 a typed
// capital letter is the Ctrl key of that letter (e.g. 'C' is Ctrl-C, Quit).
// No EKS view key may be taken at app level.
func TestEKSKeysFreeAtAppLevel(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()

	for _, v := range []ResourceViewer{NewEKS("eks"), NewEKSNodegroup("eks:n")} {
		require.Nil(t, v.Init(ctx))
		for k, a := range v.Actions() {
			if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
				continue
			}
			_, taken := app.HasAction(k)
			assert.False(t, taken, "%s: %s (%s) is bound at app level", v.Name(), tcell.KeyNames[k], a.Description)
		}
	}
}

// Drilling down from a cluster filters only the node group view it opens.
// The cluster must not stay in the app context, or a later :eks:n would stay
// filtered.
func TestEKSShowNodegroupsScopesCluster(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	eks := NewEKS("eks")
	require.Nil(t, eks.Init(ctx))

	eks.(*EKS).showNodegroups("prod")

	assert.Nil(t, app.GetContext().Value(internal.EKSNodegroupCluster), "the app context is restored")
	top, ok := app.Content.Top().(*EKSNodegroup)
	require.True(t, ok, "top view = %T, want *EKSNodegroup", app.Content.Top())
	b := top.ResourceViewer.(*Browser)
	assert.Equal(t, "prod", b.prepareContext().Value(internal.EKSNodegroupCluster))
	assert.Equal(t, internal.LowercaseEKSNodegroup, top.Resource())
}

// A list that fails (e.g. EKS on LocalStack community) is flashed instead
// of leaving a silent empty view.
func TestEKSListFailureFlashed(t *testing.T) {
	for _, v := range []ResourceViewer{NewEKS("eks"), NewEKSNodegroup("eks:n")} {
		app := NewApp()
		ctx := context.WithValue(context.Background(), internal.KeyApp, app)
		app.SetContext(ctx)
		require.Nil(t, v.Init(ctx))

		v.Start()

		require.Len(t, app.Flash().Channel(), 1)
		m := <-app.Flash().Channel()
		assert.Equal(t, model.FlashErr, m.Level)
		assert.Equal(t, "Listing "+v.Name()+" failed: no AWS session in context", m.Text)
		assert.Equal(t, 0, v.GetTable().GetRowCount())
	}
}
