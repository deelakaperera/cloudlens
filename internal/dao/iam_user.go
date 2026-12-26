package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

type IAMU struct {
	Accessor
	ctx context.Context
}

func (iamu *IAMU) Init(ctx context.Context) {
	iamu.ctx = ctx
}

func (iamu *IAMU) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	usr, err := aws.GetUsers(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(usr))
	for i, obj := range usr {
		objs[i] = obj
	}
	return objs, nil
}

func (iamu *IAMU) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}
