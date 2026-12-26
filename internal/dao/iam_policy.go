package dao

import (
	"context"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// IamPolicy lists the managed and inline policies of the account.
type IamPolicy struct {
	Accessor
	ctx context.Context
}

func (ip *IamPolicy) Init(ctx context.Context) {
	ip.ctx = ctx
}

func (ip *IamPolicy) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	policies, err := aws.GetIAMPolicies(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(policies))
	for i, p := range policies {
		objs[i] = p
	}
	return objs, nil
}

func (ip *IamPolicy) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the metadata of the policy id, an
// aws.IAMPolicyKey.
func (ip *IamPolicy) Describe(id string) (string, error) {
	return describeIAM(ip.ctx, id, aws.GetIAMPolicyDescription)
}

// IamPolicyDocument describes what a policy says. It lists policies, as
// IamPolicy.
type IamPolicyDocument struct {
	IamPolicy
}

// Describe returns the describe document of the policy document of the policy
// id, an aws.IAMPolicyKey.
func (ipd *IamPolicyDocument) Describe(id string) (string, error) {
	return describeIAM(ipd.ctx, id, aws.GetIAMPolicyDocument)
}
