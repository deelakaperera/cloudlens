package aws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rdsSnapStub answers DescribeDBSnapshots and DescribeDBClusterSnapshots with
// canned XML. Responses are keyed by "<Action>|<filter>|<Marker>", where
// filter is the request's DBInstanceIdentifier, DBClusterIdentifier,
// DBSnapshotIdentifier or DBClusterSnapshotIdentifier plus "/"+SnapshotType
// when set. A body starting with "!" answers with that error code. A request
// without a canned response gets an empty page. It records each request.
type rdsSnapStub struct {
	pages map[string]rdsPage

	mx       sync.Mutex
	requests []url.Values
}

func (s *rdsSnapStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		f := r.PostForm
		s.mx.Lock()
		s.requests = append(s.requests, f)
		s.mx.Unlock()
		w.Header().Set("Content-Type", "text/xml")

		action := f.Get("Action")
		var list, item string
		switch action {
		case "DescribeDBSnapshots":
			list, item = "DBSnapshots", "DBSnapshot"
		case "DescribeDBClusterSnapshots":
			list, item = "DBClusterSnapshots", "DBClusterSnapshot"
		default:
			rdsError(w, http.StatusBadRequest, "InvalidAction")
			return
		}
		filter := f.Get("DBInstanceIdentifier") + f.Get("DBClusterIdentifier") + f.Get("DBSnapshotIdentifier") + f.Get("DBClusterSnapshotIdentifier")
		if typ := f.Get("SnapshotType"); typ != "" {
			filter += "/" + typ
		}
		pg := s.pages[action+"|"+filter+"|"+f.Get("Marker")]
		if strings.HasPrefix(pg.body, "!") {
			rdsError(w, http.StatusInternalServerError, pg.body[1:])
			return
		}
		marker := ""
		if pg.next != "" {
			marker = "<Marker>" + pg.next + "</Marker>"
		}
		body := strings.ReplaceAll(pg.body, "<SNAP>", "<"+item+">")
		body = strings.ReplaceAll(body, "</SNAP>", "</"+item+">")
		fmt.Fprintf(w, `<%[1]sResponse xmlns="http://rds.amazonaws.com/doc/2014-10-31/">
<%[1]sResult>%[2]s<%[3]s>%[4]s</%[3]s></%[1]sResult>
<ResponseMetadata><RequestId>req-1</RequestId></ResponseMetadata></%[1]sResponse>`, action, marker, list, body)
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     aws.String(srv.URL),
		RetryMaxAttempts: 1,
	}
}

// calls lists the requests as "<Action> <filter fields>".
func (s *rdsSnapStub) calls() []string {
	var out []string
	for _, r := range s.requests {
		c := r.Get("Action")
		for _, k := range []string{"DBInstanceIdentifier", "DBClusterIdentifier", "DBSnapshotIdentifier", "DBClusterSnapshotIdentifier", "SnapshotType", "Marker"} {
			if v := r.Get(k); v != "" {
				c += " " + k + "=" + v
			}
		}
		out = append(out, c)
	}
	return out
}

