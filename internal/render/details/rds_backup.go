package details

import (
	"strings"

	"github.com/one2nc/cloudlens/internal/aws"
)

// rdsBackup renders an RDS backup describe document: the JSON of an
// aws-sdk-go-v2 types.DBSnapshot or types.DBClusterSnapshot
// (internal/aws/rds_backup.go).
func rdsBackup(p *page, doc any) bool {
	d := obj(doc)
	if d == nil {
		return false
	}
	cluster := strAt(d, "DBClusterSnapshotIdentifier") != ""
	if !cluster && strAt(d, "DBSnapshotIdentifier") == "" {
		return false
	}
	engine := strAt(d, "Engine")
	clusterStorage := aws.UsesClusterStorage(engine)

	title, ff := "DB SNAPSHOT", []field{
		{"Identifier", strAt(d, "DBSnapshotIdentifier")},
		{"Type", strAt(d, "SnapshotType")},
		{"Status", rdsSnapshotStatus(strAt(d, "Status"), strAt(d, "PercentProgress"))},
		{"DB instance", strAt(d, "DBInstanceIdentifier")},
	}
	if cluster {
		title, ff = "DB CLUSTER SNAPSHOT", []field{
			{"Identifier", strAt(d, "DBClusterSnapshotIdentifier")},
			{"Type", strAt(d, "SnapshotType")},
			{"Status", rdsSnapshotStatus(strAt(d, "Status"), strAt(d, "PercentProgress"))},
			{"DB cluster", strAt(d, "DBClusterIdentifier")},
		}
	}
	created := strAt(d, "SnapshotCreateTime")
	original := strAt(d, "OriginalSnapshotCreateTime")
	if original == created {
		original = ""
	}
	ff = append(ff,
		field{"Engine", strings.TrimSpace(engine + " " + strAt(d, "EngineVersion"))},
		field{"Engine mode", strAt(d, "EngineMode")},
		field{"Created", created},
		field{"Database time", strAt(d, "SnapshotDatabaseTime")},
		field{"Originally created", original},
		field{"Copied from", firstNonEmpty(strAt(d, "SourceDBSnapshotIdentifier"), strAt(d, "SourceDBClusterSnapshotArn"))},
		field{"Source region", strAt(d, "SourceRegion")},
		field{"ARN", firstNonEmpty(strAt(d, "DBSnapshotArn"), strAt(d, "DBClusterSnapshotArn"))},
		field{"Resource ID", firstNonEmpty(strAt(d, "DbiResourceId"), strAt(d, "DbClusterResourceId"))},
	)
	p.heading(0, title)
	p.fields(0, ff)

	var storage []field
	if !clusterStorage {
		storage = append(storage, field{"Size", gib(strAt(d, "AllocatedStorage"))})
	}
	storage = append(storage, field{"Type", strAt(d, "StorageType")})
	if !clusterStorage {
		storage = append(storage,
			field{"IOPS", nonZero(strAt(d, "Iops"))},
			field{"Throughput", mibps(strAt(d, "StorageThroughput"))},
		)
	}
	storage = append(storage, field{"Encrypted", rdsEncryption(firstNonEmpty(strAt(d, "Encrypted"), strAt(d, "StorageEncrypted")), strAt(d, "KmsKeyId"))})
	noteSection(p, "STORAGE", clusterStorage, "The snapshot holds the DB cluster volume.", storage)

	section(p, "SOURCE DATABASE", []field{
		{"VPC", strAt(d, "VpcId")},
		{"Availability zone", firstNonEmpty(strAt(d, "AvailabilityZone"), strings.Join(strs(at(d, "AvailabilityZones")), ", "))},
		{"Port", nonZero(strAt(d, "Port"))},
		{"Master username", strAt(d, "MasterUsername")},
		{"License model", strAt(d, "LicenseModel")},
		{"IAM DB authentication", yesNo(strAt(d, "IAMDatabaseAuthenticationEnabled"))},
		{"Option group", strAt(d, "OptionGroupName")},
		{"Time zone", strAt(d, "Timezone")},
		{"Backup retention", rdsRetention(strAt(d, "BackupRetentionPeriod"))},
		{"Backup window", strAt(d, "PreferredBackupWindow")},
		{"Instance created", strAt(d, "InstanceCreateTime")},
		{"Cluster created", strAt(d, "ClusterCreateTime")},
	})

	writeTags(p, at(d, "TagList"))
	return true
}

// rdsSnapshotStatus adds the progress of a snapshot that is being made:
// "creating (45%)". A finished snapshot reports 100, a new one 0.
func rdsSnapshotStatus(status, progress string) string {
	if progress == "0" || progress == "100" {
		return status
	}
	return rdsStatus(status, progress)
}
