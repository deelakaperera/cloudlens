package view

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
	"github.com/stretchr/testify/assert"
)

const sgJSON = `{
  "GroupId": "sg-0abc",
  "GroupName": "web",
  "IpPermissions": [
    {
      "IpRanges": [
        {
          "CidrIp": "10.0.0.0/8",
          "Description": "[office] vpn"
        }
      ]
    }
  ],
  "Tags": [
    {
      "Key": "Name",
      "Value": "web-sg"
    }
  ]
}`

func TestLiveViewSearchBindings(t *testing.T) {
	v, _ := newTestLiveView(t)

	for k, desc := range map[tcell.Key]string{
		ui.KeySlash:  "Search",
		ui.KeyN:      "Next Match",
		ui.KeyShiftN: "Prev Match",
		ui.KeyC:      "Copy Json",
		ui.KeyJ:      "Toggle Json",
	} {
		a, ok := v.Actions()[k]
		if assert.True(t, ok, tcell.KeyNames[k]) {
			assert.Equal(t, desc, a.Description)
			assert.True(t, a.Visible)
		}
	}
	assert.Equal(t, 8, len(v.Hints()))
	_, ok := v.Actions()[ui.KeyV]
	assert.False(t, ok, "v is no longer bound")
}

// In tcell v2.13 a typed 'N' arrives as tcell.KeyCtrlN. App-level bindings
// run before the view's, so none may claim n or N.
func TestLiveViewSearchKeysFreeAtAppLevel(t *testing.T) {
	_, app := newTestLiveView(t)
	app.App.Init()
	app.bindKeys()

	assert.Equal(t, tcell.KeyCtrlN, ui.KeyShiftN)
	for _, k := range []tcell.Key{ui.KeyN, ui.KeyShiftN, ui.KeyJ} {
		_, ok := app.HasAction(k)
		assert.False(t, ok, tcell.KeyNames[k])
	}
}

func TestLiveViewSearch(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.raw = sgJSON
	v.setContent(sgJSON)
	assert.Equal(t, "sg-0abc", v.GetTitle())

	v.applySearch("WEB")
	assert.Equal(t, "sg-0abc [seagreen::b]</WEB> [1/2][aqua::b] ", v.GetTitle())
	assert.Equal(t, []string{ui.SearchRegion}, v.text.GetHighlights())
	assert.Equal(t, "web", currentMatch(v))

	assert.Nil(t, v.nextCmd(keyEvt('n')))
	assert.Contains(t, v.GetTitle(), "</WEB> [2/2]")
	assert.Equal(t, "web", currentMatch(v))
	assert.Nil(t, v.nextCmd(keyEvt('n')))
	assert.Contains(t, v.GetTitle(), "</WEB> [1/2]")
	assert.Nil(t, v.prevCmd(keyEvt('N')))
	assert.Contains(t, v.GetTitle(), "</WEB> [2/2]")

	// Regex alternation; N from the first match wraps to the last one.
	v.applySearch("web|vpn")
	assert.Contains(t, v.GetTitle(), "</web|vpn> [1/3]")
	assert.Nil(t, v.prevCmd(keyEvt('N')))
	assert.Contains(t, v.GetTitle(), "</web|vpn> [3/3]")
	assert.Nil(t, v.prevCmd(keyEvt('N')))
	assert.Contains(t, v.GetTitle(), "</web|vpn> [2/3]")
	assert.Equal(t, "vpn", currentMatch(v))

	// A query with '[' (invalid regex) is matched literally.
	v.applySearch("[office")
	assert.Contains(t, v.GetTitle(), "[1/1]")
	assert.Equal(t, "[office", currentMatch(v))

	// No match.
	v.applySearch("nope")
	assert.Contains(t, v.GetTitle(), "</nope> [0/0]")
	assert.Empty(t, v.text.GetHighlights())
}

func TestLiveViewNextPrevWithoutSearchPassThrough(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.setContent(sgJSON)

	assert.NotNil(t, v.nextCmd(keyEvt('n')))
	assert.NotNil(t, v.prevCmd(keyEvt('N')))
}

