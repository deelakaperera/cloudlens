package details

import (
	"fmt"
	"slices"
	"strings"
)

// Dedicated AWS renderers. Their input is the JSON of the aws-sdk-go-v2
// types, as the describe DAOs marshal them (internal/aws/ec2.go).

// securityGroups renders a DescribeSecurityGroupsOutput:
// {"SecurityGroups": [...], ...}. A bare security group object works too.
func securityGroups(p *page, doc any) bool {
	groups := arr(at(doc, "SecurityGroups"))
	if len(groups) == 0 {
		if o := obj(doc); o != nil && o.get("GroupId") != nil {
			groups = []any{o}
		} else {
			return false
		}
	}
	for i, g := range groups {
		if obj(g) == nil {
			return false
		}
		if i > 0 {
			p.gap()
			p.line(0, strings.Repeat("═", 40))
		}
		securityGroup(p, g)
	}
	return true
}

func securityGroup(p *page, g any) {
	p.heading(0, "SECURITY GROUP")
	p.fields(0, []field{
		{"Group ID", strAt(g, "GroupId")},
		{"Group name", strAt(g, "GroupName")},
		{"Name", nameTag(at(g, "Tags"))},
		{"Description", strAt(g, "Description")},
		{"VPC ID", strAt(g, "VpcId")},
		{"Owner ID", strAt(g, "OwnerId")},
	})
	owner := strAt(g, "OwnerId")

	in := ruleRows(arr(at(g, "IpPermissions")), owner)
	p.heading(0, fmt.Sprintf("INBOUND RULES (%d)", len(in)))
	p.table(0, []string{"Protocol", "Port range", "Source", "Description"}, in)

	out := ruleRows(arr(at(g, "IpPermissionsEgress")), owner)
	p.heading(0, fmt.Sprintf("OUTBOUND RULES (%d)", len(out)))
	p.table(0, []string{"Protocol", "Port range", "Destination", "Description"}, out)

	writeTags(p, at(g, "Tags"))
}

// ruleRows expands IpPermissions into one row per peer: each IPv4 range,
// IPv6 range, prefix list and security group the permission names.
func ruleRows(perms []any, owner string) [][]string {
	var rows [][]string
	for _, perm := range perms {
		proto := protocol(strAt(perm, "IpProtocol"))
		ports := portRange(strAt(perm, "IpProtocol"), at(perm, "FromPort"), at(perm, "ToPort"))
		add := func(peer, desc string) {
			rows = append(rows, []string{proto, ports, peer, desc})
		}
		n := len(rows)
		for _, r := range arr(at(perm, "IpRanges")) {
			add(strAt(r, "CidrIp"), strAt(r, "Description"))
		}
		for _, r := range arr(at(perm, "Ipv6Ranges")) {
			add(strAt(r, "CidrIpv6"), strAt(r, "Description"))
		}
		for _, r := range arr(at(perm, "PrefixListIds")) {
			add(strAt(r, "PrefixListId"), strAt(r, "Description"))
		}
		for _, r := range arr(at(perm, "UserIdGroupPairs")) {
			add(groupPeer(r, owner), strAt(r, "Description"))
		}
		if len(rows) == n {
			add("-", "")
		}
	}
	return rows
}

// groupPeer names a security group peer: "sg-1 (web)", prefixed with the
// account when it is another account's, and with the peering connection.
func groupPeer(pair any, owner string) string {
	s := strAt(pair, "GroupId")
	if s == "" {
		s = strAt(pair, "GroupName")
	} else if name := strAt(pair, "GroupName"); name != "" {
		s += " (" + name + ")"
	}
	if user := strAt(pair, "UserId"); user != "" && user != owner {
		s = user + "/" + s
	}
	if pcx := strAt(pair, "VpcPeeringConnectionId"); pcx != "" {
		s += " via " + pcx
	}
	return s
}

var protocolNames = map[string]string{
	"-1": "All", "all": "All",
	"tcp": "TCP", "6": "TCP",
	"udp": "UDP", "17": "UDP",
	"icmp": "ICMP", "1": "ICMP",
	"icmpv6": "ICMPv6", "58": "ICMPv6",
}