const (
	snapManual = `<SNAP><DBSnapshotIdentifier>orders-before-upgrade</DBSnapshotIdentifier>
<DBInstanceIdentifier>orders-db</DBInstanceIdentifier><SnapshotType>manual</SnapshotType>
<Engine>postgres</Engine><EngineVersion>16.3</EngineVersion><Status>available</Status><PercentProgress>100</PercentProgress>
<AllocatedStorage>100</AllocatedStorage><Encrypted>true</Encrypted>
<SnapshotCreateTime>2024-05-01T03:10:00Z</SnapshotCreateTime>
<DBSnapshotArn>arn:aws:rds:us-east-1:000000000000:snapshot:orders-before-upgrade</DBSnapshotArn></SNAP>`
	snapAutomated = `<SNAP><DBSnapshotIdentifier>rds:orders-db-2024-05-02-03-10</DBSnapshotIdentifier>
<DBInstanceIdentifier>orders-db</DBInstanceIdentifier><SnapshotType>automated</SnapshotType>
<Engine>postgres</Engine><Status>creating</Status><PercentProgress>45</PercentProgress></SNAP>`
	snapBackup = `<SNAP><DBSnapshotIdentifier>awsbackup:job-1</DBSnapshotIdentifier>
<DBInstanceIdentifier>orders-db</DBInstanceIdentifier><SnapshotType>awsbackup</SnapshotType>
<Engine>postgres</Engine><Status>available</Status></SNAP>`
	// Only an identifier: every other field is nil.
	snapBare        = `<SNAP><DBSnapshotIdentifier>bare</DBSnapshotIdentifier></SNAP>`
	clusterSnapAuto = `<SNAP><DBClusterSnapshotIdentifier>rds:shop-aurora-2024-05-02-04-00</DBClusterSnapshotIdentifier>
<DBClusterIdentifier>shop-aurora</DBClusterIdentifier><SnapshotType>automated</SnapshotType>
<Engine>aurora-mysql</Engine><EngineVersion>8.0.mysql_aurora.3.05.2</EngineVersion><Status>available</Status>
<AllocatedStorage>1</AllocatedStorage><StorageEncrypted>false</StorageEncrypted>
<SnapshotCreateTime>2024-05-02T04:00:00Z</SnapshotCreateTime>
<DBClusterSnapshotArn>arn:aws:rds:us-east-1:000000000000:cluster-snapshot:rds:shop-aurora-2024-05-02-04-00</DBClusterSnapshotArn></SNAP>`
	// An AWS Backup snapshot of an Aurora cluster: the cluster API lists it
	// without a type filter.
	clusterSnapBackup = `<SNAP><DBClusterSnapshotIdentifier>awsbackup:job-2</DBClusterSnapshotIdentifier>
<DBClusterIdentifier>shop-aurora</DBClusterIdentifier><SnapshotType>manual</SnapshotType><Engine>aurora-mysql</Engine></SNAP>`
	// A cluster snapshot with the identifier of a DB snapshot: the two kinds
	// have separate namespaces.
	clusterSnapSameId = `<SNAP><DBClusterSnapshotIdentifier>orders-before-upgrade</DBClusterSnapshotIdentifier>
<DBClusterIdentifier>orders-cluster</DBClusterIdentifier><SnapshotType>manual</SnapshotType><Engine>mysql</Engine></SNAP>`
)

func localTime(s string) string {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t.Local().Format("2006-01-02 15:04:05")
}

func TestGetRDSBackupsRegion(t *testing.T) {
	s := &rdsSnapStub{pages: map[string]rdsPage{
		"DescribeDBSnapshots||":           {body: snapManual, next: "p2"},
		"DescribeDBSnapshots||p2":         {body: snapAutomated + snapBare},
		"DescribeDBSnapshots|/awsbackup|": {body: snapBackup + snapManual}, // snapManual again: listed once
		"DescribeDBClusterSnapshots||":    {body: clusterSnapAuto, next: "c2"},
		"DescribeDBClusterSnapshots||c2":  {body: clusterSnapSameId},
	}}
	got, err := GetRDSBackups(s.config(t), RDSBackupSource{})
	require.NoError(t, err)

	assert.Equal(t, []RDSBackupResp{
		{
			Kind: "instance", SnapshotId: "orders-before-upgrade", SourceId: "orders-db", Type: "manual",
			Engine: "postgres", EngineVersion: "16.3", Status: "available", Progress: 100, AllocatedStorage: 100,
			Encrypted: true, Created: localTime("2024-05-01T03:10:00Z"),
			Arn: "arn:aws:rds:us-east-1:000000000000:snapshot:orders-before-upgrade",
		},
		{Kind: "instance", SnapshotId: "rds:orders-db-2024-05-02-03-10", SourceId: "orders-db", Type: "automated", Engine: "postgres", Status: "creating", Progress: 45},
		{Kind: "instance", SnapshotId: "bare"},
		{Kind: "instance", SnapshotId: "awsbackup:job-1", SourceId: "orders-db", Type: "awsbackup", Engine: "postgres", Status: "available"},
		{
			Kind: "cluster", SnapshotId: "rds:shop-aurora-2024-05-02-04-00", SourceId: "shop-aurora", Type: "automated",
			Engine: "aurora-mysql", EngineVersion: "8.0.mysql_aurora.3.05.2", Status: "available", AllocatedStorage: 1,
			Created: localTime("2024-05-02T04:00:00Z"),
			Arn:     "arn:aws:rds:us-east-1:000000000000:cluster-snapshot:rds:shop-aurora-2024-05-02-04-00",
		},
		{Kind: "cluster", SnapshotId: "orders-before-upgrade", SourceId: "orders-cluster", Type: "manual", Engine: "mysql"},
	}, got)

	assert.Equal(t, []string{
		"DescribeDBSnapshots",
		"DescribeDBSnapshots Marker=p2",
		"DescribeDBSnapshots SnapshotType=awsbackup",
		"DescribeDBClusterSnapshots",
		"DescribeDBClusterSnapshots Marker=c2",
	}, s.calls())
	for _, r := range s.requests {
		assert.Equal(t, "100", r.Get("MaxRecords"))
	}
}

