package dao

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rdsCtx returns a context whose AWS session points at an RDS stub with one
// DB instance, db-1. With fail set, every call fails the way LocalStack
// community does for a Pro-only service.
func rdsCtx(t *testing.T, fail bool) context.Context {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseForm())
		w.Header().Set("Content-Type", "text/xml")
		if fail {
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte(`<ErrorResponse><Error><Code>InternalFailure</Code><Message>API for service 'rds' not yet implemented or pro feature</Message></Error></ErrorResponse>`))
			return
		}
		if id := r.PostForm.Get("DBInstanceIdentifier"); id != "" && id != "db-1" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<ErrorResponse><Error><Code>DBInstanceNotFound</Code><Message>not found</Message></Error></ErrorResponse>`))
			return
		}
		_, _ = w.Write([]byte(`<DescribeDBInstancesResponse><DescribeDBInstancesResult><DBInstances><DBInstance>
<DBInstanceIdentifier>db-1</DBInstanceIdentifier><Engine>mysql</Engine><DBInstanceStatus>available</DBInstanceStatus>
<Endpoint><Address>db-1.rds</Address><Port>3306</Port></Endpoint>
</DBInstance></DBInstances></DescribeDBInstancesResult></DescribeDBInstancesResponse>`))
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

func TestRDSList(t *testing.T) {
	var r RDS
	objs, err := r.List(rdsCtx(t, false))
	require.NoError(t, err)
	require.Len(t, objs, 1)
	in := objs[0].(aws.RDSInstanceResp)
	assert.Equal(t, "db-1", in.InstanceId)
	assert.Equal(t, "db-1.rds:3306", in.Endpoint)
}

// An API the endpoint lacks gives an error, which the browser flashes.
func TestRDSListFails(t *testing.T) {
	var r RDS
	objs, err := r.List(rdsCtx(t, true))
	assert.ErrorContains(t, err, "not yet implemented or pro feature")
	assert.Empty(t, objs)
}

func TestRDSNoSession(t *testing.T) {
	var r RDS
	_, err := r.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)

	_, err = r.Describe("db-1")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")

	r.Init(context.Background())
	_, err = r.Describe("db-1")
	assert.ErrorIs(t, err, errNoAWSSession)
}

func TestRDSDescribe(t *testing.T) {
	var r RDS
	r.Init(rdsCtx(t, false))
	raw, err := r.Describe("db-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"Address": "db-1.rds"`)

	raw, err = r.Describe("db-missing")
	assert.ErrorContains(t, err, "DBInstanceNotFound")
	assert.Equal(t, "", raw)
}
