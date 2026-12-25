package details

import (
	"fmt"
	"strings"
)

// eksCluster renders an EKS cluster describe document: the JSON of an
// aws-sdk-go-v2 eks types.Cluster (internal/aws/eks.go).
func eksCluster(p *page, doc any) bool {
	c := obj(doc)
	if c == nil || strAt(c, "Name") == "" {
		return false
	}
	// Every marshalled types.Cluster has this key, null or not.
	if _, ok := c.vals["ResourcesVpcConfig"]; !ok {
		return false
	}

	p.heading(0, "CLUSTER")
	p.fields(0, []field{
		{"Name", strAt(c, "Name")},
		{"Status", strAt(c, "Status")},
		{"Kubernetes version", strAt(c, "Version")},
		{"Platform version", strAt(c, "PlatformVersion")},
		{"Support type", strAt(c, "UpgradePolicy", "SupportType")},
		{"Created", strAt(c, "CreatedAt")},
		{"Deletion protection", yesNo(strAt(c, "DeletionProtection"))},
		{"Cluster role", strAt(c, "RoleArn")},
		{"ARN", strAt(c, "Arn")},
		{"ID", strAt(c, "Id")},
	})

	vpc := at(c, "ResourcesVpcConfig")
	section(p, "API SERVER ENDPOINT", []field{
		{"Endpoint", strAt(c, "Endpoint")},
		{"Public access", eksPublicAccess(vpc)},
		{"Private access", yesNo(strAt(vpc, "EndpointPrivateAccess"))},
		{"OIDC issuer", strAt(c, "Identity", "Oidc", "Issuer")},
		{"Authentication mode", strAt(c, "AccessConfig", "AuthenticationMode")},
	})

	section(p, "NETWORKING", []field{
		{"VPC", strAt(vpc, "VpcId")},
		{"Subnets", strings.Join(strs(at(vpc, "SubnetIds")), "\n")},
		{"Security groups", strings.Join(strs(at(vpc, "SecurityGroupIds")), "\n")},
		{"Cluster security group", strAt(vpc, "ClusterSecurityGroupId")},
		{"IP family", strAt(c, "KubernetesNetworkConfig", "IpFamily")},
		{"Service IPv4 CIDR", strAt(c, "KubernetesNetworkConfig", "ServiceIpv4Cidr")},
		{"Service IPv6 CIDR", strAt(c, "KubernetesNetworkConfig", "ServiceIpv6Cidr")},
	})

	on, off := eksLogTypes(at(c, "Logging", "ClusterLogging"))
	p.heading(0, "CONTROL PLANE LOGGING")
	switch {
	case len(on) == 0 && len(off) == 0:
		p.line(0, "(not reported)")
	default:
		enabled := strings.Join(on, ", ")
		if enabled == "" {
			enabled = "none"
		}
		p.fields(0, []field{
			{"Enabled", enabled},
			{"Disabled", strings.Join(off, ", ")},
		})
	}

	var keys []string
	for _, e := range arr(at(c, "EncryptionConfig")) {
		if k := strAt(e, "Provider", "KeyArn"); k != "" {
			res := strings.Join(strs(at(e, "Resources")), ", ")
			keys = append(keys, joinNonEmpty(k, res))
		}
	}
	section(p, "ENCRYPTION", []field{{"KMS key", strings.Join(keys, "\n")}})

	if strAt(c, "ComputeConfig", "Enabled") == "true" {
		section(p, "EKS AUTO MODE", []field{
			{"Node pools", strings.Join(strs(at(c, "ComputeConfig", "NodePools")), ", ")},
			{"Node role", strAt(c, "ComputeConfig", "NodeRoleArn")},
		})
	}

	writeEKSIssues(p, at(c, "Health", "Issues"), false)
	writeMapTags(p, at(c, "Tags"))
	return true
}

// eksPublicAccess is "yes (CIDRs)" for a public endpoint; 0.0.0.0/0 means
// open to the internet.
func eksPublicAccess(vpc any) string {
	public := yesNo(strAt(vpc, "EndpointPublicAccess"))
	if public != "yes" {
		return public
	}
	if cidrs := strs(at(vpc, "PublicAccessCidrs")); len(cidrs) > 0 {
		return "yes (" + strings.Join(cidrs, ", ") + ")"
	}
	return public
}

// eksLogTypes splits the control plane log types into enabled and disabled.
func eksLogTypes(setups any) (on, off []string) {
	for _, s := range arr(setups) {
		types := strs(at(s, "Types"))
		if strAt(s, "Enabled") == "true" {
			on = append(on, types...)
		} else {
			off = append(off, types...)
		}
	}
	return on, off
}

