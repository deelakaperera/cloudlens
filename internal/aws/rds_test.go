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

// rdsStub answers the RDS Query API (DescribeDBInstances) with canned XML.
// pages maps the Marker of a list request ("" for the first) to the
// <DBInstance> elements and next Marker of the page; instances maps a
// DBInstanceIdentifier to its <DBInstance> element. A page whose body starts
// with "!" answers with that error code instead. It records each request's
// form values.
type rdsStub struct {
	pages     map[string]rdsPage
	instances map[string]string

	mx       sync.Mutex
	requests []url.Values
}

type rdsPage struct {
	body, next string
}

func (s *rdsStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		s.mx.Lock()
		s.requests = append(s.requests, r.PostForm)
		s.mx.Unlock()
		w.Header().Set("Content-Type", "text/xml")

		if r.PostForm.Get("Action") != "DescribeDBInstances" {
			rdsError(w, http.StatusBadRequest, "InvalidAction")
			return
		}
		var pg rdsPage
		if id := r.PostForm.Get("DBInstanceIdentifier"); id != "" {
			body, ok := s.instances[id]
			if !ok {
				rdsError(w, http.StatusNotFound, "DBInstanceNotFound")
				return
			}
			pg.body = body
		} else {
			var ok bool
			if pg, ok = s.pages[r.PostForm.Get("Marker")]; !ok {
				rdsError(w, http.StatusBadRequest, "InvalidParameterValue")
				return
			}
		}
		if strings.HasPrefix(pg.body, "!") {
			rdsError(w, http.StatusInternalServerError, pg.body[1:])
			return
		}
		marker := ""
		if pg.next != "" {
			marker = "<Marker>" + pg.next + "</Marker>"
		}
		fmt.Fprintf(w, `<DescribeDBInstancesResponse xmlns="http://rds.amazonaws.com/doc/2014-10-31/">
<DescribeDBInstancesResult>%s<DBInstances>%s</DBInstances></DescribeDBInstancesResult>
<ResponseMetadata><RequestId>req-1</RequestId></ResponseMetadata></DescribeDBInstancesResponse>`, marker, pg.body)
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: aws.String(srv.URL),
	}
}

func rdsError(w http.ResponseWriter, status int, code string) {
	w.WriteHeader(status)
	fmt.Fprintf(w, `<ErrorResponse><Error><Type>Sender</Type><Code>%s</Code><Message>%s from stub</Message></Error><RequestId>req-1</RequestId></ErrorResponse>`, code, code)
}

// A Multi-AZ PostgreSQL instance with every listed field set.
const rdsPostgres = `<DBInstance>
<DBInstanceIdentifier>orders-db</DBInstanceIdentifier>
<DBInstanceArn>arn:aws:rds:us-east-1:000000000000:db:orders-db</DBInstanceArn>
<Engine>postgres</Engine><EngineVersion>16.3</EngineVersion>
<DBInstanceClass>db.m6g.large</DBInstanceClass><DBInstanceStatus>available</DBInstanceStatus>
<MultiAZ>true</MultiAZ><AllocatedStorage>100</AllocatedStorage>
<Endpoint><Address>orders-db.abc.us-east-1.rds.amazonaws.com</Address><Port>5432</Port></Endpoint>
<DBSubnetGroup><DBSubnetGroupName>db-subnets</DBSubnetGroupName><VpcId>vpc-1</VpcId>
<Subnets><Subnet><SubnetIdentifier>subnet-a</SubnetIdentifier><SubnetAvailabilityZone><Name>us-east-1a</Name></SubnetAvailabilityZone></Subnet></Subnets></DBSubnetGroup>
<VpcSecurityGroups><VpcSecurityGroupMembership><VpcSecurityGroupId>sg-1</VpcSecurityGroupId><Status>active</Status></VpcSecurityGroupMembership></VpcSecurityGroups>
<InstanceCreateTime>2024-03-01T10:20:30Z</InstanceCreateTime>
<BackupRetentionPeriod>7</BackupRetentionPeriod>
<TagList><Tag><Key>team</Key><Value>payments</Value></Tag></TagList>
</DBInstance>`

// An Aurora cluster member: storage 1, the cluster identifier set.
const rdsAuroraWriter = `<DBInstance>
<DBInstanceIdentifier>shop-aurora-1</DBInstanceIdentifier>
<DBClusterIdentifier>shop-aurora</DBClusterIdentifier>
<Engine>aurora-mysql</Engine><EngineVersion>8.0.mysql_aurora.3.05.2</EngineVersion>
<DBInstanceClass>db.r6g.large</DBInstanceClass><DBInstanceStatus>available</DBInstanceStatus>
<MultiAZ>false</MultiAZ><AllocatedStorage>1</AllocatedStorage>
<Endpoint><Address>shop-aurora-1.abc.us-east-1.rds.amazonaws.com</Address><Port>3306</Port></Endpoint>
<DBSubnetGroup><VpcId>vpc-2</VpcId></DBSubnetGroup>
<InstanceCreateTime>2024-04-02T00:00:00Z</InstanceCreateTime>
</DBInstance>`

