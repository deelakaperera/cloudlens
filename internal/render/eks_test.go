package render

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	cl "github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestEKSRender(t *testing.T) {
	var e EKS
	r := NewRow(8)
	err := e.Render(cl.EKSClusterResp{
		Name: "prod", Status: "ACTIVE", Version: "1.30", PlatformVersion: "eks.7",
		Endpoint: "https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com",
		VpcId:    "vpc-1", NodeGroups: 3, Created: "2024-05-01 03:10:00",
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "prod", r.ID)
	assert.Equal(t, Fields{"prod", "ACTIVE", "1.30", "eks.7", "A95FBC0B….gr7.us-east-1", "vpc-1", "3", "2024-05-01 03:10:00"}, r.Fields)

	h := e.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"Name", "Status", "Version", "Platform", "Endpoint", "VPC", "Node-Groups", "Created"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	// The highlighted letter of each sortable column is its sort key.
	for name, key := range map[string]byte{"Name": 'N', "Status": 'S', "Version": 'V', "Node-Groups": 'G', "Created": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

func TestEKSRenderSparse(t *testing.T) {
	var e EKS
	r := NewRow(8)
	assert.Nil(t, e.Render(cl.EKSClusterResp{Name: "new", Status: "CREATING", NodeGroupsErr: true}, "", &r))
	assert.Equal(t, Fields{"new", "CREATING", "", "", "", "", "?", ""}, r.Fields, "unknown node group count is ?")

	assert.Nil(t, e.Render(cl.EKSClusterResp{Name: "empty"}, "", &r))
	assert.Equal(t, "0", r.Fields[6])

	assert.Error(t, e.Render(cl.EKSNodegroupResp{}, "", &r))
}

func TestEKSEndpoint(t *testing.T) {
	for in, want := range map[string]string{
		"https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com":     "A95FBC0B….gr7.us-east-1",
		"https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.yl4.cn-north-1.eks.amazonaws.com.cn": "A95FBC0B….yl4.cn-north-1",
		// moto: a shorter ID and a trailing slash.
		"https://Z92p3iDestlMztGi5ybu.XLS.us-east-1.eks.amazonaws.com/": "Z92p3iDe….XLS.us-east-1",
		// Short first labels stay whole.
		"https://prod.eks.us-east-1.amazonaws.com": "prod.eks.us-east-1.amazonaws.com",
		"http://localhost:4566":                    "localhost:4566",
		"":                                         "",
	} {
		assert.Equal(t, want, eksEndpoint(in), in)
	}
}

func TestEKSNodegroupRender(t *testing.T) {
	var n EKSNodegroup
	r := NewRow(12)
	err := n.Render(cl.EKSNodegroupResp{
		Name: "system", Cluster: "prod", Status: "ACTIVE", CapacityType: "ON_DEMAND",
		InstanceTypes: []string{"m6i.large", "m5.large"}, AmiType: "AL2023_x86_64_STANDARD",
		DesiredSize: aws.Int32(3), MinSize: aws.Int32(0), MaxSize: aws.Int32(6),
		Version: "1.30", ReleaseVersion: "1.30.0-20240514", Created: "2024-05-01 03:10:00",
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "prod/system", r.ID)
	assert.Equal(t, Fields{"system", "prod", "ACTIVE", "ON_DEMAND", "m6i.large (+1)", "AL2023_x86_64_STANDARD",
		"3", "0", "6", "1.30", "1.30.0-20240514", "2024-05-01 03:10:00"}, r.Fields)

	h := n.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"Name", "Cluster", "Status", "Capacity", "Instance-Types", "AMI-Type", "Desired", "Min", "Max", "Version", "Release", "Created"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	for name, key := range map[string]byte{"Name": 'N', "Cluster": 'l', "Status": 'S', "Capacity": 'y', "Instance-Types": 'I', "AMI-Type": 'A', "Version": 'V', "Created": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

func TestEKSNodegroupRenderSparse(t *testing.T) {
	var n EKSNodegroup
	r := NewRow(12)
	assert.Nil(t, n.Render(cl.EKSNodegroupResp{Name: "bare", Cluster: "dev"}, "", &r))
	assert.Equal(t, "dev/bare", r.ID)
	assert.Equal(t, Fields{"bare", "dev", "", "", "", "", "", "", "", "", "", ""}, r.Fields, "nil sizes are empty, not 0")

	assert.Error(t, n.Render(cl.EKSClusterResp{}, "", &r))
}
