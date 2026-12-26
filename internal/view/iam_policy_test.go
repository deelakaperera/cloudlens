package view

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each sort key names a column of the header and is free at app level, where
// a typed capital letter is the Ctrl key of that letter.
func TestNewIamPolicy(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()

	v := NewIamPolicy(internal.LowercaseIamPolicy)
	require.Nil(t, v.Init(ctx))
	for k, col := range map[tcell.Key]string{
		ui.KeyShiftN: "Policy-Name",
		ui.KeyShiftY: "Type",
		ui.KeyShiftA: "Attached-To",
		ui.KeyShiftT: "Created",
	} {
		assert.Equal(t, "Sort "+col, v.Actions()[k].Description)
		assert.GreaterOrEqual(t, render.IamPolicy{}.Header().IndexOf(col, false), 0, col)
	}
	for k, a := range v.Actions() {
		if k == tcell.KeyEscape || a.Shared {
			continue
		}
		_, taken := app.HasAction(k)
		assert.False(t, taken, "%s (%s) is bound at app level", tcell.KeyNames[k], a.Description)
	}
}

func TestIamPolicyRegistered(t *testing.T) {
	aliases := config.NewAliases()
	require.Nil(t, aliases.Load(internal.AWS))
	for _, a := range []string{"iam:p", "IAM:P"} {
		res, ok := aliases.Get(a)
		assert.True(t, ok, a)
		assert.Equal(t, internal.LowercaseIamPolicy, res)
	}

	v, ok := loadCustomViewers()[internal.LowercaseIamPolicy]
	require.True(t, ok)
	assert.IsType(t, &IamPolicy{}, v.viewerFn("iam:p"))

	meta := model.Registry[internal.LowercaseIamPolicy]
	assert.NotNil(t, meta.DAO)
	assert.IsType(t, &render.IamPolicy{}, meta.Renderer)
}

// A denied list is flashed instead of leaving a silent empty view.
func TestIamPolicyListFailureFlashed(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	v := NewIamPolicy(internal.LowercaseIamPolicy)
	require.Nil(t, v.Init(ctx))
	v.Start()
	require.Len(t, app.Flash().Channel(), 1)
	m := <-app.Flash().Channel()
	assert.Equal(t, model.FlashErr, m.Level)
	assert.Contains(t, m.Text, "Listing iam:p failed")
}