// protocol names an IpProtocol: "-1" is All, other numbers stay numbers.
func protocol(p string) string {
	if n, ok := protocolNames[strings.ToLower(p)]; ok {
		return n
	}
	if p == "" {
		return "-"
	}
	return p
}

var icmpTypes = map[string]string{
	"0":  "Echo reply",
	"3":  "Destination unreachable",
	"5":  "Redirect",
	"8":  "Echo request",
	"11": "Time exceeded",
	"12": "Parameter problem",
	"13": "Timestamp",
	"14": "Timestamp reply",
}

// portRange formats the ports of a permission. For ICMP, FromPort is the
// type and ToPort the code; -1 means all.
func portRange(proto string, from, to any) string {
	f, t := str(from), str(to)
	switch protocol(proto) {
	case "All":
		return "All"
	case "ICMP", "ICMPv6":
		if f == "" || f == "-1" {
			return "All"
		}
		s := "Type " + f
		if protocol(proto) == "ICMP" {
			if name, ok := icmpTypes[f]; ok {
				s = name + " (" + f + ")"
			}
		}
		if t != "" && t != "-1" {
			s += " code " + t
		}
		return s
	}
	switch {
	case f == "" && t == "", f == "-1" || t == "-1":
		return "All"
	case t == "" || f == t:
		return f
	case f == "":
		return t
	}
	return f + "-" + t
}

// vpc renders an ec2 Vpc object, or the VPC describe document
// (aws.VpcDescription): the Vpc fields plus the subnets of the VPC.
func vpc(p *page, doc any) bool {
	v := obj(doc)
	if v == nil || strAt(v, "VpcId") == "" {
		return false
	}
	p.heading(0, "VPC")
	p.fields(0, []field{
		{"VPC ID", strAt(v, "VpcId")},
		{"Name", nameTag(at(v, "Tags"))},
		{"State", strAt(v, "State")},
		{"IPv4 CIDR", strAt(v, "CidrBlock")},
		{"Default VPC", strAt(v, "IsDefault")},
		{"Tenancy", strAt(v, "InstanceTenancy")},
		{"DHCP options", strAt(v, "DhcpOptionsId")},
		{"Owner ID", strAt(v, "OwnerId")},
	})

	var cidrs [][]string
	for _, c := range arr(at(v, "CidrBlockAssociationSet")) {
		cidrs = append(cidrs, []string{strAt(c, "CidrBlock"), strAt(c, "CidrBlockState", "State"), strAt(c, "AssociationId")})
	}
	p.heading(0, fmt.Sprintf("IPV4 CIDR BLOCKS (%d)", len(cidrs)))
	p.table(0, []string{"CIDR", "State", "Association ID"}, cidrs)

	writeIPv6Cidrs(p, at(v, "Ipv6CidrBlockAssociationSet"))
	writeVpcSubnets(p, v)
	writeTags(p, at(v, "Tags"))
	return true
}

