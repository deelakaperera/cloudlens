package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

type IamRole struct {
	Accessor
	ctx context.Context
}

func (iamu *IamRole) Init(ctx context.Context) {
	iamu.ctx = ctx
}

func (iamu *IamRole) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	usr, err := aws.GetIamRoles(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(usr))
	for i, obj := range usr {
		objs[i] = obj
	}
	return objs, nil
}

func (iamu *IamRole) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the metadata of the role name.
func (iamu *IamRole) Describe(name string) (string, error) {
	return describeIAM(iamu.ctx, name, aws.GetIAMRoleDescription)
}

// IamRolePermissions describes what a role allows. It lists roles, as IamRole.
type IamRolePermissions struct {
	IamRole
}

// Describe returns the describe document of the policies of the role name.
func (irp *IamRolePermissions) Describe(name string) (string, error) {
	return describeIAM(irp.ctx, name, aws.GetIAMRolePermissions)
}

// describeIAM calls describe with the AWS session of ctx, which is nil before
// the DAO's Init.
func describeIAM(ctx context.Context, path string, describe func(awsV2.Config, string) (string, error)) (string, error) {
	if ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return describe(cfg, path)
}