func TestLiveViewSearchSurvivesRefresh(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.setContent(sgJSON)
	v.applySearch("web")
	v.nextCmd(keyEvt('n'))
	assert.Contains(t, v.GetTitle(), "</web> [2/2]")

	// The refreshed resource has one more match; the current match stays.
	refreshed := strings.Replace(sgJSON, `[office] vpn`, `[office] vpn web`, 1)
	v.setContent(refreshed)
	assert.Contains(t, v.GetTitle(), "</web> [2/3]")
	assert.Equal(t, []string{ui.SearchRegion}, v.text.GetHighlights())
	assert.Equal(t, "web", currentMatch(v))
	assert.Contains(t, v.text.GetText(false), "[black:yellow:]web[-:-:-]-sg")
}

func TestLiveViewCopyJsonIsPlain(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.raw = sgJSON
	v.setContent(sgJSON)
	v.applySearch("office")

	// The view holds markup; Copy Json copies the JSON as described.
	assert.NotEqual(t, sgJSON, v.text.GetText(false))
	assert.Equal(t, sgJSON, v.raw)
}

func TestLiveViewEscClearsSearchThenGoesBack(t *testing.T) {
	v, app := newTestLiveView(t)
	base, _ := newTestLiveViewWithApp(t, app, "base")
	app.Content.Push(base)
	app.Content.Push(v)
	v.setContent(sgJSON)

	v.cmdBuff.SetText("web", "")
	v.applySearch("web")

	esc := tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone)
	assert.Nil(t, v.keyboard(esc))
	assert.Equal(t, "", v.cmdBuff.GetText())
	assert.Equal(t, "", v.search.Query())
	assert.Equal(t, "sg-0abc", v.GetTitle())
	assert.Empty(t, v.text.GetHighlights())
	assert.Equal(t, v, app.Content.Top())

	v.keyboard(esc)
	assert.Equal(t, base, app.Content.Top())
}

// sgOutput is the describe output of a security group: the whole
// DescribeSecurityGroupsOutput.
const sgOutput = `{
 "SecurityGroups": [
  {
   "GroupId": "sg-0abc",
   "GroupName": "web",
   "IpPermissions": [
    {"FromPort": 22, "IpProtocol": "tcp", "IpRanges": [{"CidrIp": "10.0.0.0/8", "Description": "ssh from vpn"}], "ToPort": 22}
   ],
   "IpPermissionsEgress": [{"IpProtocol": "-1", "IpRanges": [{"CidrIp": "0.0.0.0/0"}]}],
   "Tags": [{"Key": "Name", "Value": "web-sg"}]
  }
 ]
}`

// The describe view opens on the rendered details; j toggles the raw JSON.
func TestLiveViewDetailsByDefaultJToggleJson(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = internal.LowercaseSg
	v.update(sgOutput)
	text := v.text.GetText(true)
	assert.Contains(t, text, "INBOUND RULES (1)")
	assert.Contains(t, text, "│ TCP      │ 22         │ 10.0.0.0/8 │ ssh from vpn │")
	assert.Contains(t, text, "OUTBOUND RULES (1)")
	assert.NotContains(t, text, `"IpPermissions"`)
	assert.Equal(t, "sg-0abc", v.GetTitle())

	assert.Nil(t, v.keyboard(keyEvt('j')))
	assert.Equal(t, sgOutput, v.text.GetText(true))
	assert.Equal(t, "sg-0abc <json>", v.GetTitle())
	// Copy Json copies the JSON in either mode.
	assert.Equal(t, sgOutput, v.raw)

	assert.Nil(t, v.keyboard(keyEvt('j')))
	assert.Contains(t, v.text.GetText(true), "INBOUND RULES (1)")
	assert.Equal(t, "sg-0abc", v.GetTitle())
}

