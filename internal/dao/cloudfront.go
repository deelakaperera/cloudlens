package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// CloudFront lists and describes CloudFront distributions. CloudFront is
// global: every region lists the same distributions.
type CloudFront struct {
	Accessor
	ctx context.Context
}

func (c *CloudFront) Init(ctx context.Context) {
	c.ctx = ctx
}

func (c *CloudFront) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	dists, err := aws.GetCloudFrontDistributions(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(dists))
	for i, d := range dists {
		objs[i] = d
	}
	return objs, nil
}

func (c *CloudFront) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the distribution with ID id.
func (c *CloudFront) Describe(id string) (string, error) {
	if c.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := c.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetCloudFrontDistributionDescription(cfg, id)
}
