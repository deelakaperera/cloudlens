package details

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// sgOutput is a DescribeSecurityGroupsOutput as GetSingleSecGrp marshals it,
// with rules of every peer kind: IPv4, IPv6, prefix list, same-account and
// cross-account security groups, ICMP, a port range and all traffic.
const sgOutput = `{
 "NextToken": null,
 "SecurityGroups": [
  {
   "Description": "web tier",
   "GroupId": "sg-0abc",
   "GroupName": "web",
   "IpPermissions": [
    {
     "FromPort": 443,
     "IpProtocol": "tcp",
     "IpRanges": [{"CidrIp": "0.0.0.0/0", "Description": "https"}],
     "Ipv6Ranges": [{"CidrIpv6": "::/0", "Description": null}],
     "PrefixListIds": [],
     "ToPort": 443,
     "UserIdGroupPairs": []
    },
    {
     "FromPort": 1024,
     "IpProtocol": "udp",
     "IpRanges": [],
     "Ipv6Ranges": [],
     "PrefixListIds": [{"Description": "s3", "PrefixListId": "pl-123"}],
     "ToPort": 65535,
     "UserIdGroupPairs": [
      {"Description": "from lb", "GroupId": "sg-0lb", "GroupName": null, "UserId": "000000000000"},
      {"GroupId": "sg-0ext", "UserId": "111122223333"}
     ]
    },
    {"FromPort": 8, "IpProtocol": "icmp", "IpRanges": [{"CidrIp": "10.0.0.0/8"}], "ToPort": -1},
    {"IpProtocol": "-1", "UserIdGroupPairs": [{"GroupId": "sg-0abc", "GroupName": "web", "UserId": "000000000000"}]}
   ],
   "IpPermissionsEgress": [
    {"IpProtocol": "-1", "IpRanges": [{"CidrIp": "0.0.0.0/0"}], "Ipv6Ranges": [{"CidrIpv6": "::/0"}]}
   ],
   "OwnerId": "000000000000",
   "Tags": [{"Key": "env", "Value": "prod"}, {"Key": "Name", "Value": "web-sg"}],
   "VpcId": "vpc-1"
  }
 ],
 "ResultMetadata": {}
}`

func TestRenderSecurityGroup(t *testing.T) {
	want := `SECURITY GROUP
──────────────
Group ID      sg-0abc
Group name    web
Name          web-sg
Description   web tier
VPC ID        vpc-1
Owner ID      000000000000

INBOUND RULES (7)
─────────────────
┌──────────┬──────────────────┬──────────────────────┬─────────────┐
│ Protocol │ Port range       │ Source               │ Description │
├──────────┼──────────────────┼──────────────────────┼─────────────┤
│ TCP      │ 443              │ 0.0.0.0/0            │ https       │
│ TCP      │ 443              │ ::/0                 │             │
│ UDP      │ 1024-65535       │ pl-123               │ s3          │
│ UDP      │ 1024-65535       │ sg-0lb               │ from lb     │
│ UDP      │ 1024-65535       │ 111122223333/sg-0ext │             │
│ ICMP     │ Echo request (8) │ 10.0.0.0/8           │             │
│ All      │ All              │ sg-0abc (web)        │             │
└──────────┴──────────────────┴──────────────────────┴─────────────┘

OUTBOUND RULES (2)
──────────────────
┌──────────┬────────────┬─────────────┬─────────────┐
│ Protocol │ Port range │ Destination │ Description │
├──────────┼────────────┼─────────────┼─────────────┤
│ All      │ All        │ 0.0.0.0/0   │             │
│ All      │ All        │ ::/0        │             │
└──────────┴────────────┴─────────────┴─────────────┘

TAGS (2)
────────
┌──────┬────────┐
│ Key  │ Value  │
├──────┼────────┤
│ Name │ web-sg │
│ env  │ prod   │
└──────┴────────┘
`
	assert.Equal(t, want, Render("sg", sgOutput))
	// The view registers SG under both spellings.
	assert.Equal(t, want, Render("SG", sgOutput))
}

