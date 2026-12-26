package dao

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/stretchr/testify/assert"
)

// The user lists return a failed call and a missing session as errors, which
// the browser flashes, not as an empty list.
func TestIAMUserListsFail(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/xml")
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `<ErrorResponse><Error><Type>Sender</Type><Code>AccessDenied</Code><Message>not authorized</Message></Error></ErrorResponse>`)
	}))
	t.Cleanup(srv.Close)
	ctx := context.WithValue(context.Background(), internal.KeySession, awsV2.Config{
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     awsV2.String(srv.URL),
		RetryMaxAttempts: 1,
	})
	ctx = context.WithValue(ctx, internal.GroupName, "devs")

	for name, a := range map[string]Accessor{"users": &IAMU{}, "group users": &IamGroupUser{}} {
		t.Run(name, func(t *testing.T) {
			objs, err := a.List(ctx)
			assert.ErrorContains(t, err, "AccessDenied")
			assert.Empty(t, objs)

			_, err = a.List(context.Background())
			assert.ErrorIs(t, err, errNoAWSSession)
		})
	}
}
