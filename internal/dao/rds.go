package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// RDS lists and describes RDS DB instances.
type RDS struct {
	Accessor
	ctx context.Context
}

func (r *RDS) Init(ctx context.Context) {
	r.ctx = ctx
}

func (r *RDS) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	instances, err := aws.GetRDSInstances(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(instances))
	for i, in := range instances {
		objs[i] = in
	}
	return objs, nil
}

func (r *RDS) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the DB instance instanceId.
func (r *RDS) Describe(instanceId string) (string, error) {
	if r.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := r.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetRDSInstanceDescription(cfg, instanceId)
}