func TestRenderSecurityGroupWithoutRules(t *testing.T) {
	out := Render("sg", `{"SecurityGroups":[{"GroupId":"sg-1","GroupName":"empty","IpPermissions":[],"IpPermissionsEgress":null}]}`)

	assert.Contains(t, out, "INBOUND RULES (0)\n─────────────────\n(none)\n")
	assert.Contains(t, out, "OUTBOUND RULES (0)\n──────────────────\n(none)\n")
	assert.Contains(t, out, "TAGS (0)\n────────\n(none)\n")
	// Empty fields are left out.
	assert.NotContains(t, out, "VPC ID")
}

func TestPortRange(t *testing.T) {
	uu := map[string]struct {
		proto    string
		from, to any
		want     string
	}{
		"all traffic":       {"-1", nil, nil, "All"},
		"single port":       {"tcp", num("22"), num("22"), "22"},
		"range":             {"tcp", num("8000"), num("8080"), "8000-8080"},
		"full range":        {"tcp", num("0"), num("65535"), "0-65535"},
		"no ports":          {"tcp", nil, nil, "All"},
		"numeric tcp":       {"6", num("80"), num("80"), "80"},
		"icmp all":          {"icmp", num("-1"), num("-1"), "All"},
		"icmp type":         {"icmp", num("8"), num("-1"), "Echo request (8)"},
		"icmp type code":    {"icmp", num("3"), num("4"), "Destination unreachable (3) code 4"},
		"icmp unknown type": {"icmp", num("42"), num("-1"), "Type 42"},
		"icmpv6 type":       {"icmpv6", num("128"), num("0"), "Type 128 code 0"},
		"other protocol":    {"50", nil, nil, "All"},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.want, portRange(u.proto, u.from, u.to))
		})
	}
}

func TestProtocol(t *testing.T) {
	for in, want := range map[string]string{
		"-1": "All", "tcp": "TCP", "UDP": "UDP", "17": "UDP", "icmp": "ICMP", "icmpv6": "ICMPv6", "58": "ICMPv6", "50": "50", "": "-",
	} {
		assert.Equal(t, want, protocol(in), in)
	}
}

func TestRenderSecurityGroupPeerWithoutEntries(t *testing.T) {
	out := Render("sg", `{"SecurityGroups":[{"GroupId":"sg-1","IpPermissions":[{"IpProtocol":"tcp","FromPort":22,"ToPort":22}]}]}`)

	assert.Contains(t, out, "│ TCP      │ 22         │ -      │             │")
}

func TestRenderSecurityGroupPeering(t *testing.T) {
	out := Render("sg", `{"SecurityGroups":[{"GroupId":"sg-1","OwnerId":"1","IpPermissions":[{"IpProtocol":"tcp","FromPort":5432,"ToPort":5432,
		"UserIdGroupPairs":[{"GroupId":"sg-9","UserId":"2","VpcPeeringConnectionId":"pcx-1","PeeringStatus":"active"}]}]}]}`)

	assert.Contains(t, out, "│ 2/sg-9 via pcx-1 │")
}

const vpcJSON = `{
 "CidrBlock": "10.20.0.0/16",
 "CidrBlockAssociationSet": [
  {"AssociationId": "vpc-cidr-assoc-1", "CidrBlock": "10.20.0.0/16", "CidrBlockState": {"State": "associated", "StatusMessage": null}}
 ],
 "DhcpOptionsId": "dopt-1",
 "InstanceTenancy": "default",
 "Ipv6CidrBlockAssociationSet": [
  {"AssociationId": "vpc-cidr-assoc-2", "Ipv6CidrBlock": "2600:1f18::/56", "Ipv6CidrBlockState": {"State": "associated"}, "NetworkBorderGroup": "us-east-1"}
 ],
 "IsDefault": false,
 "OwnerId": "000000000000",
 "State": "available",
 "Tags": [{"Key": "Name", "Value": "core"}],
 "VpcId": "vpc-ee33"
}`

