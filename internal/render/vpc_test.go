package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestVpcRender(t *testing.T) {
	resp := aws.VpcResp{VpcId: "vpc-1", Name: "main-vpc", OwnerId: "000000000000", CidrBlock: "172.31.0.0/16", InstanceTenancy: "default", State: "available", Subnets: "3"}
	var vpc VPC

	r := NewRow(7)
	err := vpc.Render(resp, "vpc", &r)

	assert.Nil(t, err)
	assert.Equal(t, "vpc", r.ID)

	e := Fields{"vpc-1", "main-vpc", "000000000000", "172.31.0.0/16", "3", "default", "available"}
	assert.Equal(t, e, r.Fields[0:])

	headers := vpc.Header()
	assert.Equal(t, 0, headers.IndexOf("VPC-Id", false))
	assert.Equal(t, 1, headers.IndexOf("Name", false))
	assert.Equal(t, 2, headers.IndexOf("Owner-Id", false))
	assert.Equal(t, 3, headers.IndexOf("Cidr Block", false))
	assert.Equal(t, 4, headers.IndexOf("Subnets", false))
	assert.Equal(t, 5, headers.IndexOf("Instance Tenancy", false))
	assert.Equal(t, 6, headers.IndexOf("VPC-State", false))
	assert.Equal(t, len(headers), len(r.Fields))
}

// A VPC without a Name tag renders an empty Name cell; an unknown subnet
// count renders an empty Subnets cell.
func TestVpcRenderNoName(t *testing.T) {
	var vpc VPC
	r := NewRow(7)
	assert.Nil(t, vpc.Render(aws.VpcResp{VpcId: "vpc-2", State: "available"}, "vpc", &r))
	assert.Equal(t, Fields{"vpc-2", "", "", "", "", "", "available"}, r.Fields[0:])
}
