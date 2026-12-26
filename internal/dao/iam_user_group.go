package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

type IAMUG struct {
	Accessor
	ctx context.Context
}

func (iamug *IAMUG) Init(ctx context.Context) {
	iamug.ctx = ctx
}

func (iamug *IAMUG) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	usrGroup, err := aws.GetUserGroups(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(usrGroup))
	for i, obj := range usrGroup {
		objs[i] = obj
	}
	return objs, nil
}

func (iamug *IAMUG) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the group name.
func (iamug *IAMUG) Describe(name string) (string, error) {
	if iamug.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := iamug.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetIAMGroupDescription(cfg, name)
}