// writeVpcSubnets writes the ASSOCIATED SUBNETS table of a VPC describe
// document (aws.VpcDescription: AssociatedSubnets, AssociatedSubnetsError).
// A bare Vpc object has neither key and gets no section. The IPv6 CIDR column
// is shown only when a subnet has an IPv6 block.
func writeVpcSubnets(p *page, v any) {
	list, listed := at(v, "AssociatedSubnets").([]any)
	failure := strAt(v, "AssociatedSubnetsError")
	if !listed && failure == "" {
		return
	}

	var rows [][]string
	hasIPv6 := false
	for _, s := range list {
		if obj(s) == nil {
			continue
		}
		var v6 []string
		for _, c := range arr(at(s, "Ipv6CidrBlockAssociationSet")) {
			// EC2 keeps returning a removed block for a while; leave it out.
			switch strAt(c, "Ipv6CidrBlockState", "State") {
			case "disassociating", "disassociated", "failing", "failed":
				continue
			}
			if b := strAt(c, "Ipv6CidrBlock"); b != "" {
				v6 = append(v6, b)
			}
		}
		hasIPv6 = hasIPv6 || len(v6) > 0
		rows = append(rows, []string{
			strAt(s, "SubnetId"),
			nameTag(at(s, "Tags")),
			strAt(s, "CidrBlock"),
			strings.Join(v6, ", "),
			strAt(s, "AvailabilityZone"),
			strAt(s, "State"),
			strAt(s, "AvailableIpAddressCount"),
			strAt(s, "MapPublicIpOnLaunch"),
		})
	}
	headers := []string{"Subnet ID", "Name", "IPv4 CIDR", "IPv6 CIDR", "AZ", "State", "Available IPs", "Auto public IPv4"}
	if !hasIPv6 {
		headers = slices.Delete(headers, 3, 4)
		for i := range rows {
			rows[i] = slices.Delete(rows[i], 3, 4)
		}
	}

	if failure != "" {
		p.heading(0, "ASSOCIATED SUBNETS")
		if len(rows) > 0 {
			p.table(0, headers, rows)
			p.line(0, "(list incomplete: "+failure+")")
		} else {
			p.line(0, "(could not list the subnets: "+failure+")")
		}
		return
	}
	p.heading(0, fmt.Sprintf("ASSOCIATED SUBNETS (%d)", len(rows)))
	p.table(0, headers, rows)
}

// subnet renders an ec2 Subnet object.
func subnet(p *page, doc any) bool {
	s := obj(doc)
	if s == nil || strAt(s, "SubnetId") == "" {
		return false
	}
	p.heading(0, "SUBNET")
	p.fields(0, []field{
		{"Subnet ID", strAt(s, "SubnetId")},
		{"Name", nameTag(at(s, "Tags"))},
		{"State", strAt(s, "State")},
		{"VPC ID", strAt(s, "VpcId")},
		{"IPv4 CIDR", strAt(s, "CidrBlock")},
		{"Available IPs", strAt(s, "AvailableIpAddressCount")},
		{"Availability zone", joinNonEmpty(strAt(s, "AvailabilityZone"), strAt(s, "AvailabilityZoneId"))},
		{"Default for AZ", strAt(s, "DefaultForAz")},
		{"Auto-assign public IPv4", strAt(s, "MapPublicIpOnLaunch")},
		{"Auto-assign IPv6", strAt(s, "AssignIpv6AddressOnCreation")},
		{"Owner ID", strAt(s, "OwnerId")},
		{"ARN", strAt(s, "SubnetArn")},
	})
	writeIPv6Cidrs(p, at(s, "Ipv6CidrBlockAssociationSet"))
	writeTags(p, at(s, "Tags"))
	return true
}

// ec2Instances renders a DescribeInstancesOutput:
// {"Reservations": [{"Instances": [...]}]}.
func ec2Instances(p *page, doc any) bool {
	var instances []any
	for _, r := range arr(at(doc, "Reservations")) {
		instances = append(instances, arr(at(r, "Instances"))...)
	}
	if len(instances) == 0 {
		return false
	}
	for i, in := range instances {
		if obj(in) == nil {
			return false
		}
		if i > 0 {
			p.gap()
			p.line(0, strings.Repeat("═", 40))
		}
		ec2Instance(p, in)
	}
	return true
}

