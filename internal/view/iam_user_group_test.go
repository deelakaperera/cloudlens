package view

import (
	"context"
	"testing"

	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/render"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewIamUserGroup(t *testing.T) {
	iamug := NewIAMUG("iam:g")
	assert.Nil(t, iamug.Init(makeCtx()))
	assert.Equal(t, "iam:g", iamug.Name())
	assert.Equal(t, 11, len(iamug.Hints()))
	assert.Equal(t, "Managed Policies", iamug.Actions()[ui.KeyShiftP].Description)
}

// d describes the selected group by name, although the first column is its
// ID, and leaves the group's users alone.
func TestIamUserGroupDetails(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	require.Nil(t, app.Content.Init(ctx))
	app.App.Init()
	app.bindKeys()
	_, taken := app.HasAction(ui.KeyD)
	assert.False(t, taken, "d is bound at app level")

	v := NewIAMUG(internal.LowercaseIamGroup)
	require.Nil(t, v.Init(ctx))
	a, ok := v.Actions()[ui.KeyD]
	require.True(t, ok)
	assert.Equal(t, "Details", a.Description)
	assert.True(t, a.Visible)

	data := render.NewTableData()
	data.Header = render.IAMUG{}.Header()
	rows := make(render.Rows, 2)
	for i, g := range []aws.IAMUSerGroupResp{{GroupId: "AGPA1", GroupName: "devs"}, {GroupId: "AGPA2", GroupName: "ops"}} {
		require.Nil(t, render.IAMUG{}.Render(g, "", &rows[i]))
	}
	data.Update(rows)
	v.GetTable().SetModel(&groupTable{Table: model.NewTable(internal.LowercaseIamGroup)})
	v.GetTable().Update(data)
	v.GetTable().Select(2, 0)

	assert.Nil(t, a.Action(nil))
	top, ok := app.Content.Top().(*LiveView)
	require.True(t, ok, "top view = %T, want *LiveView", app.Content.Top())
	assert.Equal(t, "ops", top.model.GetPath())
	assert.Equal(t, internal.LowercaseIamGroup, top.resource)
	assert.Nil(t, app.GetContext().Value(internal.GroupName))
}

// groupTable is a table model that is never empty.
type groupTable struct{ *model.Table }

func (*groupTable) Empty() bool { return false }
