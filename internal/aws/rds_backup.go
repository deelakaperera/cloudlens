package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/rs/zerolog/log"
)

// Kinds of RDS backups: a DB snapshot is the backup of one DB instance, a DB
// cluster snapshot the backup of a DB cluster (Aurora, DocumentDB, Neptune,
// Multi-AZ DB clusters).
const (
	RDSBackupKindInstance = "instance"
	RDSBackupKindCluster  = "cluster"
)

// Prefixes of RDSBackupKey: the ARN resource types of the two kinds.
const (
	rdsSnapshotKeyPrefix        = "snapshot/"
	rdsClusterSnapshotKeyPrefix = "cluster-snapshot/"
)

// rdsSnapshotTypeAWSBackup is the SnapshotType of DB snapshots that AWS Backup
// manages. DescribeDBSnapshots leaves them out unless asked for this type.
const rdsSnapshotTypeAWSBackup = "awsbackup"

// RDSBackupResp is one row of the RDS backup list: a DB snapshot or a DB
// cluster snapshot.
type RDSBackupResp struct {
	// Kind is RDSBackupKindInstance or RDSBackupKindCluster.
	Kind       string
	SnapshotId string
	// SourceId is the DB instance (Kind instance) or DB cluster (Kind
	// cluster) the snapshot was taken of.
	SourceId string
	// Type is the SnapshotType: manual, automated, awsbackup, ...
	Type          string
	Engine        string
	EngineVersion string
	Status        string
	// Progress is the PercentProgress of the snapshot.
	Progress int32
	// AllocatedStorage is in GiB. Aurora, DocumentDB and Neptune report a
	// placeholder (see UsesClusterStorage).
	AllocatedStorage int32
	Encrypted        bool
	Created          string
	Arn              string
}

// Key is the row key of the backup: RDSBackupKey(b.Kind, b.SnapshotId).
func (b RDSBackupResp) Key() string {
	return RDSBackupKey(b.Kind, b.SnapshotId)
}

// RDSBackupKey identifies a backup across both kinds: "snapshot/<id>" for a
// DB snapshot, "cluster-snapshot/<id>" for a DB cluster snapshot. The two
// kinds have separate identifier namespaces, so the identifier alone is not
// unique. GetRDSBackupDescription takes this key.
func RDSBackupKey(kind, snapshotId string) string {
	if kind == RDSBackupKindCluster {
		return rdsClusterSnapshotKeyPrefix + snapshotId
	}
	return rdsSnapshotKeyPrefix + snapshotId
}

// RDSBackupSource selects the backups of one DB instance. The zero value
// selects every backup of the region.
type RDSBackupSource struct {
	InstanceId string
	// ClusterId is the DB cluster of the instance, if any. Its backups are DB
	// cluster snapshots.
	ClusterId string
	// Engine is the engine of the instance. Instances of engines that keep
	// their storage in the cluster (UsesClusterStorage) have no DB snapshots.
	Engine string
}

// IsZero tells whether s selects every backup of the region.
func (s RDSBackupSource) IsZero() bool {
	return s == RDSBackupSource{}
}

func (s RDSBackupSource) wantsInstanceSnapshots() bool {
	return s.IsZero() || (s.InstanceId != "" && !UsesClusterStorage(s.Engine))
}

func (s RDSBackupSource) wantsClusterSnapshots() bool {
	return s.IsZero() || s.ClusterId != ""
}

// GetRDSBackups lists RDS backups: DB snapshots (automated, manual and those
// of AWS Backup) and DB cluster snapshots (automated and manual). The zero
// source lists every backup of the region. For a DB instance, it lists the DB
// snapshots of the instance unless its engine keeps the storage in the
// cluster, and the DB cluster snapshots of its cluster if it has one. Any
// failed page fails the whole list.
func GetRDSBackups(cfg awsV2.Config, src RDSBackupSource) ([]RDSBackupResp, error) {
	var out []RDSBackupResp
	seen := map[string]bool{}
	add := func(b RDSBackupResp) {
		if !seen[b.Key()] {
			seen[b.Key()] = true
			out = append(out, b)
		}
	}

	if src.wantsInstanceSnapshots() {
		instanceId := optString(src.InstanceId)
		// No SnapshotType returns the automated and manual snapshots; those of
		// AWS Backup need their own request.
		for _, typ := range []*string{nil, awsV2.String(rdsSnapshotTypeAWSBackup)} {
			snaps, err := describeDBSnapshots(cfg, &rds.DescribeDBSnapshotsInput{DBInstanceIdentifier: instanceId, SnapshotType: typ})
			if err != nil {
				log.Info().Msg(fmt.Sprintf("Error listing RDS DB snapshots: %v", err))
				return nil, err
			}
			for _, s := range snaps {
				add(rdsSnapshotRow(s))
			}
		}
	}
	if src.wantsClusterSnapshots() {
		snaps, err := describeDBClusterSnapshots(cfg, &rds.DescribeDBClusterSnapshotsInput{DBClusterIdentifier: optString(src.ClusterId)})
		if err != nil {
			log.Info().Msg(fmt.Sprintf("Error listing RDS DB cluster snapshots: %v", err))
			return nil, err
		}
		for _, s := range snaps {
			add(rdsClusterSnapshotRow(s))
		}
	}
	if out == nil {
		out = []RDSBackupResp{}
	}
	return out, nil
}