// v no longer toggles anything; it passes through to the text view.
func TestLiveViewVIsUnbound(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = internal.LowercaseSg
	v.update(sgOutput)

	evt := keyEvt('v')
	assert.Equal(t, evt, v.keyboard(evt))
	assert.True(t, v.details)
	assert.Contains(t, v.text.GetText(true), "INBOUND RULES (1)")
}

// A resource with no dedicated renderer gets the generic details by default.
func TestLiveViewGenericDetailsByDefault(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = "ebs"
	raw := `{"VolumeId": "vol-1", "Size": 8, "Tags": [{"Key": "Name", "Value": "data"}]}`
	v.update(raw)
	text := v.text.GetText(true)
	assert.NotContains(t, text, `"VolumeId"`)
	assert.Contains(t, text, "vol-1")
	assert.Contains(t, text, "Tags (1)")
}

// A details page with nothing on it points at the JSON instead.
func TestLiveViewNoDetailsHintsAtJson(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = "s3"
	raw := `{"Policy": null, "Encryption": null}`
	v.update(raw)
	assert.Equal(t, "(no details: press j for the JSON)", strings.TrimSpace(v.text.GetText(true)))

	v.toggleJsonCmd(keyEvt('j'))
	assert.Equal(t, raw, v.text.GetText(true))
}

// Text that is not JSON (e.g. the SQS describe dump) is shown as is.
func TestLiveViewNonJSONShownAsIs(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = "sqs"
	v.update("<nil>")
	assert.Equal(t, "<nil>", v.text.GetText(true))
}

// Auto-refresh delivers JSON; the view keeps showing it in the mode chosen.
func TestLiveViewModeSurvivesRefresh(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = internal.LowercaseSg
	v.update(sgOutput)

	refreshed := strings.Replace(sgOutput, `"ssh from vpn"`, `"ssh from office"`, 1)
	v.update(refreshed)
	assert.Contains(t, v.text.GetText(true), "│ ssh from office │")
	assert.Equal(t, refreshed, v.raw)
	assert.Equal(t, "sg-0abc", v.GetTitle())

	v.toggleJsonCmd(keyEvt('j'))
	v.update(sgOutput)
	assert.Equal(t, sgOutput, v.text.GetText(true))
	assert.Equal(t, "sg-0abc <json>", v.GetTitle())
}

// The '/' search runs over the text on screen, in either mode, and the
// toggle keeps the query.
func TestLiveViewSearchInDetailsAndJson(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = internal.LowercaseSg
	v.update(sgOutput)
	v.applySearch("rules")
	assert.Equal(t, "sg-0abc [seagreen::b]</rules> [1/2][aqua::b] ", v.GetTitle())
	assert.Equal(t, "RULES", currentMatch(v))
	assert.Nil(t, v.nextCmd(keyEvt('n')))
	assert.Contains(t, v.GetTitle(), "[2/2]")
	assert.Equal(t, []string{ui.SearchRegion}, v.text.GetHighlights())

	v.toggleJsonCmd(keyEvt('j'))
	assert.Contains(t, v.GetTitle(), "sg-0abc <json> ")
	assert.Contains(t, v.GetTitle(), "</rules> [0/0]")

	v.applySearch("CidrIp")
	assert.Contains(t, v.GetTitle(), "</CidrIp> [1/2]")
	assert.Equal(t, "CidrIp", currentMatch(v))

	v.toggleJsonCmd(keyEvt('j'))
	assert.Contains(t, v.GetTitle(), "</CidrIp> [0/0]")
}

// Details are not wrapped, so tables stay aligned; JSON wraps as before.
func TestLiveViewDetailsNoWrapJsonWraps(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.update(sgOutput)
	v.text.SetRect(0, 0, 10, 10)
	assert.Equal(t, "SecurityGroups[0]", strings.SplitN(v.text.GetText(true), "\n", 2)[0])
	// Without wrapping, the second line is the heading underline, not the
	// rest of the first line.
	assert.Equal(t, "─────", drawnRow(t, v, 1, 5))

	// JSON wraps: the long second line continues on the third row.
	v.toggleJsonCmd(keyEvt('j'))
	assert.Equal(t, ` "Security`, drawnRow(t, v, 1, 10))
	assert.Equal(t, `Groups": [`, drawnRow(t, v, 2, 10))
}

