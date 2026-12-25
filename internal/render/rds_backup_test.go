package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestRDSBackupRender(t *testing.T) {
	var rb RDSBackup
	r := NewRow(9)
	err := rb.Render(aws.RDSBackupResp{
		Kind: "instance", SnapshotId: "orders-before-upgrade", SourceId: "orders-db", Type: "manual",
		Engine: "postgres", EngineVersion: "16.3", Status: "available", Progress: 100,
		AllocatedStorage: 100, Encrypted: true, Created: "2024-05-01 03:10:00",
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "snapshot/orders-before-upgrade", r.ID)
	assert.Equal(t, Fields{"orders-before-upgrade", "orders-db", "instance", "manual", "postgres 16.3", "available",
		"100", "yes", "2024-05-01 03:10:00"}, r.Fields)

	h := rb.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"Snapshot-ID", "Source", "Kind", "Type", "Engine", "Status", "Size-GB", "Encrypted", "Created"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	// The highlighted letter of each sortable column is its sort key.
	for name, key := range map[string]byte{"Snapshot-ID": 'I', "Source": 'o', "Kind": 'K', "Type": 'y', "Engine": 'g', "Status": 'S', "Created": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

func TestRDSBackupRenderClusterAndSparse(t *testing.T) {
	var rb RDSBackup
	r := NewRow(9)
	assert.Nil(t, rb.Render(aws.RDSBackupResp{
		Kind: "cluster", SnapshotId: "rds:shop-2024-05-02-04-00", SourceId: "shop", Type: "automated",
		Engine: "aurora-mysql", Status: "creating", Progress: 45, AllocatedStorage: 1,
	}, "", &r))
	assert.Equal(t, "cluster-snapshot/rds:shop-2024-05-02-04-00", r.ID)
	assert.Equal(t, "aurora-mysql", r.Fields[4])
	assert.Equal(t, "creating (45%)", r.Fields[5])
	assert.Equal(t, "-", r.Fields[6], "Aurora snapshot size is a placeholder")
	assert.Equal(t, "no", r.Fields[7])

	r = NewRow(9)
	assert.Nil(t, rb.Render(aws.RDSBackupResp{Kind: "instance", SnapshotId: "bare"}, "", &r))
	assert.Equal(t, Fields{"bare", "", "instance", "", "", "", "", "no", ""}, r.Fields)
}

func TestRDSBackupStatus(t *testing.T) {
	for _, u := range []struct {
		status   string
		progress int32
		want     string
	}{
		{"creating", 0, "creating"},
		{"creating", 45, "creating (45%)"},
		{"available", 100, "available"},
		{"", 45, ""},
	} {
		assert.Equal(t, u.want, rdsBackupStatus(u.status, u.progress), u)
	}
}

func TestRDSBackupRenderWrongType(t *testing.T) {
	var rb RDSBackup
	r := NewRow(9)
	assert.EqualError(t, rb.Render("x", "", &r), "expected aws.RDSBackupResp, but got string")
}
