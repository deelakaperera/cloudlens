package aws

import (
	"context"
	"fmt"
	"strings"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/rs/zerolog/log"
)

// Values of IAMPolicyResp.Type.
const (
	IAMPolicyCustomer = "Customer"
	IAMPolicyAWS      = "AWS"
	IAMPolicyInline   = "Inline"
)

// Values of IAMPolicyKey.OwnerType.
const (
	IAMOwnerUser  = "user"
	IAMOwnerGroup = "group"
	IAMOwnerRole  = "role"
)

// IAMPolicyKey identifies a policy: a managed one by its ARN, an inline one by
// its owner and name, as inline policy names are unique only within their
// owner. Either ARN or the other fields are set.
type IAMPolicyKey struct {
	ARN       string
	OwnerType string // IAMOwnerUser, IAMOwnerGroup or IAMOwnerRole.
	Owner     string
	Name      string
}

// String returns the ARN of a managed policy and
// "<owner type>/<owner>/<policy name>" for an inline one. IAM names cannot
// hold a "/".
func (k IAMPolicyKey) String() string {
	if k.ARN != "" {
		return k.ARN
	}
	return k.OwnerType + "/" + k.Owner + "/" + k.Name
}

// Inline tells whether k identifies an inline policy.
func (k IAMPolicyKey) Inline() bool { return k.ARN == "" }

// ParseIAMPolicyKey is the inverse of IAMPolicyKey.String.
func ParseIAMPolicyKey(s string) (IAMPolicyKey, error) {
	if strings.HasPrefix(s, "arn:") {
		return IAMPolicyKey{ARN: s}, nil
	}
	p := strings.Split(s, "/")
	if len(p) == 3 && p[1] != "" && p[2] != "" {
		switch p[0] {
		case IAMOwnerUser, IAMOwnerGroup, IAMOwnerRole:
			return IAMPolicyKey{OwnerType: p[0], Owner: p[1], Name: p[2]}, nil
		}
	}
	return IAMPolicyKey{}, fmt.Errorf("invalid IAM policy key %q", s)
}

// iamPolicyUse counts the principals a managed policy is used by.
type iamPolicyUse struct {
	attached, boundary int32
}

// GetIAMPolicies lists the managed and inline policies of the account: every
// customer managed policy, the AWS managed policies in use (attached, or set
// as a permissions boundary), and the inline policies of all users, groups
// and roles.
//
// All come from GetAccountAuthorizationDetails. AWS does not document which
// AWS managed policies that call returns: unused ones are dropped here, and
// one that a principal refers to but the call left out is read with GetPolicy.
func GetIAMPolicies(cfg awsV2.Config) ([]IAMPolicyResp, error) {
	client := iam.NewFromConfig(cfg)
	ctx := context.Background()
	type output = iam.GetAccountAuthorizationDetailsOutput
	pages, err := iamPages(ctx,
		iam.NewGetAccountAuthorizationDetailsPaginator(client,
			&iam.GetAccountAuthorizationDetailsInput{MaxItems: awsV2.Int32(1000)}),
		func(o *output) []*output { return []*output{o} })
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error in fetching Iam policies, err: %v", err))
		return nil, err
	}

	uses := map[string]*iamPolicyUse{}
	var used []string // Keys of uses, in the order found.
	use := func(arn *string) *iamPolicyUse {
		a := awsV2.ToString(arn)
		if uses[a] == nil {
			uses[a] = &iamPolicyUse{}
			if a != "" {
				used = append(used, a)
			}
		}
		return uses[a]
	}
	var inline []IAMPolicyResp
	principal := func(ownerType string, owner *string, attached []types.AttachedPolicy,
		boundary *types.AttachedPermissionsBoundary, policies []types.PolicyDetail) {
		for _, p := range attached {
			use(p.PolicyArn).attached++
		}
		if boundary != nil {
			use(boundary.PermissionsBoundaryArn).boundary++
		}
		for _, p := range policies {
			inline = append(inline, IAMPolicyResp{
				Key:        IAMPolicyKey{OwnerType: ownerType, Owner: awsV2.ToString(owner), Name: awsV2.ToString(p.PolicyName)},
				PolicyName: awsV2.ToString(p.PolicyName),
				Type:       IAMPolicyInline,
			})
		}
	}
	// Uses are counted over all pages first: a policy and the principals that
	// use it can be on different pages.
	for _, o := range pages {
		for _, u := range o.UserDetailList {
			principal(IAMOwnerUser, u.UserName, u.AttachedManagedPolicies, u.PermissionsBoundary, u.UserPolicyList)
		}
		for _, g := range o.GroupDetailList {
			principal(IAMOwnerGroup, g.GroupName, g.AttachedManagedPolicies, nil, g.GroupPolicyList)
		}
		for _, r := range o.RoleDetailList {
			principal(IAMOwnerRole, r.RoleName, r.AttachedManagedPolicies, r.PermissionsBoundary, r.RolePolicyList)
		}
	}

	var policies []IAMPolicyResp
	listed := map[string]bool{}
	for _, o := range pages {
		for _, p := range o.Policies {
			arn := awsV2.ToString(p.Arn)
			row := iamManagedPolicyRow(arn, p.CreateDate, p.AttachmentCount, p.PermissionsBoundaryUsageCount, uses[arn])
			if arn == "" || listed[arn] || row.Type == IAMPolicyAWS && row.Attached == 0 && row.Boundaries == 0 {
				continue
			}
			listed[arn] = true
			policies = append(policies, row)
		}
	}

	var missing []string
	for _, arn := range used {
		if !listed[arn] {
			missing = append(missing, arn)
		}
	}
	rows := make([]IAMPolicyResp, len(missing))
	_ = eksParallel(len(missing), func(i int) error {
		arn := missing[i]
		out, err := client.GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: &arn})
		if err != nil || out.Policy == nil {
			log.Info().Msg(fmt.Sprintf("Error reading IAM policy %s: %v", arn, err))
			rows[i] = iamManagedPolicyRow(arn, nil, nil, nil, uses[arn])
			rows[i].CreationTime = "?"
			return nil
		}
		p := out.Policy
		rows[i] = iamManagedPolicyRow(arn, p.CreateDate, p.AttachmentCount, p.PermissionsBoundaryUsageCount, uses[arn])
		return nil
	})
	return append(append(policies, rows...), inline...), nil
}

// iamManagedPolicyRow returns the row of the managed policy arn. The counts
// are the API's, or those of use, the principals seen, when the API gives none
// or a lower one. use may be nil.
func iamManagedPolicyRow(arn string, created *time.Time, attached, boundaries *int32, use *iamPolicyUse) IAMPolicyResp {
	if use == nil {
		use = &iamPolicyUse{}
	}
	r := IAMPolicyResp{
		Key:        IAMPolicyKey{ARN: arn},
		PolicyName: arn[strings.LastIndex(arn, "/")+1:],
		Type:       IAMPolicyCustomer,
		Attached:   int(max(awsV2.ToInt32(attached), use.attached)),
		Boundaries: int(max(awsV2.ToInt32(boundaries), use.boundary)),
	}
	// arn:<partition>:iam::<account ID, or "aws">:policy/<path><name>
	if p := strings.Split(arn, ":"); len(p) > 4 && p[4] == "aws" {
		r.Type = IAMPolicyAWS
	}
	if created != nil {
		// UTC, as in the other IAM lists.
		r.CreationTime = created.UTC().Format(time.ANSIC)
	}
	return r
}
