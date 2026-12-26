package dao

import (
	"context"
	"fmt"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

type IamGroupUser struct {
	Accessor
	ctx context.Context
}

func (igu *IamGroupUser) Init(ctx context.Context) {
	igu.ctx = ctx
}

func (igu *IamGroupUser) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	gp := fmt.Sprintf("%v", ctx.Value(internal.GroupName))
	groupUsers, err := aws.GetGroupUsers(cfg, gp)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(groupUsers))
	for i, obj := range groupUsers {
		objs[i] = obj
	}
	return objs, nil
}

func (iamu *IamGroupUser) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}