func TestGetRDSBackupsEmpty(t *testing.T) {
	s := &rdsSnapStub{}
	got, err := GetRDSBackups(s.config(t), RDSBackupSource{})
	require.NoError(t, err)
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

// The drill-down from a DB instance picks the API by the instance's engine
// and cluster.
func TestGetRDSBackupsOfInstance(t *testing.T) {
	uu := map[string]struct {
		src       RDSBackupSource
		wantCalls []string
		wantIDs   []string
	}{
		"plain_instance": {
			src: RDSBackupSource{InstanceId: "orders-db", Engine: "postgres"},
			wantCalls: []string{
				"DescribeDBSnapshots DBInstanceIdentifier=orders-db",
				"DescribeDBSnapshots DBInstanceIdentifier=orders-db SnapshotType=awsbackup",
			},
			wantIDs: []string{"orders-before-upgrade", "awsbackup:job-1"},
		},
		// DescribeDBSnapshots returns nothing for Aurora members.
		"aurora_member": {
			src:       RDSBackupSource{InstanceId: "shop-aurora-1", ClusterId: "shop-aurora", Engine: "aurora-mysql"},
			wantCalls: []string{"DescribeDBClusterSnapshots DBClusterIdentifier=shop-aurora"},
			wantIDs:   []string{"rds:shop-aurora-2024-05-02-04-00"},
		},
		"neptune_member": {
			src:       RDSBackupSource{InstanceId: "graph-1", ClusterId: "graph", Engine: "neptune"},
			wantCalls: []string{"DescribeDBClusterSnapshots DBClusterIdentifier=graph"},
		},
		// A Multi-AZ DB cluster member has a cluster but a non-Aurora engine.
		"multi_az_cluster_member": {
			src: RDSBackupSource{InstanceId: "maz-1", ClusterId: "maz", Engine: "mysql"},
			wantCalls: []string{
				"DescribeDBSnapshots DBInstanceIdentifier=maz-1",
				"DescribeDBSnapshots DBInstanceIdentifier=maz-1 SnapshotType=awsbackup",
				"DescribeDBClusterSnapshots DBClusterIdentifier=maz",
			},
			wantIDs: []string{"maz-cluster-snap"},
		},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := &rdsSnapStub{pages: map[string]rdsPage{
				"DescribeDBSnapshots|orders-db|":           {body: snapManual},
				"DescribeDBSnapshots|orders-db/awsbackup|": {body: snapBackup},
				"DescribeDBClusterSnapshots|shop-aurora|":  {body: clusterSnapAuto},
				"DescribeDBClusterSnapshots|maz|":          {body: `<SNAP><DBClusterSnapshotIdentifier>maz-cluster-snap</DBClusterSnapshotIdentifier></SNAP>`},
				"DescribeDBSnapshots|maz-1|":               {},
				"DescribeDBSnapshots|maz-1/awsbackup|":     {},
				"DescribeDBClusterSnapshots|graph|":        {},
			}}
			got, err := GetRDSBackups(s.config(t), u.src)
			require.NoError(t, err)
			assert.Equal(t, u.wantCalls, s.calls())
			var ids []string
			for _, b := range got {
				ids = append(ids, b.SnapshotId)
			}
			assert.Equal(t, u.wantIDs, ids)
		})
	}
}

