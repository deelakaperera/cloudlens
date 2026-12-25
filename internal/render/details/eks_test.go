package details

import (
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
	"github.com/stretchr/testify/assert"
)

// The describe documents are SDK values marshalled as
// GetEKSClusterDescription / GetEKSNodegroupDescription do, so an SDK field
// rename fails here.
func TestRenderEKSCluster(t *testing.T) {
	out := Render("eks", marshal(t, &types.Cluster{
		Name:            aws.String("prod"),
		Arn:             aws.String("arn:aws:eks:us-east-1:000000000000:cluster/prod"),
		Status:          types.ClusterStatusActive,
		Version:         aws.String("1.30"),
		PlatformVersion: aws.String("eks.7"),
		CreatedAt:       aws.Time(time.Date(2024, 5, 1, 3, 10, 0, 0, time.UTC)),
		RoleArn:         aws.String("arn:aws:iam::000000000000:role/eks-cluster"),
		Endpoint:        aws.String("https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com"),
		UpgradePolicy:   &types.UpgradePolicyResponse{SupportType: types.SupportTypeStandard},
		ResourcesVpcConfig: &types.VpcConfigResponse{
			VpcId:                  aws.String("vpc-1"),
			SubnetIds:              []string{"subnet-a", "subnet-b"},
			SecurityGroupIds:       []string{"sg-extra"},
			ClusterSecurityGroupId: aws.String("sg-cluster"),
			EndpointPublicAccess:   true,
			EndpointPrivateAccess:  false,
			PublicAccessCidrs:      []string{"203.0.113.0/24"},
		},
		Identity:                &types.Identity{Oidc: &types.OIDC{Issuer: aws.String("https://oidc.eks.us-east-1.amazonaws.com/id/A95FBC0B")}},
		AccessConfig:            &types.AccessConfigResponse{AuthenticationMode: types.AuthenticationModeApiAndConfigMap},
		KubernetesNetworkConfig: &types.KubernetesNetworkConfigResponse{IpFamily: types.IpFamilyIpv4, ServiceIpv4Cidr: aws.String("10.100.0.0/16")},
		Logging: &types.Logging{ClusterLogging: []types.LogSetup{
			{Enabled: aws.Bool(true), Types: []types.LogType{types.LogTypeApi, types.LogTypeAudit}},
			{Enabled: aws.Bool(false), Types: []types.LogType{types.LogTypeScheduler}},
		}},
		EncryptionConfig: []types.EncryptionConfig{{
			Provider:  &types.Provider{KeyArn: aws.String("arn:aws:kms:us-east-1:000000000000:key/k-1")},
			Resources: []string{"secrets"},
		}},
		Health: &types.ClusterHealth{Issues: []types.ClusterIssue{{
			Code: types.ClusterIssueCodeResourceNotFound, Message: aws.String("subnet-c is gone"), ResourceIds: []string{"subnet-c"},
		}}},
		Tags: map[string]string{"team": "platform", "env": "prod"},
	}))

	for _, s := range []string{"CLUSTER", "API SERVER ENDPOINT", "NETWORKING", "CONTROL PLANE LOGGING", "ENCRYPTION", "HEALTH ISSUES (1)", "TAGS (2)"} {
		assert.Contains(t, "\n"+out, "\n"+s+"\n", s)
	}
	assertField(t, out, "Name", "prod")
	assertField(t, out, "Status", "ACTIVE")
	assertField(t, out, "Kubernetes version", "1.30")
	assertField(t, out, "Platform version", "eks.7")
	assertField(t, out, "Support type", "STANDARD")
	assertField(t, out, "Created", "2024-05-01T03:10:00Z")
	assertField(t, out, "Cluster role", "arn:aws:iam::000000000000:role/eks-cluster")
	assertField(t, out, "ARN", "arn:aws:eks:us-east-1:000000000000:cluster/prod")
	assertField(t, out, "Endpoint", "https://A95FBC0B61C9E5DC0F42C47AD2C3B6A1.gr7.us-east-1.eks.amazonaws.com")
	assertField(t, out, "Public access", "yes (203.0.113.0/24)")
	assertField(t, out, "Private access", "no")
	assertField(t, out, "OIDC issuer", "https://oidc.eks.us-east-1.amazonaws.com/id/A95FBC0B")
	assertField(t, out, "Authentication mode", "API_AND_CONFIG_MAP")
	assertField(t, out, "VPC", "vpc-1")
	assertField(t, out, "Subnets", "subnet-a")
	assert.Regexp(t, `(?m)^ {3,}subnet-b$`, out, "one subnet per line")
	assertField(t, out, "Security groups", "sg-extra")
	assertField(t, out, "Cluster security group", "sg-cluster")
	assertField(t, out, "IP family", "ipv4")
	assertField(t, out, "Service IPv4 CIDR", "10.100.0.0/16")
	assertField(t, out, "Enabled", "api, audit")
	assertField(t, out, "Disabled", "scheduler")
	assertField(t, out, "KMS key", "arn:aws:kms:us-east-1:000000000000:key/k-1 (secrets)")
	assert.Contains(t, out, "ResourceNotFound")
	assert.Contains(t, out, "subnet-c is gone")
	assert.Regexp(t, `│ env +│ prod +│`, out)
	assert.NotContains(t, out, "EKS AUTO MODE", "only when Auto Mode is on")
	assert.NotContains(t, out, "Deletion protection", "nil is left out")
}