// After a describe error, the toggle switches the mode but keeps the error
// on screen; the next successful load is shown in the new mode.
func TestLiveViewToggleJsonKeepsError(t *testing.T) {
	v, _ := newTestLiveView(t)
	v.resource = internal.LowercaseSg
	v.ResourceFailed(errors.New("AccessDenied: no describe for you"))
	assert.Contains(t, v.text.GetText(true), "AccessDenied")

	assert.Nil(t, v.toggleJsonCmd(keyEvt('j')))
	assert.Contains(t, v.text.GetText(true), "AccessDenied")
	assert.Equal(t, "sg-0abc <json>", v.GetTitle())

	v.update(sgOutput)
	assert.Equal(t, sgOutput, v.text.GetText(true))
}

func TestLiveViewToggleJsonIgnoredInPrompt(t *testing.T) {
	v, app := newTestLiveView(t)
	app.App.Init()
	v.update(sgOutput)
	// An open prompt: typed letters are text, not view keys.
	b := model.NewFishBuff('/', model.FilterBuffer)
	b.SetActive(true)
	app.Prompt().SetModel(b)
	assert.True(t, app.InCmdMode())

	evt := keyEvt('j')
	assert.Equal(t, evt, app.keyboard(evt))
	assert.NotNil(t, v.toggleJsonCmd(evt))
	assert.True(t, v.details)
}

// Helpers...

// currentMatch returns the text of the current match from the view markup.
// (tview's GetRegionText panics on lines that end with a color tag.)
func currentMatch(v *LiveView) string {
	m := v.text.GetText(false)
	start := strings.Index(m, `["`+ui.SearchRegion+`"]`)
	if start < 0 {
		return ""
	}
	m = m[start+len(`["`+ui.SearchRegion+`"]`):]
	m = strings.TrimPrefix(m, "[orange:black:b]")
	return m[:strings.Index(m, `[-:-:-][""]`)]
}

// drawnRow draws the text view and returns the first n cells of row y.
func drawnRow(t *testing.T, v *LiveView, y, n int) string {
	_, _, w, h := v.text.GetInnerRect()
	screen := tcell.NewSimulationScreen("")
	assert.Nil(t, screen.Init())
	screen.SetSize(w, h)
	v.text.Draw(screen)
	var line []rune
	for x := 0; x < n; x++ {
		r, _, _, _ := screen.GetContent(x, y)
		line = append(line, r)
	}
	return string(line)
}

func keyEvt(r rune) *tcell.EventKey {
	return tcell.NewEventKey(tcell.KeyRune, r, tcell.ModNone)
}

func newTestLiveView(t *testing.T) (*LiveView, *App) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	assert.Nil(t, app.Content.Init(ctx))

	return newTestLiveViewWithApp(t, app, "sg-0abc")
}

func newTestLiveViewWithApp(t *testing.T, app *App, path string) (*LiveView, *App) {
	v := NewLiveView(app, "Describe", &fakeDescribe{path: path})
	assert.Nil(t, v.Init(app.GetContext()))

	return v, app
}

type fakeDescribe struct {
	path string
}

func (f *fakeDescribe) GetPath() string                                  { return f.path }
func (*fakeDescribe) Filter(string)                                      {}
func (*fakeDescribe) ClearFilter()                                       {}
func (*fakeDescribe) Peek() []string                                     { return nil }
func (*fakeDescribe) SetOptions(context.Context, model.ViewerToggleOpts) {}
func (*fakeDescribe) Watch(context.Context) error                        { return nil }
func (*fakeDescribe) Refresh(context.Context) error                      { return nil }
func (*fakeDescribe) AddListener(model.ResourceViewerListener)           {}
func (*fakeDescribe) RemoveListener(model.ResourceViewerListener)        {}
