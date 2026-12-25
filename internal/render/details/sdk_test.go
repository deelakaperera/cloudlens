package details

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
	cl "github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The dedicated renderers read field names of the aws-sdk-go-v2 types. These
// tests marshal real SDK values as internal/aws/ec2.go does, so an SDK
// upgrade that renames a field fails here.

func marshal(t *testing.T, v any) string {
	t.Helper()
	b, err := json.MarshalIndent(v, "", " ")
	require.NoError(t, err)
	return string(b)
}

func TestSDKSecurityGroup(t *testing.T) {
	out := Render("sg", marshal(t, &ec2.DescribeSecurityGroupsOutput{
		SecurityGroups: []types.SecurityGroup{{
			GroupId:     aws.String("sg-1"),
			GroupName:   aws.String("web"),
			Description: aws.String("web tier"),
			OwnerId:     aws.String("111"),
			VpcId:       aws.String("vpc-1"),
			IpPermissions: []types.IpPermission{
				{
					IpProtocol: aws.String("tcp"), FromPort: aws.Int32(443), ToPort: aws.Int32(443),
					IpRanges:   []types.IpRange{{CidrIp: aws.String("0.0.0.0/0"), Description: aws.String("https")}},
					Ipv6Ranges: []types.Ipv6Range{{CidrIpv6: aws.String("::/0")}},
				},
				{
					IpProtocol:       aws.String("-1"),
					PrefixListIds:    []types.PrefixListId{{PrefixListId: aws.String("pl-1")}},
					UserIdGroupPairs: []types.UserIdGroupPair{{GroupId: aws.String("sg-2"), GroupName: aws.String("lb"), UserId: aws.String("222")}},
				},
			},
			IpPermissionsEgress: []types.IpPermission{{IpProtocol: aws.String("udp"), FromPort: aws.Int32(53), ToPort: aws.Int32(53),
				IpRanges: []types.IpRange{{CidrIp: aws.String("10.0.0.2/32")}}}},
			Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("web-sg")}},
		}},
	}))

	assert.Contains(t, out, "Name          web-sg\n")
	assert.Contains(t, out, "│ TCP      │ 443        │ 0.0.0.0/0     │ https       │")
	assert.Contains(t, out, "│ TCP      │ 443        │ ::/0          │             │")
	assert.Contains(t, out, "│ All      │ All        │ pl-1          │             │")
	assert.Contains(t, out, "│ All      │ All        │ 222/sg-2 (lb) │             │")
	assert.Contains(t, out, "│ UDP      │ 53         │ 10.0.0.2/32 │")
}

func TestSDKVPCAndSubnet(t *testing.T) {
	vpcOut := Render("vpc", marshal(t, types.Vpc{
		VpcId: aws.String("vpc-1"), CidrBlock: aws.String("10.0.0.0/16"), State: types.VpcStateAvailable, IsDefault: aws.Bool(false),
		CidrBlockAssociationSet: []types.VpcCidrBlockAssociation{{
			AssociationId: aws.String("a-1"), CidrBlock: aws.String("10.0.0.0/16"),
			CidrBlockState: &types.VpcCidrBlockState{State: types.VpcCidrBlockStateCodeAssociated},
		}},
		Ipv6CidrBlockAssociationSet: []types.VpcIpv6CidrBlockAssociation{{
			AssociationId: aws.String("a-2"), Ipv6CidrBlock: aws.String("2600::/56"),
			Ipv6CidrBlockState: &types.VpcCidrBlockState{State: types.VpcCidrBlockStateCodeAssociated},
		}},
		Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("core")}},
	}))
	assert.Contains(t, vpcOut, "State         available\n")
	assert.Contains(t, vpcOut, "│ 10.0.0.0/16 │ associated │ a-1            │")
	assert.Contains(t, vpcOut, "│ 2600::/56 │ associated │ a-2            │")

	subOut := Render("subnet", marshal(t, types.Subnet{
		SubnetId: aws.String("subnet-1"), VpcId: aws.String("vpc-1"), CidrBlock: aws.String("10.0.1.0/24"),
		AvailableIpAddressCount: aws.Int32(251), MapPublicIpOnLaunch: aws.Bool(true), State: types.SubnetStateAvailable,
		Ipv6CidrBlockAssociationSet: []types.SubnetIpv6CidrBlockAssociation{{
			AssociationId: aws.String("a-3"), Ipv6CidrBlock: aws.String("2600::/64"),
			Ipv6CidrBlockState: &types.SubnetCidrBlockState{State: types.SubnetCidrBlockStateCodeAssociated},
		}},
	}))
	assert.Contains(t, subOut, "Available IPs             251\n")
	assert.Contains(t, subOut, "Auto-assign public IPv4   true\n")
	assert.Contains(t, subOut, "│ 2600::/64 │ associated │ a-3            │")
}

