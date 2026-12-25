package view

import (
	"context"
	"testing"

	"github.com/one2nc/cloudlens/internal"
	"github.com/stretchr/testify/assert"
)

func TestNewVpc(t *testing.T) {
	vpc := NewVPC("vpc")
	assert.Nil(t, vpc.Init(makeCtx()))
	assert.Equal(t, "vpc", vpc.Name())
	assert.Equal(t, 10, len(vpc.Hints()))
}

// Drilling down from a VPC filters only the subnet view it opens. The VPC id
// must not stay in the app context, or a later :subnet would stay filtered.
func TestVpcShowSubnetsScopesVpcId(t *testing.T) {
	app := NewApp()
	ctx := context.WithValue(context.Background(), internal.KeyApp, app)
	app.SetContext(ctx)
	vpc := NewVPC("vpc")
	assert.Nil(t, vpc.Init(ctx))

	vpc.(*VPC).showSubnets("vpc-a")

	assert.Nil(t, app.GetContext().Value(internal.VpcId))
	sn, ok := app.Content.Top().(*Subnet)
	if !ok {
		t.Fatalf("top view = %T, want *Subnet", app.Content.Top())
	}
	b := sn.ResourceViewer.(*Browser)
	assert.Equal(t, "vpc-a", b.prepareContext().Value(internal.VpcId))
}