// A cluster being created has almost nothing set: no panic, no empty
// sections, and the logging section says it is not reported.
func TestRenderEKSClusterSparse(t *testing.T) {
	out := Render("eks", marshal(t, &types.Cluster{Name: aws.String("new"), Status: types.ClusterStatusCreating}))

	assertField(t, out, "Name", "new")
	assertField(t, out, "Status", "CREATING")
	for _, s := range []string{"API SERVER ENDPOINT", "NETWORKING", "ENCRYPTION", "HEALTH ISSUES", "EKS AUTO MODE"} {
		assert.NotContains(t, out, s)
	}
	assert.Contains(t, out, "CONTROL PLANE LOGGING\n─────────────────────\n(not reported)")
	assert.Contains(t, out, "TAGS (0)")
}

func TestRenderEKSClusterAutoModeAndLoggingOff(t *testing.T) {
	out := Render("eks", marshal(t, &types.Cluster{
		Name:          aws.String("auto"),
		ComputeConfig: &types.ComputeConfigResponse{Enabled: aws.Bool(true), NodePools: []string{"general-purpose", "system"}, NodeRoleArn: aws.String("arn:aws:iam::000000000000:role/node")},
		Logging:       &types.Logging{ClusterLogging: []types.LogSetup{{Enabled: aws.Bool(false), Types: []types.LogType{types.LogTypeApi}}}},
	}))
	assert.Contains(t, out, "EKS AUTO MODE")
	assertField(t, out, "Node pools", "general-purpose, system")
	assertField(t, out, "Node role", "arn:aws:iam::000000000000:role/node")
	assertField(t, out, "Enabled", "none")
	assertField(t, out, "Disabled", "api")
}

