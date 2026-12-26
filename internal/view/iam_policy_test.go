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
		if k == tcell.KeyEscape || k == tcell.KeyEnter || a.Shared {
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

// In every list of policies, Enter shows the document of the selected policy
// and d its metadata, also from the Enter page. Esc goes back one level each
// time.
func TestPolicyEnterAndDetails(t *testing.T) {
	const arn = "arn:aws:iam::000000000000:policy/eng/read"
	uu := map[string]struct {
		view     func(string) ResourceViewer
		resource string
		row      any
		id       string
	}{
		"managed": {NewIamPolicy, internal.LowercaseIamPolicy, aws.IAMPolicyResp{Key: aws.IAMPolicyKey{ARN: arn}, PolicyName: "read"}, arn},
		"inline": {NewIamPolicy, internal.LowercaseIamPolicy,
			aws.IAMPolicyResp{Key: aws.IAMPolicyKey{OwnerType: "role", Owner: "app", Name: "logs"}, PolicyName: "logs"}, "role/app/logs"},
		"of_user":  {NewIamUserPloicy, internal.UserPolicy, aws.IAMUSerPolicyResponse{PolicyArn: arn, PolicyName: "read"}, arn},
		"of_group": {NewIamUserGroupPloicy, internal.UserGroupPolicy, aws.IAMUSerGroupPolicyResponse{PolicyArn: arn, PolicyName: "read"}, arn},
		"of_role":  {NewIamRolePloicy, internal.RolePolicy, aws.IamRolePolicyResponse{PolicyArn: arn, PolicyName: "read"}, arn},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			app := NewApp()
			ctx := context.WithValue(context.Background(), internal.KeyApp, app)
			app.SetContext(ctx)
			require.Nil(t, app.Content.Init(ctx))
			app.App.Init()
			// Nothing shows the flash messages here, and its channel blocks when full.
			go func() {
				for range app.Flash().Channel() {
				}
			}()

			v := u.view(u.resource)
			require.Nil(t, app.inject(v))
			enter, d := v.Actions()[tcell.KeyEnter], v.Actions()[ui.KeyD]
			assert.Equal(t, "Details", d.Description)
			assert.True(t, d.Visible)

			// Nothing is selected in an empty list.
			assert.Nil(t, enter.Action(nil))
			assert.Nil(t, d.Action(nil))
			assert.Equal(t, model.Component(v), app.Content.Top())

			data := render.NewTableData()
			data.Header = model.Registry[u.resource].Renderer.Header()
			rows := make(render.Rows, 1)
			require.Nil(t, model.Registry[u.resource].Renderer.Render(u.row, "", &rows[0]))
			data.Update(rows)
			v.GetTable().SetModel(&groupTable{Table: model.NewTable(u.resource)})
			v.GetTable().Update(data)
			v.GetTable().Select(1, 0)

			top := func(resource string) *LiveView {
				t.Helper()
				lv, ok := app.Content.Top().(*LiveView)
				require.True(t, ok, "top view = %T, want *LiveView", app.Content.Top())
				assert.Equal(t, resource, lv.resource)
				assert.Equal(t, u.id, lv.model.GetPath())
				return lv
			}
			assert.Nil(t, d.Action(nil))
			top(internal.LowercaseIamPolicy)
			app.PrevCmd(nil)
			assert.Equal(t, model.Component(v), app.Content.Top())

			assert.Nil(t, enter.Action(nil))
			doc := top(internal.PolicyDocument)
			assert.Nil(t, doc.keyboard(keyEvt('d')))
			top(internal.LowercaseIamPolicy)
			app.PrevCmd(nil)
			assert.Same(t, doc, top(internal.PolicyDocument))
			app.PrevCmd(nil)
			assert.Equal(t, model.Component(v), app.Content.Top())
		})
	}
}

// The Enter page is a describe target only: no command opens it.
func TestPolicyDocumentHasNoAlias(t *testing.T) {
	aliases := config.NewAliases()
	require.Nil(t, aliases.Load(internal.AWS))
	assert.NotContains(t, aliases.Keys(), internal.PolicyDocument)
	assert.Contains(t, model.Registry, internal.PolicyDocument)
}