func TestRenderVPC(t *testing.T) {
	want := `VPC
───
VPC ID         vpc-ee33
Name           core
State          available
IPv4 CIDR      10.20.0.0/16
Default VPC    false
Tenancy        default
DHCP options   dopt-1
Owner ID       000000000000

IPV4 CIDR BLOCKS (1)
────────────────────
┌──────────────┬────────────┬──────────────────┐
│ CIDR         │ State      │ Association ID   │
├──────────────┼────────────┼──────────────────┤
│ 10.20.0.0/16 │ associated │ vpc-cidr-assoc-1 │
└──────────────┴────────────┴──────────────────┘

IPV6 CIDR BLOCKS (1)
────────────────────
┌────────────────┬────────────┬──────────────────┐
│ CIDR           │ State      │ Association ID   │
├────────────────┼────────────┼──────────────────┤
│ 2600:1f18::/56 │ associated │ vpc-cidr-assoc-2 │
└────────────────┴────────────┴──────────────────┘

TAGS (1)
────────
┌──────┬───────┐
│ Key  │ Value │
├──────┼───────┤
│ Name │ core  │
└──────┴───────┘
`
	assert.Equal(t, want, Render("vpc", vpcJSON))
}

// vpcDescription is a VPC describe document (aws.VpcDescription): the Vpc
// fields plus AssociatedSubnets. extra is spliced in after the subnets.
func vpcDescription(subnets, extra string) string {
	return `{"CidrBlock": "10.20.0.0/16", "State": "available", "VpcId": "vpc-ee33",
 "Tags": [{"Key": "Name", "Value": "core"}],
 "AssociatedSubnets": ` + subnets + extra + `}`
}

const vpcSubnets = `[
 {"AvailabilityZone": "us-east-1a", "AvailableIpAddressCount": 251, "CidrBlock": "10.20.1.0/24", "MapPublicIpOnLaunch": true,
  "State": "available", "SubnetId": "subnet-1", "Tags": [{"Key": "Name", "Value": "public-a"}], "VpcId": "vpc-ee33"},
 {"AvailabilityZone": "us-east-1b", "AvailableIpAddressCount": 4091, "CidrBlock": "10.20.16.0/20", "MapPublicIpOnLaunch": false,
  "State": "available", "SubnetId": "subnet-2", "Tags": [{"Key": "env", "Value": "prod"}], "VpcId": "vpc-ee33"}
]`

func TestRenderVPCAssociatedSubnets(t *testing.T) {
	want := `VPC
───
VPC ID      vpc-ee33
Name        core
State       available
IPv4 CIDR   10.20.0.0/16

IPV4 CIDR BLOCKS (0)
────────────────────
(none)

ASSOCIATED SUBNETS (2)
──────────────────────
┌───────────┬──────────┬───────────────┬────────────┬───────────┬───────────────┬──────────────────┐
│ Subnet ID │ Name     │ IPv4 CIDR     │ AZ         │ State     │ Available IPs │ Auto public IPv4 │
├───────────┼──────────┼───────────────┼────────────┼───────────┼───────────────┼──────────────────┤
│ subnet-1  │ public-a │ 10.20.1.0/24  │ us-east-1a │ available │ 251           │ true             │
│ subnet-2  │          │ 10.20.16.0/20 │ us-east-1b │ available │ 4091          │ false            │
└───────────┴──────────┴───────────────┴────────────┴───────────┴───────────────┴──────────────────┘

TAGS (1)
────────
┌──────┬───────┐
│ Key  │ Value │
├──────┼───────┤
│ Name │ core  │
└──────┴───────┘
`
	assert.Equal(t, want, Render("vpc", vpcDescription(vpcSubnets, "")))
}