// An instance still being created: no endpoint, subnet group, time or flags.
const rdsCreating = `<DBInstance>
<DBInstanceIdentifier>new-db</DBInstanceIdentifier>
<Engine>mysql</Engine><DBInstanceStatus>creating</DBInstanceStatus>
</DBInstance>`

func TestGetRDSInstances(t *testing.T) {
	s := &rdsStub{pages: map[string]rdsPage{
		"":    {body: rdsPostgres + rdsAuroraWriter, next: "tok"},
		"tok": {body: rdsCreating},
	}}
	got, err := GetRDSInstances(s.config(t))
	require.NoError(t, err)

	assert.Equal(t, []RDSInstanceResp{
		{
			InstanceId: "orders-db", InstanceArn: "arn:aws:rds:us-east-1:000000000000:db:orders-db",
			Engine: "postgres", EngineVersion: "16.3", InstanceClass: "db.m6g.large", Status: "available",
			MultiAZ: true, Endpoint: "orders-db.abc.us-east-1.rds.amazonaws.com:5432", AllocatedStorage: 100,
			VpcId: "vpc-1", Created: time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC).Local().Format("2006-01-02 15:04:05"),
		},
		{
			InstanceId: "shop-aurora-1", ClusterId: "shop-aurora",
			Engine: "aurora-mysql", EngineVersion: "8.0.mysql_aurora.3.05.2", InstanceClass: "db.r6g.large", Status: "available",
			Endpoint: "shop-aurora-1.abc.us-east-1.rds.amazonaws.com:3306", AllocatedStorage: 1,
			VpcId: "vpc-2", Created: time.Date(2024, 4, 2, 0, 0, 0, 0, time.UTC).Local().Format("2006-01-02 15:04:05"),
		},
		{InstanceId: "new-db", Engine: "mysql", Status: "creating"},
	}, got)

	require.Len(t, s.requests, 2, "one request per page")
	assert.Equal(t, "100", s.requests[0].Get("MaxRecords"))
	assert.Equal(t, "", s.requests[0].Get("Marker"))
	assert.Equal(t, "tok", s.requests[1].Get("Marker"))
	assert.Equal(t, "", s.requests[0].Get("DBInstanceIdentifier"), "the list is not filtered")
}

func TestGetRDSInstancesEmpty(t *testing.T) {
	s := &rdsStub{pages: map[string]rdsPage{"": {}}}
	got, err := GetRDSInstances(s.config(t))
	require.NoError(t, err)
	assert.Empty(t, got)
}

// A failed page fails the whole list: a partial list would look complete.
func TestGetRDSInstancesPageFails(t *testing.T) {
	s := &rdsStub{pages: map[string]rdsPage{
		"":    {body: rdsPostgres, next: "tok"},
		"tok": {body: "!InternalFailure"},
	}}
	got, err := GetRDSInstances(s.config(t))
	assert.ErrorContains(t, err, "InternalFailure")
	assert.Nil(t, got)
}

func TestGetRDSInstanceDescription(t *testing.T) {
	s := &rdsStub{instances: map[string]string{"orders-db": rdsPostgres, "empty": ""}}
	cfg := s.config(t)

	raw, err := GetRDSInstanceDescription(cfg, "orders-db")
	require.NoError(t, err)
	assert.Equal(t, "orders-db", s.requests[0].Get("DBInstanceIdentifier"))

	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	assert.Equal(t, "orders-db", doc["DBInstanceIdentifier"], "the document is the DBInstance itself")
	assert.Equal(t, "orders-db.abc.us-east-1.rds.amazonaws.com", doc["Endpoint"].(map[string]any)["Address"])
	assert.Equal(t, "sg-1", doc["VpcSecurityGroups"].([]any)[0].(map[string]any)["VpcSecurityGroupId"])
	assert.Equal(t, "payments", doc["TagList"].([]any)[0].(map[string]any)["Value"])
	assert.NotContains(t, doc, "ResultMetadata")

	raw, err = GetRDSInstanceDescription(cfg, "missing")
	assert.ErrorContains(t, err, "DBInstanceNotFound")
	assert.Equal(t, "", raw)

	raw, err = GetRDSInstanceDescription(cfg, "empty")
	assert.EqualError(t, err, "DB instance empty not found")
	assert.Equal(t, "", raw)
}

func TestUsesClusterStorage(t *testing.T) {
	for engine, want := range map[string]bool{
		"aurora-mysql": true, "aurora-postgresql": true, "aurora": true, "Aurora-MySQL": true,
		"docdb": true, "neptune": true,
		"mysql": false, "postgres": false, "mariadb": false, "oracle-ee": false, "sqlserver-se": false, "db2-se": false, "": false,
	} {
		assert.Equal(t, want, UsesClusterStorage(engine), engine)
	}
}
