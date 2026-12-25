package details

import (
	"fmt"
	"strings"

	"github.com/one2nc/cloudlens/internal/aws"
)

// rdsInstance renders an RDS DB instance describe document: the JSON of an
// aws-sdk-go-v2 types.DBInstance (internal/aws/rds.go).
func rdsInstance(p *page, doc any) bool {
	d := obj(doc)
	if d == nil || strAt(d, "DBInstanceIdentifier") == "" {
		return false
	}
	engine := strAt(d, "Engine")
	clusterStorage := aws.UsesClusterStorage(engine)
	pend := at(d, "PendingModifiedValues")

	p.heading(0, "DB INSTANCE")
	p.fields(0, []field{
		{"Identifier", strAt(d, "DBInstanceIdentifier")},
		{"Status", rdsStatus(strAt(d, "DBInstanceStatus"), strAt(d, "PercentProgress"))},
		{"Engine", pending(strings.TrimSpace(engine+" "+strAt(d, "EngineVersion")), rdsPendingVersion(engine, strAt(pend, "EngineVersion")))},
		{"Class", pending(strAt(d, "DBInstanceClass"), strAt(pend, "DBInstanceClass"))},
		{"DB cluster", strAt(d, "DBClusterIdentifier")},
		{"Replica of", firstNonEmpty(strAt(d, "ReadReplicaSourceDBInstanceIdentifier"), strAt(d, "ReadReplicaSourceDBClusterIdentifier"))},
		{"Read replicas", strings.Join(append(strs(at(d, "ReadReplicaDBInstanceIdentifiers")), strs(at(d, "ReadReplicaDBClusterIdentifiers"))...), "\n")},
		{"DB name", strAt(d, "DBName")},
		{"Master username", strAt(d, "MasterUsername")},
		{"Master password", rdsMasterSecret(at(d, "MasterUserSecret"))},
		{"IAM DB authentication", yesNo(strAt(d, "IAMDatabaseAuthenticationEnabled"))},
		{"Deletion protection", yesNo(strAt(d, "DeletionProtection"))},
		{"License model", strAt(d, "LicenseModel")},
		{"Created", strAt(d, "InstanceCreateTime")},
		{"ARN", strAt(d, "DBInstanceArn")},
		{"Resource ID", strAt(d, "DbiResourceId")},
	})

	if infos := arr(at(d, "StatusInfos")); len(infos) > 0 {
		var rows [][]string
		for _, s := range infos {
			rows = append(rows, []string{strAt(s, "StatusType"), strAt(s, "Status"), yesNo(strAt(s, "Normal")), strAt(s, "Message")})
		}
		p.heading(0, fmt.Sprintf("STATUS INFO (%d)", len(rows)))
		p.table(0, []string{"Type", "Status", "Normal", "Message"}, rows)
	}

	section(p, "CONNECTIVITY", []field{
		{"Endpoint", rdsEndpoint(at(d, "Endpoint"))},
		{"Port", rdsPort(d)},
		{"Publicly accessible", yesNo(strAt(d, "PubliclyAccessible"))},
		{"VPC", strAt(d, "DBSubnetGroup", "VpcId")},
		{"Subnet group", strAt(d, "DBSubnetGroup", "DBSubnetGroupName")},
		{"Subnets", strings.Join(rdsSubnets(at(d, "DBSubnetGroup", "Subnets")), "\n")},
		{"Availability zone", strAt(d, "AvailabilityZone")},
		{"Secondary AZ", strAt(d, "SecondaryAvailabilityZone")},
		{"Multi-AZ", pending(yesNo(strAt(d, "MultiAZ")), yesNo(strAt(pend, "MultiAZ")))},
		{"Network type", strAt(d, "NetworkType")},
		{"CA certificate", strAt(d, "CACertificateIdentifier")},
	})

	var sgs [][]string
	for _, g := range arr(at(d, "VpcSecurityGroups")) {
		sgs = append(sgs, []string{strAt(g, "VpcSecurityGroupId"), strAt(g, "Status")})
	}
	p.heading(0, fmt.Sprintf("SECURITY GROUPS (%d)", len(sgs)))
	p.table(0, []string{"Group ID", "Status"}, sgs)

	ff := []field{
		{"Type", pending(strAt(d, "StorageType"), strAt(pend, "StorageType"))},
		{"Encrypted", rdsEncryption(strAt(d, "StorageEncrypted"), strAt(d, "KmsKeyId"))},
	}
	if !clusterStorage {
		ff = append(ff,
			field{"Allocated", pending(gib(strAt(d, "AllocatedStorage")), gib(strAt(pend, "AllocatedStorage")))},
			field{"Max allocated", gib(strAt(d, "MaxAllocatedStorage"))},
			field{"IOPS", pending(nonZero(strAt(d, "Iops")), nonZero(strAt(pend, "Iops")))},
			field{"Throughput", pending(mibps(strAt(d, "StorageThroughput")), mibps(strAt(pend, "StorageThroughput")))},
		)
	}
	noteSection(p, "STORAGE", clusterStorage, "The storage belongs to the DB cluster and grows automatically.", ff)

	noteSection(p, "BACKUP & MAINTENANCE", clusterStorage, "Backups of this instance are snapshots of its DB cluster.", []field{
		{"Backup retention", pending(rdsRetention(strAt(d, "BackupRetentionPeriod")), rdsRetention(strAt(pend, "BackupRetentionPeriod")))},
		{"Backup window", strAt(d, "PreferredBackupWindow")},
		{"Latest restorable", strAt(d, "LatestRestorableTime")},
		{"Copy tags to snapshots", yesNo(strAt(d, "CopyTagsToSnapshot"))},
		{"Maintenance window", strAt(d, "PreferredMaintenanceWindow")},
		{"Auto minor upgrade", yesNo(strAt(d, "AutoMinorVersionUpgrade"))},
	})

	section(p, "MONITORING", []field{
		{"Performance Insights", rdsPerformanceInsights(strAt(d, "PerformanceInsightsEnabled"), strAt(d, "PerformanceInsightsRetentionPeriod"))},
		{"Enhanced monitoring", rdsMonitoring(strAt(d, "MonitoringInterval"))},
		{"Log exports", strings.Join(strs(at(d, "EnabledCloudwatchLogsExports")), ", ")},
	})

	var groups []field
	for _, g := range arr(at(d, "DBParameterGroups")) {
		groups = append(groups, field{"Parameter group", joinStatus(strAt(g, "DBParameterGroupName"), strAt(g, "ParameterApplyStatus"))})
	}
	for _, g := range arr(at(d, "OptionGroupMemberships")) {
		groups = append(groups, field{"Option group", joinStatus(strAt(g, "OptionGroupName"), strAt(g, "Status"))})
	}
	section(p, "PARAMETER & OPTION GROUPS", groups)

	writeTags(p, at(d, "TagList"))
	return true
}