func ec2Instance(p *page, in any) {
	p.heading(0, "EC2 INSTANCE")
	p.fields(0, []field{
		{"Instance ID", strAt(in, "InstanceId")},
		{"Name", nameTag(at(in, "Tags"))},
		{"State", strAt(in, "State", "Name")},
		{"State reason", strAt(in, "StateTransitionReason")},
		{"Instance type", strAt(in, "InstanceType")},
		{"Launch time", strAt(in, "LaunchTime")},
		{"Availability zone", strAt(in, "Placement", "AvailabilityZone")},
		{"Private IPv4", strAt(in, "PrivateIpAddress")},
		{"Public IPv4", strAt(in, "PublicIpAddress")},
		{"Private DNS", strAt(in, "PrivateDnsName")},
		{"Public DNS", strAt(in, "PublicDnsName")},
		{"VPC ID", strAt(in, "VpcId")},
		{"Subnet ID", strAt(in, "SubnetId")},
		{"AMI ID", strAt(in, "ImageId")},
		{"Platform", firstNonEmpty(strAt(in, "PlatformDetails"), strAt(in, "Platform"))},
		{"Architecture", strAt(in, "Architecture")},
		{"Key pair", strAt(in, "KeyName")},
		{"IAM profile", strAt(in, "IamInstanceProfile", "Arn")},
		{"Monitoring", strAt(in, "Monitoring", "State")},
		{"Root device", joinNonEmpty(strAt(in, "RootDeviceName"), strAt(in, "RootDeviceType"))},
	})

	var sgs [][]string
	for _, g := range arr(at(in, "SecurityGroups")) {
		sgs = append(sgs, []string{strAt(g, "GroupId"), strAt(g, "GroupName")})
	}
	p.heading(0, fmt.Sprintf("SECURITY GROUPS (%d)", len(sgs)))
	p.table(0, []string{"Group ID", "Group name"}, sgs)

	if nis := arr(at(in, "NetworkInterfaces")); len(nis) > 0 {
		var rows [][]string
		for _, ni := range nis {
			var groups []string
			for _, g := range arr(at(ni, "Groups")) {
				groups = append(groups, firstNonEmpty(strAt(g, "GroupName"), strAt(g, "GroupId")))
			}
			rows = append(rows, []string{
				strAt(ni, "NetworkInterfaceId"),
				strAt(ni, "SubnetId"),
				strAt(ni, "PrivateIpAddress"),
				strAt(ni, "Association", "PublicIp"),
				strings.Join(groups, ", "),
				strAt(ni, "Status"),
			})
		}
		p.heading(0, fmt.Sprintf("NETWORK INTERFACES (%d)", len(rows)))
		p.table(0, []string{"Interface ID", "Subnet", "Private IP", "Public IP", "Security groups", "Status"}, rows)
	}

	if bds := arr(at(in, "BlockDeviceMappings")); len(bds) > 0 {
		var rows [][]string
		for _, bd := range bds {
			rows = append(rows, []string{
				strAt(bd, "DeviceName"),
				strAt(bd, "Ebs", "VolumeId"),
				strAt(bd, "Ebs", "Status"),
				strAt(bd, "Ebs", "DeleteOnTermination"),
				strAt(bd, "Ebs", "AttachTime"),
			})
		}
		p.heading(0, fmt.Sprintf("BLOCK DEVICES (%d)", len(rows)))
		p.table(0, []string{"Device", "Volume ID", "Status", "Delete on termination", "Attach time"}, rows)
	}

	writeTags(p, at(in, "Tags"))
}

func writeIPv6Cidrs(p *page, set any) {
	var rows [][]string
	for _, c := range arr(set) {
		rows = append(rows, []string{strAt(c, "Ipv6CidrBlock"), strAt(c, "Ipv6CidrBlockState", "State"), strAt(c, "AssociationId")})
	}
	if len(rows) == 0 {
		return
	}
	p.heading(0, fmt.Sprintf("IPV6 CIDR BLOCKS (%d)", len(rows)))
	p.table(0, []string{"CIDR", "State", "Association ID"}, rows)
}

// writeTags writes the TAGS table; "(none)" when the resource has no tags.
func writeTags(p *page, tags any) {
	var rows [][]string
	for _, t := range arr(tags) {
		if obj(t) != nil {
			rows = append(rows, []string{strAt(t, "Key"), strAt(t, "Value")})
		}
	}
	p.tags(0, fmt.Sprintf("TAGS (%d)", len(rows)), rows)
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

// joinNonEmpty joins the non-empty values: "a (b)", "a" or "b".
func joinNonEmpty(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	return a + " (" + b + ")"
}