func TestRenderVPCAssociatedSubnetsCases(t *testing.T) {
	uu := map[string]struct {
		raw     string
		want    []string
		wantNot []string
	}{
		"no subnets": {
			raw:  vpcDescription("[]", ""),
			want: []string{"ASSOCIATED SUBNETS (0)\n──────────────────────\n(none)\n"},
		},
		"bare vpc has no section": {
			raw:     vpcJSON,
			wantNot: []string{"ASSOCIATED SUBNETS"},
		},
		"listing failed": {
			raw:     vpcDescription("null", `, "AssociatedSubnetsError": "operation error EC2: DescribeSubnets, UnauthorizedOperation"`),
			want:    []string{"ASSOCIATED SUBNETS\n──────────────────\n(could not list the subnets: operation error EC2: DescribeSubnets, UnauthorizedOperation)\n\nTAGS (1)"},
			wantNot: []string{"SUBNETS ("},
		},
		"listing failed part way": {
			raw: vpcDescription(vpcSubnets, `, "AssociatedSubnetsError": "throttled"`),
			want: []string{
				"ASSOCIATED SUBNETS\n──────────────────\n┌",
				"│ subnet-2  │          │ 10.20.16.0/20 │",
				"┘\n(list incomplete: throttled)\n",
			},
		},
		"ipv6 column only when a subnet has one": {
			raw: vpcDescription(`[{"SubnetId": "subnet-v6", "AvailabilityZone": "us-east-1a", "State": "available",
				"Ipv6CidrBlockAssociationSet": [{"Ipv6CidrBlock": "2600:1f18::/64"}, {"Ipv6CidrBlock": "2600:1f18:0:1::/64"}]},
				{"SubnetId": "subnet-4", "CidrBlock": "10.20.4.0/24"}]`, ""),
			want: []string{
				"│ Subnet ID │ Name │ IPv4 CIDR    │ IPv6 CIDR                          │ AZ         │",
				"│ subnet-v6 │      │              │ 2600:1f18::/64, 2600:1f18:0:1::/64 │ us-east-1a │",
				"│ subnet-4  │      │ 10.20.4.0/24 │                                    │            │",
			},
		},
		"removed ipv6 blocks are left out": {
			raw: vpcDescription(`[{"SubnetId": "subnet-1", "CidrBlock": "10.20.1.0/24", "Ipv6CidrBlockAssociationSet": [
				{"Ipv6CidrBlock": "2600:1f18::/64", "Ipv6CidrBlockState": {"State": "disassociated"}},
				{"Ipv6CidrBlock": "2600:1f18:0:9::/64", "Ipv6CidrBlockState": {"State": "failed"}}]}]`, ""),
			want:    []string{"│ subnet-1  │      │ 10.20.1.0/24 │"},
			wantNot: []string{"IPv6 CIDR", "2600:1f18"},
		},
		"entries that are not objects are skipped": {
			raw:  vpcDescription(`[1, "x", {"SubnetId": "subnet-1"}]`, ""),
			want: []string{"ASSOCIATED SUBNETS (1)\n", "│ subnet-1  │"},
		},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			out := Render("vpc", u.raw)
			assert.True(t, strings.HasPrefix(out, "VPC\n───\n"), out)
			for _, w := range u.want {
				assert.Contains(t, out, w)
			}
			for _, w := range u.wantNot {
				assert.NotContains(t, out, w)
			}
		})
	}
}

func TestRenderSubnet(t *testing.T) {
	out := Render("subnet", `{
 "AssignIpv6AddressOnCreation": false,
 "AvailabilityZone": "us-east-1a",
 "AvailabilityZoneId": "use1-az1",
 "AvailableIpAddressCount": 251,
 "CidrBlock": "10.20.1.0/24",
 "DefaultForAz": false,
 "MapPublicIpOnLaunch": true,
 "OwnerId": "000000000000",
 "State": "available",
 "SubnetArn": "arn:aws:ec2:us-east-1:000000000000:subnet/subnet-1",
 "SubnetId": "subnet-1",
 "Tags": [{"Key": "Name", "Value": "public-a"}],
 "VpcId": "vpc-ee33"
}`)

	assert.True(t, strings.HasPrefix(out, "SUBNET\n──────\nSubnet ID                 subnet-1\nName                      public-a\n"), out)
	assert.Contains(t, out, "Availability zone         us-east-1a (use1-az1)\n")
	assert.Contains(t, out, "Available IPs             251\n")
	assert.Contains(t, out, "Auto-assign public IPv4   true\n")
	assert.NotContains(t, out, "IPV6 CIDR BLOCKS")
	assert.Contains(t, out, "│ Name │ public-a │")
}