// noteSection is a section with a note line under its heading when withNote
// is set; it is written whenever there is a note or a non-empty field.
func noteSection(p *page, title string, withNote bool, note string, ff []field) {
	if !withNote {
		section(p, title, ff)
		return
	}
	p.heading(0, title)
	p.line(0, note)
	p.fields(0, ff)
}

// rdsStatus adds the progress of a long operation: "storage-optimization (45%)".
func rdsStatus(status, progress string) string {
	if progress == "" || status == "" {
		return status
	}
	return status + " (" + strings.TrimSuffix(progress, "%") + "%)"
}

// rdsPendingVersion names a pending engine version like the current one.
func rdsPendingVersion(engine, version string) string {
	if version == "" {
		return ""
	}
	return strings.TrimSpace(engine + " " + version)
}

// rdsEndpoint formats an Endpoint object as "address:port".
func rdsEndpoint(e any) string {
	addr := strAt(e, "Address")
	if addr == "" {
		return ""
	}
	if port := strAt(e, "Port"); port != "" {
		return addr + ":" + port
	}
	return addr
}

// rdsPort is the port when there is no endpoint yet to show it in. RDS
// reports DbInstancePort 0 for most instances: that is no port.
func rdsPort(d any) string {
	if rdsEndpoint(at(d, "Endpoint")) != "" {
		return ""
	}
	return nonZero(strAt(d, "DbInstancePort"))
}

func rdsSubnets(subnets any) []string {
	var out []string
	for _, s := range arr(subnets) {
		id := strAt(s, "SubnetIdentifier")
		if id == "" {
			continue
		}
		if az := strAt(s, "SubnetAvailabilityZone", "Name"); az != "" {
			id += " (" + az + ")"
		}
		out = append(out, id)
	}
	return out
}

// rdsMasterSecret says where the master password is when RDS manages it in
// Secrets Manager; the password itself is never in the describe output.
func rdsMasterSecret(s any) string {
	arn := strAt(s, "SecretArn")
	if arn == "" {
		return ""
	}
	return joinStatus("in Secrets Manager: "+arn, strAt(s, "SecretStatus"))
}

func rdsEncryption(encrypted, key string) string {
	switch {
	case encrypted != "true":
		return yesNo(encrypted)
	case key != "":
		return "yes, KMS key " + key
	default:
		return "yes"
	}
}

func rdsRetention(days string) string {
	switch days {
	case "":
		return ""
	case "0":
		return "0 days (automated backups off)"
	case "1":
		return "1 day"
	}
	return days + " days"
}

func rdsPerformanceInsights(enabled, days string) string {
	if enabled != "true" || days == "" {
		return yesNo(enabled)
	}
	return "on, " + days + " days retention"
}

func rdsMonitoring(interval string) string {
	switch interval {
	case "":
		return ""
	case "0":
		return "off"
	}
	return "every " + interval + " s"
}

// joinStatus appends a status: "default.mysql8.0 (in-sync)".
func joinStatus(name, status string) string {
	if name == "" || status == "" {
		return name
	}
	return name + " (" + status + ")"
}

// nonZero drops a "0" that stands for "not set": RDS reports
// StorageThroughput 0 for gp2 storage, for example.
func nonZero(v string) string {
	if v == "0" {
		return ""
	}
	return v
}

func gib(v string) string {
	if nonZero(v) == "" {
		return ""
	}
	return v + " GiB"
}

func mibps(v string) string {
	if nonZero(v) == "" {
		return ""
	}
	return v + " MiB/s"
}