func TestRenderEKSNodegroup(t *testing.T) {
	out := Render("eks:n", marshal(t, &types.Nodegroup{
		NodegroupName:  aws.String("system"),
		ClusterName:    aws.String("prod"),
		NodegroupArn:   aws.String("arn:aws:eks:us-east-1:000000000000:nodegroup/prod/system/1"),
		Status:         types.NodegroupStatusDegraded,
		CapacityType:   types.CapacityTypesSpot,
		InstanceTypes:  []string{"m6i.large", "m5.large"},
		AmiType:        types.AMITypesAl2023X8664Standard,
		DiskSize:       aws.Int32(20),
		Version:        aws.String("1.30"),
		ReleaseVersion: aws.String("1.30.0-20240514"),
		CreatedAt:      aws.Time(time.Date(2024, 5, 1, 3, 10, 0, 0, time.UTC)),
		NodeRole:       aws.String("arn:aws:iam::000000000000:role/node"),
		ScalingConfig:  &types.NodegroupScalingConfig{DesiredSize: aws.Int32(3), MinSize: aws.Int32(0), MaxSize: aws.Int32(6)},
		UpdateConfig:   &types.NodegroupUpdateConfig{MaxUnavailable: aws.Int32(1)},
		Subnets:        []string{"subnet-a", "subnet-b"},
		LaunchTemplate: &types.LaunchTemplateSpecification{Name: aws.String("nodes"), Id: aws.String("lt-1"), Version: aws.String("4")},
		RemoteAccess:   &types.RemoteAccessConfig{Ec2SshKey: aws.String("ops"), SourceSecurityGroups: []string{"sg-bastion"}},
		Resources: &types.NodegroupResources{
			AutoScalingGroups:         []types.AutoScalingGroup{{Name: aws.String("eks-system-1")}},
			RemoteAccessSecurityGroup: aws.String("sg-remote"),
		},
		Labels: map[string]string{"role": "system"},
		Taints: []types.Taint{{Key: aws.String("CriticalAddonsOnly"), Value: aws.String("true"), Effect: types.TaintEffectNoSchedule}},
		Health: &types.NodegroupHealth{Issues: []types.Issue{{
			Code: types.NodegroupIssueCodeAsgInstanceLaunchFailures, Message: aws.String("Spot capacity"), ResourceIds: []string{"eks-system-1"},
		}}},
		Tags: map[string]string{"team": "platform"},
	}))

	for _, s := range []string{"NODE GROUP", "SCALING", "NODES", "REMOTE ACCESS", "KUBERNETES LABELS (1)", "KUBERNETES TAINTS (1)", "HEALTH ISSUES (1)", "TAGS (1)"} {
		assert.Contains(t, "\n"+out, "\n"+s+"\n", s)
	}
	assertField(t, out, "Name", "system")
	assertField(t, out, "Cluster", "prod")
	assertField(t, out, "Status", "DEGRADED")
	assertField(t, out, "Capacity type", "SPOT")
	assertField(t, out, "Instance types", "m6i.large, m5.large")
	assertField(t, out, "AMI type", "AL2023_x86_64_STANDARD")
	assertField(t, out, "Disk size", "20 GiB")
	assertField(t, out, "Release version", "1.30.0-20240514")
	assertField(t, out, "Desired size", "3")
	assertField(t, out, "Minimum size", "0")
	assertField(t, out, "Maximum size", "6")
	assertField(t, out, "Max unavailable", "1 nodes")
	assertField(t, out, "Node role", "arn:aws:iam::000000000000:role/node")
	assertField(t, out, "Launch template", "nodes (version 4)")
	assert.Regexp(t, `(?m)^ {3,}lt-1$`, out)
	assertField(t, out, "Auto Scaling groups", "eks-system-1")
	assertField(t, out, "Subnets", "subnet-a")
	assertField(t, out, "SSH key pair", "ops")
	assertField(t, out, "Source security groups", "sg-bastion")
	assertField(t, out, "Remote access security group", "sg-remote")
	assert.Regexp(t, `│ role +│ system +│`, out)
	assert.Regexp(t, `│ CriticalAddonsOnly +│ true +│ NO_SCHEDULE +│`, out)
	assert.Contains(t, out, "AsgInstanceLaunchFailures")
	assert.Contains(t, out, "Spot capacity")
}

func TestRenderEKSNodegroupSparse(t *testing.T) {
	out := Render("eks:n", marshal(t, &types.Nodegroup{NodegroupName: aws.String("bare")}))

	assertField(t, out, "Name", "bare")
	for _, s := range []string{"SCALING", "NODES", "REMOTE ACCESS"} {
		assert.NotContains(t, "\n"+out, "\n"+s+"\n", s)
	}
	// Labels, taints and health always show, "(none)" when empty.
	for _, s := range []string{"KUBERNETES LABELS (0)", "KUBERNETES TAINTS (0)", "HEALTH ISSUES (0)", "TAGS (0)"} {
		assert.Contains(t, out, s)
	}
	assert.Equal(t, 4, strings.Count(out, "(none)"))
}

// Documents of another shape get the generic rendering.
func TestRenderEKSOtherShapes(t *testing.T) {
	assert.False(t, eksCluster(&page{}, mustParse(t, `{"Name": "x"}`)), "not a types.Cluster")
	assert.False(t, eksCluster(&page{}, mustParse(t, `[1]`)))
	assert.False(t, eksNodegroup(&page{}, mustParse(t, `{"Name": "x"}`)))
	assert.Contains(t, Render("eks", `{"Name": "x", "Other": "y"}`), "Other")
}

func mustParse(t *testing.T, raw string) any {
	t.Helper()
	v, err := parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