const ec2JSON = `{
 "NextToken": null,
 "Reservations": [
  {
   "Groups": [],
   "Instances": [
    {
     "Architecture": "x86_64",
     "BlockDeviceMappings": [
      {"DeviceName": "/dev/sda1", "Ebs": {"AttachTime": "2024-05-01T10:00:00Z", "DeleteOnTermination": true, "Status": "attached", "VolumeId": "vol-1"}}
     ],
     "ImageId": "ami-1",
     "InstanceId": "i-0abc",
     "InstanceType": "t3.micro",
     "KeyName": "ops",
     "LaunchTime": "2024-05-01T10:00:00Z",
     "Monitoring": {"State": "disabled"},
     "NetworkInterfaces": [
      {
       "Association": {"PublicIp": "54.1.2.3"},
       "Groups": [{"GroupId": "sg-0abc", "GroupName": "web"}, {"GroupId": "sg-0def", "GroupName": "ssh"}],
       "NetworkInterfaceId": "eni-1",
       "PrivateIpAddress": "10.20.1.5",
       "Status": "in-use",
       "SubnetId": "subnet-1"
      }
     ],
     "Placement": {"AvailabilityZone": "us-east-1a", "Tenancy": "default"},
     "PrivateIpAddress": "10.20.1.5",
     "PublicIpAddress": "54.1.2.3",
     "SecurityGroups": [{"GroupId": "sg-0abc", "GroupName": "web"}, {"GroupId": "sg-0def", "GroupName": "ssh"}],
     "State": {"Code": 16, "Name": "running"},
     "SubnetId": "subnet-1",
     "Tags": [{"Key": "Name", "Value": "web-1"}],
     "VpcId": "vpc-ee33"
    }
   ],
   "OwnerId": "000000000000",
   "ReservationId": "r-1"
  }
 ],
 "ResultMetadata": {}
}`

func TestRenderEC2(t *testing.T) {
	out := Render("ec2", ec2JSON)

	assert.True(t, strings.HasPrefix(out, "EC2 INSTANCE\n────────────\nInstance ID         i-0abc\nName                web-1\nState               running\n"), out)
	assert.Contains(t, out, "Instance type       t3.micro\n")
	assert.Contains(t, out, "Availability zone   us-east-1a\n")
	assert.Contains(t, out, "Public IPv4         54.1.2.3\n")
	assert.Contains(t, out, "SECURITY GROUPS (2)\n")
	assert.Contains(t, out, "│ sg-0def  │ ssh        │")
	assert.Contains(t, out, "NETWORK INTERFACES (1)\n")
	assert.Contains(t, out, "│ eni-1        │ subnet-1 │ 10.20.1.5  │ 54.1.2.3  │ web, ssh        │ in-use │")
	assert.Contains(t, out, "BLOCK DEVICES (1)\n")
	assert.Contains(t, out, "│ /dev/sda1 │ vol-1     │ attached │ true                  │ 2024-05-01T10:00:00Z │")
	assert.Contains(t, out, "│ Name │ web-1 │")
	// Empty fields are left out.
	assert.NotContains(t, out, "IAM profile")
}

// A dedicated renderer that does not recognise the document hands it to the
// generic rendering.
func TestRenderDedicatedFallsBackToGeneric(t *testing.T) {
	uu := map[string]struct {
		resource, raw, want string
	}{
		"sg without groups":   {"sg", `{"SecurityGroups": [], "NextToken": "x"}`, "NextToken   x\n"},
		"sg not an object":    {"sg", `{"SecurityGroups": [1]}`, "SecurityGroups   1\n"},
		"vpc of another kind": {"vpc", `{"SubnetId": "subnet-1"}`, "SubnetId   subnet-1\n"},
		"ec2 no reservations": {"ec2", `{"Reservations": []}`, "(no details)\n"},
		"subnet array":        {"subnet", `[{"SubnetId": "subnet-1"}]`, "Items (1)\n"},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.True(t, strings.HasPrefix(Render(u.resource, u.raw), u.want), Render(u.resource, u.raw))
		})
	}
}

func num(s string) any {
	v, _ := parse(s)
	return v
}
