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

// mqCtx returns a context whose AWS session points at an Amazon MQ stub
// with one broker, b-1. With fail set, every call fails the way LocalStack
// community does for a Pro-only service.
func mqCtx(t *testing.T, fail bool) context.Context {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if fail {
			w.Header().Set("X-Amzn-ErrorType", "InternalFailure")
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte(`{"message":"API for service 'mq' not yet implemented or pro feature"}`))
			return
		}
		switch r.URL.Path {
		case "/v1/brokers":
			_, _ = w.Write([]byte(`{"brokerSummaries":[{"brokerId":"b-1","brokerName":"orders","deploymentMode":"SINGLE_INSTANCE","engineType":"RABBITMQ","brokerState":"RUNNING"}]}`))
		case "/v1/brokers/b-1":
			_, _ = w.Write([]byte(`{"brokerId":"b-1","engineType":"RABBITMQ","brokerInstances":[{"consoleURL":"https://b-1.mq"}]}`))
		default:
			w.Header().Set("X-Amzn-ErrorType", "NotFoundException")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	t.Cleanup(srv.Close)
	cfg := awsV2.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: awsV2.String(srv.URL),
	}
	return context.WithValue(context.Background(), internal.KeySession, cfg)
}

func TestMQList(t *testing.T) {
	var m MQ
	objs, err := m.List(mqCtx(t, false))
	require.NoError(t, err)
	require.Len(t, objs, 1)
	b := objs[0].(aws.MQBrokerResp)
	assert.Equal(t, "orders", b.BrokerName)
	assert.Equal(t, []string{"https://b-1.mq"}, b.ConsoleURLs)
}

// An API the endpoint lacks gives an error, which the browser flashes.
func TestMQListFails(t *testing.T) {
	var m MQ
	objs, err := m.List(mqCtx(t, true))
	assert.ErrorContains(t, err, "not yet implemented or pro feature")
	assert.Empty(t, objs)
}

func TestMQNoSession(t *testing.T) {
	var m MQ
	_, err := m.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)

	_, err = m.Describe("b-1")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")

	m.Init(context.Background())
	_, err = m.Describe("b-1")
	assert.ErrorIs(t, err, errNoAWSSession)
}

func TestMQDescribe(t *testing.T) {
	var m MQ
	m.Init(mqCtx(t, false))
	raw, err := m.Describe("b-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"ConsoleURL": "https://b-1.mq"`)

	raw, err = m.Describe("b-missing")
	assert.ErrorContains(t, err, "NotFoundException")
	assert.Equal(t, "", raw)
}
