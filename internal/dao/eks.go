package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// EKS lists and describes EKS clusters.
type EKS struct {
	Accessor
	ctx context.Context
}

func (e *EKS) Init(ctx context.Context) {
	e.ctx = ctx
}

func (e *EKS) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	clusters, err := aws.GetEKSClusters(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(clusters))
	for i, c := range clusters {
		objs[i] = c
	}
	return objs, nil
}

func (e *EKS) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the cluster name.
func (e *EKS) Describe(name string) (string, error) {
	if e.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := e.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetEKSClusterDescription(cfg, name)
}

// EKSNodegroup lists and describes EKS managed node groups.
type EKSNodegroup struct {
	Accessor
	ctx context.Context
}

func (e *EKSNodegroup) Init(ctx context.Context) {
	e.ctx = ctx
}

// List lists the node groups of every cluster in the region, or only those
// of one cluster when the context holds an internal.EKSNodegroupCluster (set
// by the EKS view's node group drill-down).
func (e *EKSNodegroup) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	cluster, _ := ctx.Value(internal.EKSNodegroupCluster).(string)
	ngs, err := aws.GetEKSNodegroups(cfg, cluster)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(ngs))
	for i, n := range ngs {
		objs[i] = n
	}
	return objs, nil
}

func (e *EKSNodegroup) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the node group with the given
// aws.EKSNodegroupKey ("<cluster>/<node group>").
func (e *EKSNodegroup) Describe(key string) (string, error) {
	if e.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := e.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetEKSNodegroupDescription(cfg, key)
}