// The VPC describe document as GetSingleVPC marshals it: the Vpc fields at
// the top level (embedded struct) plus the subnets.
func TestSDKVPCDescription(t *testing.T) {
	out := Render("vpc", marshal(t, cl.VpcDescription{
		Vpc: types.Vpc{VpcId: aws.String("vpc-1"), CidrBlock: aws.String("10.0.0.0/16"), State: types.VpcStateAvailable},
		AssociatedSubnets: []types.Subnet{
			{
				SubnetId: aws.String("subnet-1"), VpcId: aws.String("vpc-1"), CidrBlock: aws.String("10.0.1.0/24"),
				AvailabilityZone: aws.String("us-east-1a"), AvailableIpAddressCount: aws.Int32(251),
				MapPublicIpOnLaunch: aws.Bool(true), State: types.SubnetStateAvailable,
				Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("public-a")}},
			},
			{
				SubnetId: aws.String("subnet-2"), VpcId: aws.String("vpc-1"), AvailabilityZone: aws.String("us-east-1b"),
				State:                       types.SubnetStatePending,
				Ipv6CidrBlockAssociationSet: []types.SubnetIpv6CidrBlockAssociation{{Ipv6CidrBlock: aws.String("2600::/64")}},
			},
		},
	}))
	assert.Contains(t, out, "VPC ID      vpc-1\n")
	assert.Contains(t, out, "ASSOCIATED SUBNETS (2)\n")
	assert.Contains(t, out, "│ Subnet ID │ Name     │ IPv4 CIDR   │ IPv6 CIDR │ AZ         │ State     │ Available IPs │ Auto public IPv4 │")
	assert.Contains(t, out, "│ subnet-1  │ public-a │ 10.0.1.0/24 │           │ us-east-1a │ available │ 251           │ true             │")
	assert.Contains(t, out, "│ subnet-2  │          │             │ 2600::/64 │ us-east-1b │ pending   │               │                  │")

	failed := Render("vpc", marshal(t, cl.VpcDescription{
		Vpc:                    types.Vpc{VpcId: aws.String("vpc-1")},
		AssociatedSubnetsError: "UnauthorizedOperation",
	}))
	assert.Contains(t, failed, "ASSOCIATED SUBNETS\n──────────────────\n(could not list the subnets: UnauthorizedOperation)\n")
}

func TestSDKInstance(t *testing.T) {
	at := time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)
	out := Render("ec2", marshal(t, &ec2.DescribeInstancesOutput{Reservations: []types.Reservation{{Instances: []types.Instance{{
		InstanceId: aws.String("i-1"), InstanceType: types.InstanceTypeT3Micro, LaunchTime: &at,
		State:              &types.InstanceState{Name: types.InstanceStateNameRunning},
		Placement:          &types.Placement{AvailabilityZone: aws.String("us-east-1a")},
		IamInstanceProfile: &types.IamInstanceProfile{Arn: aws.String("arn:aws:iam::1:instance-profile/web")},
		Monitoring:         &types.Monitoring{State: types.MonitoringStateDisabled},
		SecurityGroups:     []types.GroupIdentifier{{GroupId: aws.String("sg-1"), GroupName: aws.String("web")}},
		NetworkInterfaces: []types.InstanceNetworkInterface{{
			NetworkInterfaceId: aws.String("eni-1"), SubnetId: aws.String("subnet-1"), PrivateIpAddress: aws.String("10.0.1.5"),
			Association: &types.InstanceNetworkInterfaceAssociation{PublicIp: aws.String("54.1.2.3")},
			Groups:      []types.GroupIdentifier{{GroupId: aws.String("sg-1"), GroupName: aws.String("web")}},
			Status:      types.NetworkInterfaceStatusInUse,
		}},
		BlockDeviceMappings: []types.InstanceBlockDeviceMapping{{
			DeviceName: aws.String("/dev/sda1"),
			Ebs:        &types.EbsInstanceBlockDevice{VolumeId: aws.String("vol-1"), Status: types.AttachmentStatusAttached, DeleteOnTermination: aws.Bool(true), AttachTime: &at},
		}},
		Tags: []types.Tag{{Key: aws.String("Name"), Value: aws.String("web-1")}},
	}}}}}))

	assert.Contains(t, out, "State               running\n")
	assert.Contains(t, out, "Launch time         2024-05-01T10:00:00Z\n")
	assert.Contains(t, out, "Availability zone   us-east-1a\n")
	assert.Contains(t, out, "IAM profile         arn:aws:iam::1:instance-profile/web\n")
	assert.Contains(t, out, "Monitoring          disabled\n")
	assert.Contains(t, out, "│ eni-1        │ subnet-1 │ 10.0.1.5   │ 54.1.2.3  │ web             │ in-use │")
	assert.Contains(t, out, "│ /dev/sda1 │ vol-1     │ attached │ true                  │ 2024-05-01T10:00:00Z │")
	assert.Contains(t, out, "│ Name │ web-1 │")
}
