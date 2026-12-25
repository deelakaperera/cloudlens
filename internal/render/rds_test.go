package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestRDSRender(t *testing.T) {
	var rds RDS
	r := NewRow(10)
	err := rds.Render(aws.RDSInstanceResp{
		InstanceId: "orders-db", Engine: "postgres", EngineVersion: "16.3", InstanceClass: "db.m6g.large",
		Status: "available", MultiAZ: true, Endpoint: "orders-db.abc.rds.amazonaws.com:5432",
		AllocatedStorage: 100, VpcId: "vpc-1", Created: "2024-03-01 10:20:30",
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "orders-db", r.ID, "row ID is the DB instance identifier")
	assert.Equal(t, Fields{"orders-db", "", "postgres 16.3", "db.m6g.large", "available", "yes",
		"orders-db.abc.rds.amazonaws.com:5432", "100", "vpc-1", "2024-03-01 10:20:30"}, r.Fields)

	h := rds.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"DB-Identifier", "Cluster", "Engine", "Class", "Status", "Multi-AZ", "Endpoint", "Storage-GB", "VPC", "Created"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	// The highlighted letter of each sortable column is its sort key.
	for name, key := range map[string]byte{"DB-Identifier": 'I', "Cluster": 'l', "Engine": 'g', "Class": 'a', "Status": 'S', "Created": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

func TestRDSRenderAuroraAndSparse(t *testing.T) {
	var rds RDS
	r := NewRow(10)
	assert.Nil(t, rds.Render(aws.RDSInstanceResp{
		InstanceId: "shop-1", ClusterId: "shop", Engine: "aurora-postgresql", EngineVersion: "15.4", AllocatedStorage: 1,
	}, "", &r))
	assert.Equal(t, "shop", r.Fields[1])
	assert.Equal(t, "aurora-postgresql 15.4", r.Fields[2])
	assert.Equal(t, "no", r.Fields[5])
	assert.Equal(t, "-", r.Fields[7], "Aurora storage belongs to the cluster")

	r = NewRow(10)
	assert.Nil(t, rds.Render(aws.RDSInstanceResp{InstanceId: "docs-1", ClusterId: "docs", Engine: "docdb", AllocatedStorage: 1}, "", &r))
	assert.Equal(t, "-", r.Fields[7], "DocumentDB storage belongs to the cluster")

	r = NewRow(10)
	assert.Nil(t, rds.Render(aws.RDSInstanceResp{InstanceId: "new-db", Status: "creating"}, "", &r))
	assert.Equal(t, Fields{"new-db", "", "", "", "creating", "no", "", "", "", ""}, r.Fields)
}

func TestRDSRenderWrongType(t *testing.T) {
	var rds RDS
	r := NewRow(10)
	assert.EqualError(t, rds.Render("x", "", &r), "expected aws.RDSInstanceResp, but got string")
}
