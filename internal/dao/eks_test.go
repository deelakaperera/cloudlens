package dao

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// eksCtx returns a context whose AWS session points at an EKS stub with the
// clusters prod (node groups system, spot) and dev (node group system). It
// records every request path. With fail, every request fails.
func eksCtx(t *testing.T, paths *[]string, fail bool) context.Context {
	t.Helper()
	var mx sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mx.Lock()
		*paths = append(*paths, r.URL.Path)
		mx.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if fail {
			w.Header().Set("X-Amzn-ErrorType", "AccessDeniedException")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"message": "denied"}`))
			return
		}
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		switch len(parts) {
		case 1:
			_, _ = w.Write([]byte(`{"clusters": ["prod", "dev"]}`))
		case 2:
			fmt.Fprintf(w, `{"cluster": {"name": %q, "status": "ACTIVE"}}`, parts[1])
		case 3:
			if parts[1] == "prod" {
				_, _ = w.Write([]byte(`{"nodegroups": ["system", "spot"]}`))
			} else {
				_, _ = w.Write([]byte(`{"nodegroups": ["system"]}`))
			}
		case 4:
			fmt.Fprintf(w, `{"nodegroup": {"nodegroupName": %q, "clusterName": %q}}`, parts[3], parts[1])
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

func TestEKSList(t *testing.T) {
	var paths []string
	var e EKS
	objs, err := e.List(eksCtx(t, &paths, false))
	require.NoError(t, err)
	require.Len(t, objs, 2)
	assert.Equal(t, aws.EKSClusterResp{Name: "prod", Status: "ACTIVE", NodeGroups: 2}, objs[0])
	assert.Equal(t, aws.EKSClusterResp{Name: "dev", Status: "ACTIVE", NodeGroups: 1}, objs[1])
}

func TestEKSNodegroupList(t *testing.T) {
	uu := map[string]struct {
		cluster any
		want    []string
	}{
		"no_cluster_lists_the_region": {want: []string{"prod/system", "prod/spot", "dev/system"}},
		"drill_down":                  {cluster: "dev", want: []string{"dev/system"}},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			var paths []string
			ctx := eksCtx(t, &paths, false)
			if u.cluster != nil {
				ctx = context.WithValue(ctx, internal.EKSNodegroupCluster, u.cluster)
			}
			var n EKSNodegroup
			objs, err := n.List(ctx)
			require.NoError(t, err)
			var keys []string
			for _, o := range objs {
				keys = append(keys, o.(aws.EKSNodegroupResp).Key())
			}
			assert.Equal(t, u.want, keys)
			if u.cluster != nil {
				for _, p := range paths {
					assert.True(t, strings.HasPrefix(p, "/clusters/dev/"), p)
				}
			}
		})
	}
}

func TestEKSListFails(t *testing.T) {
	var paths []string
	ctx := eksCtx(t, &paths, true)

	var e EKS
	objs, err := e.List(ctx)
	assert.ErrorContains(t, err, "AccessDenied")
	assert.Empty(t, objs)

	var n EKSNodegroup
	objs, err = n.List(ctx)
	assert.ErrorContains(t, err, "AccessDenied")
	assert.Empty(t, objs)
}

func TestEKSNoSession(t *testing.T) {
	var e EKS
	_, err := e.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)
	_, err = e.Describe("prod")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")
	e.Init(context.Background())
	_, err = e.Describe("prod")
	assert.ErrorIs(t, err, errNoAWSSession)

	var n EKSNodegroup
	_, err = n.List(context.Background())
	assert.ErrorIs(t, err, errNoAWSSession)
	_, err = n.Describe("prod/system")
	assert.ErrorIs(t, err, errNoAWSSession, "Describe before Init")
	n.Init(context.Background())
	_, err = n.Describe("prod/system")
	assert.ErrorIs(t, err, errNoAWSSession)
}

func TestEKSDescribe(t *testing.T) {
	var paths []string
	ctx := eksCtx(t, &paths, false)

	var e EKS
	e.Init(ctx)
	raw, err := e.Describe("prod")
	require.NoError(t, err)
	assert.Contains(t, raw, `"Name": "prod"`)

	var n EKSNodegroup
	n.Init(ctx)
	raw, err = n.Describe("dev/system")
	require.NoError(t, err)
	assert.Contains(t, raw, `"NodegroupName": "system"`)
	assert.Contains(t, raw, `"ClusterName": "dev"`)
	assert.Equal(t, []string{"/clusters/prod", "/clusters/dev/node-groups/system"}, paths)
}
