package dao

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rdsBackupCtx returns a context whose AWS session points at an RDS stub: DB
// snapshots of db-1 and the cluster snapshots of cl-1. It records every
// request.
func rdsBackupCtx(t *testing.T, reqs *[]url.Values) context.Context {
	t.Helper()
	var mx sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		mx.Lock()
		*reqs = append(*reqs, r.PostForm)
		mx.Unlock()
		w.Header().Set("Content-Type", "text/xml")
		f := r.PostForm
		switch {
		case f.Get("Action") == "DescribeDBSnapshots" && f.Get("SnapshotType") == "":
			_, _ = w.Write([]byte(`<DescribeDBSnapshotsResponse><DescribeDBSnapshotsResult><DBSnapshots><DBSnapshot>
<DBSnapshotIdentifier>snap-1</DBSnapshotIdentifier><DBInstanceIdentifier>db-1</DBInstanceIdentifier><SnapshotType>manual</SnapshotType>
</DBSnapshot></DBSnapshots></DescribeDBSnapshotsResult></DescribeDBSnapshotsResponse>`))
		case f.Get("Action") == "DescribeDBSnapshots":
			_, _ = w.Write([]byte(`<DescribeDBSnapshotsResponse><DescribeDBSnapshotsResult><DBSnapshots/></DescribeDBSnapshotsResult></DescribeDBSnapshotsResponse>`))
		case f.Get("Action") == "DescribeDBClusterSnapshots":
			_, _ = w.Write([]byte(`<DescribeDBClusterSnapshotsResponse><DescribeDBClusterSnapshotsResult><DBClusterSnapshots><DBClusterSnapshot>
<DBClusterSnapshotIdentifier>csnap-1</DBClusterSnapshotIdentifier><DBClusterIdentifier>cl-1</DBClusterIdentifier>
</DBClusterSnapshot></DBClusterSnapshots></DescribeDBClusterSnapshotsResult></DescribeDBClusterSnapshotsResponse>`))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	cfg := awsV2.Config{
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     awsV2.String(srv.URL),
		RetryMaxAttempts: 1,
	}
	return context.WithValue(context.Background(), internal.KeySession, cfg)
}

func TestRDSBackupList(t *testing.T) {
	uu := map[string]struct {
		src     any
		wantIDs []string
		// wantFilter is the DBInstanceIdentifier / DBClusterIdentifier of
		// every request.
		wantFilter string
	}{
		"no_source_lists_the_region": {
			wantIDs: []string{"snap-1", "csnap-1"},
		},
		"instance_drill_down": {
			src:        aws.RDSBackupSource{InstanceId: "db-1", Engine: "mysql"},
			wantIDs:    []string{"snap-1"},
			wantFilter: "db-1",
		},
		"aurora_member_drill_down": {
			src:        aws.RDSBackupSource{InstanceId: "cl-1-a", ClusterId: "cl-1", Engine: "aurora-postgresql"},
			wantIDs:    []string{"csnap-1"},
			wantFilter: "cl-1",
		},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			var reqs []url.Values
			ctx := rdsBackupCtx(t, &reqs)
			if u.src != nil {
				ctx = context.WithValue(ctx, internal.RDSBackupSource, u.src)
			}
			var r RDSBackup
			objs, err := r.List(ctx)
			require.NoError(t, err)
			var ids []string
			for _, o := range objs {
				ids = append(ids, o.(aws.RDSBackupResp).SnapshotId)
			}
			assert.Equal(t, u.wantIDs, ids)
			for _, q := range reqs {
				assert.Equal(t, u.wantFilter, q.Get("DBInstanceIdentifier")+q.Get("DBClusterIdentifier"), q.Get("Action"))
			}
		})
	}
}

func TestRDSBackupListFails(t *testing.T) {
	var r RDSBackup
	objs, err := r.List(rdsCtx(t, true))
	assert.ErrorContains(t, err, "not yet implemented or pro feature")
	assert.Empty(t, objs)
}

func TestRDSBackupNoSession(t *testing.T) {
	var r RDSBackup
	_, err := r.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)

	_, err = r.Describe("snapshot/snap-1")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")

	r.Init(context.Background())
	_, err = r.Describe("snapshot/snap-1")
	assert.ErrorIs(t, err, errNoAWSSession)
}

func TestRDSBackupDescribe(t *testing.T) {
	var reqs []url.Values
	var r RDSBackup
	r.Init(rdsBackupCtx(t, &reqs))

	raw, err := r.Describe("snapshot/snap-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"DBSnapshotIdentifier": "snap-1"`)
	assert.Equal(t, "snap-1", reqs[0].Get("DBSnapshotIdentifier"))

	raw, err = r.Describe("cluster-snapshot/csnap-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"DBClusterSnapshotIdentifier": "csnap-1"`)
	assert.Equal(t, "csnap-1", reqs[1].Get("DBClusterSnapshotIdentifier"))
}
