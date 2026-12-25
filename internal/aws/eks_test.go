package aws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// eksStub answers the EKS REST API with canned JSON:
//   - lists: "clusters|<nextToken>" and "ng:<cluster>|<nextToken>" give the
//     names and next token of a ListClusters / ListNodegroups page;
//   - describes: "cluster:<name>" and "ng:<cluster>/<name>" give the body of
//     the "cluster" / "nodegroup" member.
//
// A body of "!<code>" answers with that error code (ResourceNotFoundException
// with 404, any other with 500). A request without a canned answer gets an
// empty list, or ResourceNotFoundException for a describe. It records each
// request as "<path>[?nextToken=...]" and the most requests in flight.
type eksStub struct {
	lists map[string]eksPage
	docs  map[string]string
	delay time.Duration

	mx             sync.Mutex
	requests       []string
	maxResults     []string
	inFlight, peak int
}

type eksPage struct {
	names []string
	next  string
	err   string
}

func (s *eksStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("nextToken")
		s.mx.Lock()
		req := r.URL.Path
		if token != "" {
			req += "?nextToken=" + token
		}
		s.requests = append(s.requests, req)
		if m := r.URL.Query().Get("maxResults"); m != "" {
			s.maxResults = append(s.maxResults, m)
		}
		s.inFlight++
		if s.inFlight > s.peak {
			s.peak = s.inFlight
		}
		s.mx.Unlock()
		defer func() {
			s.mx.Lock()
			s.inFlight--
			s.mx.Unlock()
		}()
		time.Sleep(s.delay)
		w.Header().Set("Content-Type", "application/json")

		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		switch {
		case len(parts) == 1 && parts[0] == "clusters":
			s.list(w, "clusters", "clusters|"+token)
		case len(parts) == 2 && parts[0] == "clusters":
			s.describe(w, "cluster", "cluster:"+parts[1])
		case len(parts) == 3 && parts[2] == "node-groups":
			s.list(w, "nodegroups", "ng:"+parts[1]+"|"+token)
		case len(parts) == 4 && parts[2] == "node-groups":
			s.describe(w, "nodegroup", "ng:"+parts[1]+"/"+parts[3])
		default:
			eksError(w, "InvalidRequestException")
		}
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     aws.String(srv.URL),
		RetryMaxAttempts: 1,
	}
}

func (s *eksStub) list(w http.ResponseWriter, member, key string) {
	pg := s.lists[key]
	if pg.err != "" {
		eksError(w, pg.err)
		return
	}
	out := map[string]any{member: append([]string{}, pg.names...)}
	if pg.next != "" {
		out["nextToken"] = pg.next
	}
	_ = json.NewEncoder(w).Encode(out)
}

func (s *eksStub) describe(w http.ResponseWriter, member, key string) {
	body, ok := s.docs[key]
	if !ok {
		eksError(w, "ResourceNotFoundException")
		return
	}
	if strings.HasPrefix(body, "!") {
		eksError(w, body[1:])
		return
	}
	fmt.Fprintf(w, `{%q: %s}`, member, body)
}

