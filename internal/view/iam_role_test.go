package view

import (
	"context"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/one2nc/cloudlens/internal/config"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIamRole(t *testing.T) {
	iamr := NewIamRole("iam:r")
	assert.Nil(t, iamr.Init(makeCtx()))
	assert.Equal(t, "iam:r", iamr.Name())
	assert.Equal(t, 11, len(iamr.Hints()))
	assert.Equal(t, "Managed Policies", iamr.Actions()[ui.KeyShiftP].Description)
}

// Enter shows what the selected role allows and d its metadata, from the list
// and from the Enter page. Esc goes back one level each time.
func TestIamRoleEnterAndDetails(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	// Nothing shows the flash messages here, and its channel blocks when full.
	go func() {
		for range app.Flash().Channel() {
		}
	}()
	_, taken := app.HasAction(ui.KeyD)
	assert.False(t, taken, "d is bound at app level")

	v := NewIamRole(internal.LowercaseIamRole)
	require.Nil(t, app.inject(v))
	data := render.NewTableData()
	data.Header = render.IamRole{}.Header()
	rows := make(render.Rows, 2)
	for i, r := range []aws.IamRoleResp{{RoleId: "AROA1", RoleName: "app"}, {RoleId: "AROA2", RoleName: "ops"}} {
		require.Nil(t, render.IamRole{}.Render(r, "", &rows[i]))
	}
	data.Update(rows)
	v.GetTable().SetModel(&groupTable{Table: model.NewTable(internal.LowercaseIamRole)})
	v.GetTable().Update(data)
	v.GetTable().Select(2, 0)

	top := func(resource string) *LiveView {
		t.Helper()
		lv, ok := app.Content.Top().(*LiveView)
		require.True(t, ok, "top view = %T, want *LiveView", app.Content.Top())
		assert.Equal(t, resource, lv.resource)
		assert.Equal(t, "ops", lv.model.GetPath())
		return lv
	}

	// d from the list.
	d := v.Actions()[ui.KeyD]
	assert.Equal(t, "Details", d.Description)
	assert.True(t, d.Visible)
	assert.Nil(t, d.Action(nil))
	lv := top(internal.LowercaseIamRole)
	assert.NotContains(t, lv.Actions(), ui.KeyD, "the details page has no d")
	app.PrevCmd(nil)
	assert.Equal(t, model.Component(v), app.Content.Top())

	// Enter, then d.
	assert.Nil(t, v.Actions()[tcell.KeyEnter].Action(nil))
	allows := top(internal.RolePermissions)
	d = allows.Actions()[ui.KeyD]
	assert.Equal(t, "Details", d.Description)
	assert.True(t, d.Visible)
	assert.Contains(t, allows.Actions(), ui.KeyJ, "the usual keys are kept")
	assert.Nil(t, allows.keyboard(keyEvt('d')))
	top(internal.LowercaseIamRole)
	app.PrevCmd(nil)
	assert.Same(t, allows, top(internal.RolePermissions))
	app.PrevCmd(nil)
	assert.Equal(t, model.Component(v), app.Content.Top())

	assert.Nil(t, app.GetContext().Value(internal.RoleName))
}

// The Enter page is a describe target only: no command opens it.
func TestRolePermissionsHasNoAlias(t *testing.T) {
	aliases := config.NewAliases()
	require.Nil(t, aliases.Load(internal.AWS))
	assert.NotContains(t, aliases.Keys(), internal.RolePermissions)
	assert.Contains(t, model.Registry, internal.RolePermissions)
}