// GetRDSBackupDescription returns the JSON describe document of the backup
// with the given RDSBackupKey: its types.DBSnapshot or types.DBClusterSnapshot.
func GetRDSBackupDescription(cfg awsV2.Config, key string) (string, error) {
	var (
		doc any
		err error
	)
	switch {
	case strings.HasPrefix(key, rdsClusterSnapshotKeyPrefix):
		id := strings.TrimPrefix(key, rdsClusterSnapshotKeyPrefix)
		var snaps []types.DBClusterSnapshot
		snaps, err = describeDBClusterSnapshots(cfg, &rds.DescribeDBClusterSnapshotsInput{
			DBClusterSnapshotIdentifier: awsV2.String(id),
			SnapshotType:                rdsSnapshotTypeOf(id, true),
		})
		if err == nil && len(snaps) == 0 {
			err = fmt.Errorf("DB cluster snapshot %s not found", id)
		}
		if err == nil {
			doc = snaps[0]
		}
	case strings.HasPrefix(key, rdsSnapshotKeyPrefix):
		id := strings.TrimPrefix(key, rdsSnapshotKeyPrefix)
		var snaps []types.DBSnapshot
		snaps, err = describeDBSnapshots(cfg, &rds.DescribeDBSnapshotsInput{
			DBSnapshotIdentifier: awsV2.String(id),
			SnapshotType:         rdsSnapshotTypeOf(id, false),
		})
		if err == nil && len(snaps) == 0 {
			err = fmt.Errorf("DB snapshot %s not found", id)
		}
		if err == nil {
			doc = snaps[0]
		}
	default:
		err = fmt.Errorf("not an RDS backup: %q", key)
	}
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing RDS backup %s: %v", key, err))
		return "", err
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// rdsSnapshotTypeOf is the SnapshotType to describe a snapshot by identifier
// with. The API wants the type of an automated snapshot; RDS names those
// "rds:<db>-<time>", and AWS Backup names its snapshots "awsbackup:<job>". A
// manual snapshot identifier cannot contain a colon. DescribeDBClusterSnapshots
// has no awsbackup type ("does not apply to Aurora"), so an AWS Backup cluster
// snapshot is described without a type.
func rdsSnapshotTypeOf(id string, cluster bool) *string {
	switch {
	case strings.HasPrefix(id, "rds:"):
		return awsV2.String("automated")
	case !cluster && strings.HasPrefix(id, rdsSnapshotTypeAWSBackup+":"):
		return awsV2.String(rdsSnapshotTypeAWSBackup)
	}
	return nil
}

// describeDBSnapshots reads every DescribeDBSnapshots page of in.
func describeDBSnapshots(cfg awsV2.Config, in *rds.DescribeDBSnapshotsInput) ([]types.DBSnapshot, error) {
	in.MaxRecords = awsV2.Int32(rdsPageSize)
	p := rds.NewDescribeDBSnapshotsPaginator(rds.NewFromConfig(cfg), in)
	var all []types.DBSnapshot
	for p.HasMorePages() {
		page, err := p.NextPage(context.Background())
		if err != nil {
			return nil, err
		}
		all = append(all, page.DBSnapshots...)
	}
	return all, nil
}

// describeDBClusterSnapshots reads every DescribeDBClusterSnapshots page of in.
func describeDBClusterSnapshots(cfg awsV2.Config, in *rds.DescribeDBClusterSnapshotsInput) ([]types.DBClusterSnapshot, error) {
	in.MaxRecords = awsV2.Int32(rdsPageSize)
	p := rds.NewDescribeDBClusterSnapshotsPaginator(rds.NewFromConfig(cfg), in)
	var all []types.DBClusterSnapshot
	for p.HasMorePages() {
		page, err := p.NextPage(context.Background())
		if err != nil {
			return nil, err
		}
		all = append(all, page.DBClusterSnapshots...)
	}
	return all, nil
}

func rdsSnapshotRow(s types.DBSnapshot) RDSBackupResp {
	return RDSBackupResp{
		Kind:             RDSBackupKindInstance,
		SnapshotId:       awsV2.ToString(s.DBSnapshotIdentifier),
		SourceId:         awsV2.ToString(s.DBInstanceIdentifier),
		Type:             awsV2.ToString(s.SnapshotType),
		Engine:           awsV2.ToString(s.Engine),
		EngineVersion:    awsV2.ToString(s.EngineVersion),
		Status:           awsV2.ToString(s.Status),
		Progress:         awsV2.ToInt32(s.PercentProgress),
		AllocatedStorage: awsV2.ToInt32(s.AllocatedStorage),
		Encrypted:        awsV2.ToBool(s.Encrypted),
		Created:          rdsTime(s.SnapshotCreateTime),
		Arn:              awsV2.ToString(s.DBSnapshotArn),
	}
}

func rdsClusterSnapshotRow(s types.DBClusterSnapshot) RDSBackupResp {
	return RDSBackupResp{
		Kind:             RDSBackupKindCluster,
		SnapshotId:       awsV2.ToString(s.DBClusterSnapshotIdentifier),
		SourceId:         awsV2.ToString(s.DBClusterIdentifier),
		Type:             awsV2.ToString(s.SnapshotType),
		Engine:           awsV2.ToString(s.Engine),
		EngineVersion:    awsV2.ToString(s.EngineVersion),
		Status:           awsV2.ToString(s.Status),
		Progress:         awsV2.ToInt32(s.PercentProgress),
		AllocatedStorage: awsV2.ToInt32(s.AllocatedStorage),
		Encrypted:        awsV2.ToBool(s.StorageEncrypted),
		Created:          rdsTime(s.SnapshotCreateTime),
		Arn:              awsV2.ToString(s.DBClusterSnapshotArn),
	}
}

// optString is nil for "": an empty identifier means "no filter".
func optString(s string) *string {
	if s == "" {
		return nil
	}
	return awsV2.String(s)
}