// A failed page of any of the requests fails the whole list: a partial list
// would look complete.
func TestGetRDSBackupsPageFails(t *testing.T) {
	for name, pages := range map[string]map[string]rdsPage{
		"db_snapshots_second_page": {
			"DescribeDBSnapshots||":   {body: snapManual, next: "p2"},
			"DescribeDBSnapshots||p2": {body: "!InternalFailure"},
		},
		"awsbackup_snapshots": {
			"DescribeDBSnapshots|/awsbackup|": {body: "!InternalFailure"},
		},
		"cluster_snapshots": {
			"DescribeDBSnapshots||":        {body: snapManual},
			"DescribeDBClusterSnapshots||": {body: "!InternalFailure"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := &rdsSnapStub{pages: pages}
			got, err := GetRDSBackups(s.config(t), RDSBackupSource{})
			assert.ErrorContains(t, err, "InternalFailure")
			assert.Nil(t, got)
		})
	}
}

func TestRDSBackupKey(t *testing.T) {
	assert.Equal(t, "snapshot/rds:db-1", RDSBackupKey("instance", "rds:db-1"))
	assert.Equal(t, "cluster-snapshot/rds:db-1", RDSBackupKey("cluster", "rds:db-1"))
	assert.Equal(t, "cluster-snapshot/x", RDSBackupResp{Kind: RDSBackupKindCluster, SnapshotId: "x"}.Key())
}

func TestGetRDSBackupDescription(t *testing.T) {
	s := &rdsSnapStub{pages: map[string]rdsPage{
		"DescribeDBSnapshots|orders-before-upgrade|":                             {body: snapManual},
		"DescribeDBSnapshots|rds:orders-db-2024-05-02-03-10/automated|":          {body: snapAutomated},
		"DescribeDBSnapshots|awsbackup:job-1/awsbackup|":                         {body: snapBackup},
		"DescribeDBClusterSnapshots|rds:shop-aurora-2024-05-02-04-00/automated|": {body: clusterSnapAuto},
		"DescribeDBClusterSnapshots|awsbackup:job-2|":                            {body: clusterSnapBackup},
		"DescribeDBClusterSnapshots|orders-before-upgrade|":                      {body: clusterSnapSameId},
		"DescribeDBSnapshots|broken|":                                            {body: "!DBSnapshotNotFound"},
	}}
	cfg := s.config(t)

	for key, want := range map[string]struct{ field, id string }{
		"snapshot/orders-before-upgrade":                    {"DBSnapshotIdentifier", "orders-before-upgrade"},
		"snapshot/rds:orders-db-2024-05-02-03-10":           {"DBSnapshotIdentifier", "rds:orders-db-2024-05-02-03-10"},
		"snapshot/awsbackup:job-1":                          {"DBSnapshotIdentifier", "awsbackup:job-1"},
		"cluster-snapshot/rds:shop-aurora-2024-05-02-04-00": {"DBClusterSnapshotIdentifier", "rds:shop-aurora-2024-05-02-04-00"},
		"cluster-snapshot/orders-before-upgrade":            {"DBClusterSnapshotIdentifier", "orders-before-upgrade"},
		// No SnapshotType: the cluster API has no awsbackup type.
		"cluster-snapshot/awsbackup:job-2": {"DBClusterSnapshotIdentifier", "awsbackup:job-2"},
	} {
		raw, err := GetRDSBackupDescription(cfg, key)
		require.NoError(t, err, key)
		var doc map[string]any
		require.NoError(t, json.Unmarshal([]byte(raw), &doc), key)
		assert.Equal(t, want.id, doc[want.field], key)
		assert.NotContains(t, doc, "ResultMetadata", "the document is the snapshot itself")
	}

	raw, err := GetRDSBackupDescription(cfg, "snapshot/missing")
	assert.EqualError(t, err, "DB snapshot missing not found")
	assert.Equal(t, "", raw)

	_, err = GetRDSBackupDescription(cfg, "cluster-snapshot/missing")
	assert.EqualError(t, err, "DB cluster snapshot missing not found")

	_, err = GetRDSBackupDescription(cfg, "snapshot/broken")
	assert.ErrorContains(t, err, "DBSnapshotNotFound")

	n := len(s.requests)
	_, err = GetRDSBackupDescription(cfg, "orders-before-upgrade")
	assert.EqualError(t, err, `not an RDS backup: "orders-before-upgrade"`)
	assert.Len(t, s.requests, n, "no request for a bad key")
}