func eksError(w http.ResponseWriter, code string) {
	w.Header().Set("X-Amzn-ErrorType", code)
	status := http.StatusInternalServerError
	switch code {
	case "ResourceNotFoundException":
		status = http.StatusNotFound
	case "InvalidRequestException", "AccessDeniedException":
		status = http.StatusBadRequest
	}
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"message": "stub %s"}`, code)
}

const (
	// createdAt is 2024-05-01T03:10:00Z in the epoch seconds of the REST
	// JSON protocol.
	eksClusterProd = `{"name": "prod", "arn": "arn:aws:eks:us-east-1:000000000000:cluster/prod",
"status": "ACTIVE", "version": "1.30", "platformVersion": "eks.7",
"endpoint": "https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com",
"resourcesVpcConfig": {"vpcId": "vpc-1", "subnetIds": ["subnet-a", "subnet-b"]},
"createdAt": 1714533000}`
	// Only a name: every other field is nil.
	eksClusterBare = `{"name": "bare"}`
	eksNgSystem    = `{"nodegroupName": "system", "clusterName": "prod",
"nodegroupArn": "arn:aws:eks:us-east-1:000000000000:nodegroup/prod/system/1",
"status": "ACTIVE", "capacityType": "ON_DEMAND", "instanceTypes": ["m6i.large", "m5.large"],
"amiType": "AL2023_x86_64_STANDARD", "scalingConfig": {"desiredSize": 3, "minSize": 2, "maxSize": 6},
"version": "1.30", "releaseVersion": "1.30.0-20240514", "createdAt": 1714533000}`
	eksNgSpot = `{"nodegroupName": "spot", "clusterName": "prod", "status": "CREATING",
"capacityType": "SPOT", "instanceTypes": ["c6i.xlarge"], "scalingConfig": {"desiredSize": 0, "minSize": 0, "maxSize": 10}}`
	// Only a name: no cluster name, no scaling config.
	eksNgBare = `{"nodegroupName": "bare-ng"}`
)

func TestGetEKSClusters(t *testing.T) {
	s := &eksStub{
		lists: map[string]eksPage{
			"clusters|":   {names: []string{"prod", "gone"}, next: "t2"},
			"clusters|t2": {names: []string{"bare", "locked"}},
			"ng:prod|":    {names: []string{"system"}, next: "n2"},
			"ng:prod|n2":  {names: []string{"spot", "gpu"}},
			"ng:locked|":  {err: "AccessDeniedException"},
		},
		docs: map[string]string{
			"cluster:prod":   eksClusterProd,
			"cluster:bare":   eksClusterBare,
			"cluster:locked": `{"name": "locked", "status": "UPDATING"}`,
			// "gone" has no document: deleted after ListClusters.
		},
	}
	got, err := GetEKSClusters(s.config(t))
	require.NoError(t, err)

	assert.Equal(t, []EKSClusterResp{
		{
			Name: "prod", Arn: "arn:aws:eks:us-east-1:000000000000:cluster/prod", Status: "ACTIVE",
			Version: "1.30", PlatformVersion: "eks.7",
			Endpoint: "https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com",
			VpcId:    "vpc-1", NodeGroups: 3, Created: localTime("2024-05-01T03:10:00Z"),
		},
		{Name: "bare"},
		{Name: "locked", Status: "UPDATING", NodeGroupsErr: true},
	}, got, "in ListClusters order; gone is left out")
	assert.Contains(t, s.requests, "/clusters?nextToken=t2")
	assert.Contains(t, s.requests, "/clusters/prod/node-groups?nextToken=n2")
	for _, m := range s.maxResults {
		assert.Equal(t, "100", m)
	}
	assert.NotEmpty(t, s.maxResults)
}

func TestGetEKSClustersEmpty(t *testing.T) {
	s := &eksStub{}
	got, err := GetEKSClusters(s.config(t))
	require.NoError(t, err)
	assert.Empty(t, got)
	assert.Equal(t, []string{"/clusters"}, s.requests)
}

func TestGetEKSClustersFails(t *testing.T) {
	uu := map[string]*eksStub{
		"list_page_2": {lists: map[string]eksPage{
			"clusters|":   {names: []string{"prod"}, next: "t2"},
			"clusters|t2": {err: "ServerException"},
		}, docs: map[string]string{"cluster:prod": eksClusterProd}},
		"describe": {lists: map[string]eksPage{
			"clusters|": {names: []string{"prod", "broken"}},
		}, docs: map[string]string{"cluster:prod": eksClusterProd, "cluster:broken": "!ServerException"}},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			got, err := GetEKSClusters(u.config(t))
			assert.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestGetEKSNodegroupsRegion(t *testing.T) {
	s := &eksStub{
		lists: map[string]eksPage{
			"clusters|":  {names: []string{"prod", "gone", "dev"}},
			"ng:prod|":   {names: []string{"system"}, next: "n2"},
			"ng:prod|n2": {names: []string{"spot", "deleted"}},
			"ng:gone|":   {err: "ResourceNotFoundException"},
			"ng:dev|":    {names: []string{"bare-ng"}},
		},
		docs: map[string]string{
			"ng:prod/system": eksNgSystem,
			"ng:prod/spot":   eksNgSpot,
			"ng:dev/bare-ng": eksNgBare,
			// "prod/deleted" has no document: deleted after ListNodegroups.
		},
	}
	got, err := GetEKSNodegroups(s.config(t), "")
	require.NoError(t, err)

	assert.Equal(t, []EKSNodegroupResp{
		{
			Name: "system", Cluster: "prod", Arn: "arn:aws:eks:us-east-1:000000000000:nodegroup/prod/system/1",
			Status: "ACTIVE", CapacityType: "ON_DEMAND", InstanceTypes: []string{"m6i.large", "m5.large"},
			AmiType: "AL2023_x86_64_STANDARD", DesiredSize: aws.Int32(3), MinSize: aws.Int32(2), MaxSize: aws.Int32(6),
			Version: "1.30", ReleaseVersion: "1.30.0-20240514", Created: localTime("2024-05-01T03:10:00Z"),
		},
		{
			Name: "spot", Cluster: "prod", Status: "CREATING", CapacityType: "SPOT", InstanceTypes: []string{"c6i.xlarge"},
			DesiredSize: aws.Int32(0), MinSize: aws.Int32(0), MaxSize: aws.Int32(10),
		},
		{Name: "bare-ng", Cluster: "dev"},
	}, got, "cluster order, then ListNodegroups order; gone and deleted are left out")
	assert.Equal(t, "prod/system", got[0].Key())
	assert.Equal(t, "dev/bare-ng", got[2].Key(), "the cluster of the request fills a missing clusterName")
}

func TestGetEKSNodegroupsOfCluster(t *testing.T) {
	s := &eksStub{
		lists: map[string]eksPage{
			"clusters|": {names: []string{"prod", "dev"}},
			"ng:prod|":  {names: []string{"system"}},
			"ng:dev|":   {names: []string{"bare-ng"}},
		},
		docs: map[string]string{"ng:prod/system": eksNgSystem, "ng:dev/bare-ng": eksNgBare},
	}
	got, err := GetEKSNodegroups(s.config(t), "prod")
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "system", got[0].Name)
	assert.Equal(t, []string{"/clusters/prod/node-groups", "/clusters/prod/node-groups/system"}, s.requests,
		"no ListClusters and nothing of the other cluster")
}

func TestGetEKSNodegroupsFails(t *testing.T) {
	uu := map[string]struct {
		stub    *eksStub
		cluster string
	}{
		"list_clusters": {stub: &eksStub{lists: map[string]eksPage{"clusters|": {err: "ServerException"}}}},
		"list_page_2": {stub: &eksStub{lists: map[string]eksPage{
			"clusters|":  {names: []string{"prod"}},
			"ng:prod|":   {names: []string{"system"}, next: "n2"},
			"ng:prod|n2": {err: "ServerException"},
		}, docs: map[string]string{"ng:prod/system": eksNgSystem}}},
		"describe": {stub: &eksStub{lists: map[string]eksPage{
			"clusters|": {names: []string{"prod"}},
			"ng:prod|":  {names: []string{"system"}},
		}, docs: map[string]string{"ng:prod/system": "!ServerException"}}},
		// A drill-down into a cluster that is gone tells so.
		"drill_down_cluster_gone": {cluster: "gone", stub: &eksStub{lists: map[string]eksPage{
			"ng:gone|": {err: "ResourceNotFoundException"},
		}}},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			got, err := GetEKSNodegroups(u.stub.config(t), u.cluster)
			assert.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

// The per-row Describe calls run in parallel, but never more than
// eksConcurrency at a time.
func TestGetEKSNodegroupsBoundedConcurrency(t *testing.T) {
	s := &eksStub{lists: map[string]eksPage{}, docs: map[string]string{}, delay: 20 * time.Millisecond}
	var names []string
	for i := 0; i < 30; i++ {
		n := fmt.Sprintf("ng-%02d", i)
		names = append(names, n)
		s.docs["ng:prod/"+n] = fmt.Sprintf(`{"nodegroupName": %q, "clusterName": "prod"}`, n)
	}
	s.lists["ng:prod|"] = eksPage{names: names}

	got, err := GetEKSNodegroups(s.config(t), "prod")
	require.NoError(t, err)
	require.Len(t, got, 30)
	for i, n := range got {
		assert.Equal(t, names[i], n.Name, "order kept")
	}
	assert.LessOrEqual(t, s.peak, eksConcurrency)
	assert.Greater(t, s.peak, 1, "the describes run in parallel")
}

func TestGetEKSDescriptions(t *testing.T) {
	s := &eksStub{docs: map[string]string{"cluster:prod": eksClusterProd, "ng:prod/system": eksNgSystem}}
	cfg := s.config(t)

	doc, err := GetEKSClusterDescription(cfg, "prod")
	require.NoError(t, err)
	var c map[string]any
	require.NoError(t, json.Unmarshal([]byte(doc), &c))
	assert.Equal(t, "prod", c["Name"])
	assert.Equal(t, "vpc-1", c["ResourcesVpcConfig"].(map[string]any)["VpcId"])

	doc, err = GetEKSNodegroupDescription(cfg, "prod/system")
	require.NoError(t, err)
	var n map[string]any
	require.NoError(t, json.Unmarshal([]byte(doc), &n))
	assert.Equal(t, "system", n["NodegroupName"])
	assert.Equal(t, "ON_DEMAND", n["CapacityType"])

	_, err = GetEKSClusterDescription(cfg, "gone")
	assert.Error(t, err)
	_, err = GetEKSNodegroupDescription(cfg, "prod/gone")
	assert.Error(t, err)
	for _, bad := range []string{"system", "/system", "prod/", ""} {
		_, err = GetEKSNodegroupDescription(cfg, bad)
		assert.ErrorContains(t, err, "not an EKS node group", bad)
	}
}
