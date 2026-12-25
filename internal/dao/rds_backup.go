package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// RDSBackup lists and describes RDS backups: DB snapshots and DB cluster
// snapshots.
type RDSBackup struct {
	Accessor
	ctx context.Context
}

func (r *RDSBackup) Init(ctx context.Context) {
	r.ctx = ctx
}

// List lists every backup of the region, or only those of one DB instance
// when the context holds an aws.RDSBackupSource (set by the RDS view's
// backups drill-down).
func (r *RDSBackup) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	src, _ := ctx.Value(internal.RDSBackupSource).(aws.RDSBackupSource)
	backups, err := aws.GetRDSBackups(cfg, src)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(backups))
	for i, b := range backups {
		objs[i] = b
	}
	return objs, nil
}

func (r *RDSBackup) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the backup with the given
// aws.RDSBackupKey.
func (r *RDSBackup) Describe(key string) (string, error) {
	if r.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := r.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetRDSBackupDescription(cfg, key)
}
