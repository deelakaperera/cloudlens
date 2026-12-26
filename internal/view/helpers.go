package view

import (
	"context"
	"errors"

	"github.com/gdamore/tcell/v2"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/model"
	"github.com/one2nc/cloudlens/internal/ui"
)

func extractApp(ctx context.Context) (*App, error) {
	app, ok := ctx.Value(internal.KeyApp).(*App)
	if !ok {
		return nil, errors.New("No application found in context")
	}

	return app, nil
}

func describeResource(app *App, m ui.Tabular, resource, path string) {
	injectLiveView(app, newDescribeView(app, resource, path))
}

// describeWithDetails opens the describe view of resource, in which d opens
// the one of detailsResource for the same path. It is for a resource with two
// describe targets: what it holds (Enter) and its metadata (d).
func describeWithDetails(app *App, resource, detailsResource, path string) {
	v := newDescribeView(app, resource, path)
	v.actions[ui.KeyD] = ui.NewKeyAction("Details", func(evt *tcell.EventKey) *tcell.EventKey {
		if app.InCmdMode() {
			return evt
		}
		injectLiveView(app, newDescribeView(app, detailsResource, path))
		return nil
	}, true)
	injectLiveView(app, v)
}

func newDescribeView(app *App, resource, path string) *LiveView {
	v := NewLiveView(app, "Describe", model.NewDescribe(resource, path))
	v.resource = resource
	return v
}

func injectLiveView(app *App, v *LiveView) {
	if err := app.inject(v); err != nil {
		app.Flash().Err(err)
	}
}