// eksNodegroup renders an EKS node group describe document: the JSON of an
// aws-sdk-go-v2 eks types.Nodegroup (internal/aws/eks.go).
func eksNodegroup(p *page, doc any) bool {
	n := obj(doc)
	if n == nil || strAt(n, "NodegroupName") == "" {
		return false
	}

	p.heading(0, "NODE GROUP")
	p.fields(0, []field{
		{"Name", strAt(n, "NodegroupName")},
		{"Cluster", strAt(n, "ClusterName")},
		{"Status", strAt(n, "Status")},
		{"Capacity type", strAt(n, "CapacityType")},
		{"Instance types", strings.Join(strs(at(n, "InstanceTypes")), ", ")},
		{"AMI type", strAt(n, "AmiType")},
		{"Disk size", gib(strAt(n, "DiskSize"))},
		{"Kubernetes version", strAt(n, "Version")},
		{"Release version", strAt(n, "ReleaseVersion")},
		{"Created", strAt(n, "CreatedAt")},
		{"Modified", strAt(n, "ModifiedAt")},
		{"ARN", strAt(n, "NodegroupArn")},
	})

	sc := at(n, "ScalingConfig")
	uc := at(n, "UpdateConfig")
	section(p, "SCALING", []field{
		{"Desired size", strAt(sc, "DesiredSize")},
		{"Minimum size", strAt(sc, "MinSize")},
		{"Maximum size", strAt(sc, "MaxSize")},
		{"Max unavailable", eksMaxUnavailable(uc)},
		{"Update strategy", strAt(uc, "UpdateStrategy")},
		{"Node auto repair", eksAutoRepair(at(n, "NodeRepairConfig"))},
	})

	var lt string
	if l := at(n, "LaunchTemplate"); obj(l) != nil {
		lt = joinNonEmpty(firstNonEmpty(strAt(l, "Name"), strAt(l, "Id")), prefixed("version ", strAt(l, "Version")))
		if name, id := strAt(l, "Name"), strAt(l, "Id"); name != "" && id != "" {
			lt += "\n" + id
		}
	}
	var asgs []string
	for _, g := range arr(at(n, "Resources", "AutoScalingGroups")) {
		if s := strAt(g, "Name"); s != "" {
			asgs = append(asgs, s)
		}
	}
	section(p, "NODES", []field{
		{"Node role", strAt(n, "NodeRole")},
		{"Launch template", lt},
		{"Auto Scaling groups", strings.Join(asgs, "\n")},
		{"Subnets", strings.Join(strs(at(n, "Subnets")), "\n")},
	})

	ra := at(n, "RemoteAccess")
	section(p, "REMOTE ACCESS", []field{
		{"SSH key pair", strAt(ra, "Ec2SshKey")},
		{"Source security groups", strings.Join(strs(at(ra, "SourceSecurityGroups")), "\n")},
		{"Remote access security group", strAt(n, "Resources", "RemoteAccessSecurityGroup")},
	})

	writeMapTable(p, "KUBERNETES LABELS", at(n, "Labels"))

	var taints [][]string
	for _, t := range arr(at(n, "Taints")) {
		if obj(t) != nil {
			taints = append(taints, []string{strAt(t, "Key"), strAt(t, "Value"), strAt(t, "Effect")})
		}
	}
	p.heading(0, fmt.Sprintf("KUBERNETES TAINTS (%d)", len(taints)))
	p.table(0, []string{"Key", "Value", "Effect"}, taints)

	writeEKSIssues(p, at(n, "Health", "Issues"), true)
	writeMapTags(p, at(n, "Tags"))
	return true
}

func eksMaxUnavailable(uc any) string {
	if v := strAt(uc, "MaxUnavailable"); v != "" {
		return v + " nodes"
	}
	if v := strAt(uc, "MaxUnavailablePercentage"); v != "" {
		return v + "%"
	}
	return ""
}

func eksAutoRepair(rc any) string {
	if obj(rc) == nil {
		return ""
	}
	return yesNo(strAt(rc, "Enabled"))
}

// writeEKSIssues writes the HEALTH ISSUES table. A node group always gets the
// section ("(none)" when healthy); a cluster only when it has issues.
func writeEKSIssues(p *page, issues any, always bool) {
	var rows [][]string
	for _, i := range arr(issues) {
		if obj(i) != nil {
			rows = append(rows, []string{strAt(i, "Code"), strAt(i, "Message"), strings.Join(strs(at(i, "ResourceIds")), ", ")})
		}
	}
	if len(rows) == 0 && !always {
		return
	}
	p.heading(0, fmt.Sprintf("HEALTH ISSUES (%d)", len(rows)))
	p.table(0, []string{"Code", "Message", "Resources"}, rows)
}

// writeMapTable writes a Key/Value table of a string map ({"key": "value"}),
// sorted by key.
func writeMapTable(p *page, title string, m any) {
	var rows [][]string
	if o := obj(m); o != nil {
		for _, k := range o.keys {
			rows = append(rows, []string{k, str(o.get(k))})
		}
	}
	p.tags(0, fmt.Sprintf("%s (%d)", title, len(rows)), rows)
}
