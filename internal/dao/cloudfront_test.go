package dao

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cloudFrontCtx returns a context whose AWS session points at a CloudFront
// stub with one distribution, E1. With fail set, every call fails the way
// LocalStack community does for a service it does not serve.
func cloudFrontCtx(t *testing.T, fail bool) context.Context {
	t.Helper()
	const ns = `xmlns="http://cloudfront.amazonaws.com/doc/2020-05-31/"`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		notFound := func(code string) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<ErrorResponse ` + ns + `><Error><Type>Sender</Type><Code>` + code + `</Code><Message>not found</Message></Error></ErrorResponse>`))
		}
		switch {
		case fail:
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte(`<ErrorResponse><Error><Code>InternalFailure</Code><Message>API for service 'cloudfront' not yet implemented or pro feature</Message></Error></ErrorResponse>`))
		case r.URL.Path == "/2020-05-31/distribution":
			_, _ = w.Write([]byte(`<DistributionList ` + ns + `><IsTruncated>false</IsTruncated><Quantity>1</Quantity><Items><DistributionSummary>
<Id>E1</Id><DomainName>d1.cloudfront.net</DomainName><Status>Deployed</Status><Enabled>true</Enabled></DistributionSummary></Items></DistributionList>`))
		case r.URL.Path == "/2020-05-31/distribution/E1":
			_, _ = w.Write([]byte(`<Distribution ` + ns + `><Id>E1</Id><DomainName>d1.cloudfront.net</DomainName>
<DistributionConfig><Comment>c</Comment><Enabled>true</Enabled></DistributionConfig></Distribution>`))
		case strings.HasPrefix(r.URL.Path, "/2020-05-31/distribution/"):
			notFound("NoSuchDistribution")
		default:
			notFound("InvalidAction")
		}
	}))
	t.Cleanup(srv.Close)
	cfg := awsV2.Config{
		Region:           "ap-south-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     awsV2.String(srv.URL),
		RetryMaxAttempts: 1,
	}
	return context.WithValue(context.Background(), internal.KeySession, cfg)
}

func TestCloudFrontList(t *testing.T) {
	var c CloudFront
	objs, err := c.List(cloudFrontCtx(t, false))
	require.NoError(t, err)
	require.Len(t, objs, 1)
	d := objs[0].(aws.CloudFrontDistributionResp)
	assert.Equal(t, "E1", d.Id)
	assert.Equal(t, "d1.cloudfront.net", d.DomainName)
}

// An API the endpoint lacks gives an error, which the browser flashes.
func TestCloudFrontListFails(t *testing.T) {
	var c CloudFront
	objs, err := c.List(cloudFrontCtx(t, true))
	assert.ErrorContains(t, err, "not yet implemented or pro feature")
	assert.Empty(t, objs)
}

func TestCloudFrontNoSession(t *testing.T) {
	var c CloudFront
	_, err := c.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)

	_, err = c.Describe("E1")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")

	c.Init(context.Background())
	_, err = c.Describe("E1")
	assert.ErrorIs(t, err, errNoAWSSession)
}

func TestCloudFrontDescribe(t *testing.T) {
	var c CloudFront
	c.Init(cloudFrontCtx(t, false))
	raw, err := c.Describe("E1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"DomainName": "d1.cloudfront.net"`)

	raw, err = c.Describe("E404")
	assert.ErrorContains(t, err, "NoSuchDistribution")
	assert.Equal(t, "", raw)
}
