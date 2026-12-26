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
		PolicyName: iamManagedPolicyName(arn),
		Type:       iamManagedPolicyType(arn),
		Attached:   int(max(awsV2.ToInt32(attached), use.attached)),
		Boundaries: int(max(awsV2.ToInt32(boundaries), use.boundary)),
	}
	if created != nil {
		// UTC, as in the other IAM lists.
		r.CreationTime = created.UTC().Format(time.ANSIC)
	}
	return r
}

// iamManagedPolicyName returns the name in the ARN of a managed policy:
// arn:<partition>:iam::<account ID, or "aws">:policy/<path><name>
func iamManagedPolicyName(arn string) string {
	return arn[strings.LastIndex(arn, "/")+1:]
}

// iamManagedPolicyType returns IAMPolicyAWS or IAMPolicyCustomer.
func iamManagedPolicyType(arn string) string {
	if p := strings.Split(arn, ":"); len(p) > 4 && p[4] == "aws" {
		return IAMPolicyAWS
	}
	return IAMPolicyCustomer
}

// iamPolicyEntities are the principals that use a managed policy.
type iamPolicyEntities struct {
	PolicyUsers  []types.PolicyUser
	PolicyGroups []types.PolicyGroup
	PolicyRoles  []types.PolicyRole
}

// iamManagedPolicyDescription is the describe document of a managed policy's
// metadata.
type iamManagedPolicyDescription struct {
	Type   string // IAMPolicyCustomer or IAMPolicyAWS.
	Policy *types.Policy
	// AttachedTo is null when it could not be read; AttachedToError tells why.
	AttachedTo      *iamPolicyEntities
	AttachedToError string `json:",omitempty"`
	// BoundaryOf are the principals whose permissions boundary the policy is.
	// It is read, and present, only when Policy counts any.
	BoundaryOf      *iamPolicyEntities `json:",omitempty"`
	BoundaryOfError string             `json:",omitempty"`
}

// iamInlinePolicyDescription is the describe document of an inline policy's
// metadata. IAM keeps nothing about it but its owner, name and document.
type iamInlinePolicyDescription struct {
	Type       string // IAMPolicyInline.
	PolicyName string
	OwnerType  string
	Owner      string
}

// GetIAMPolicyDescription returns the JSON describe document of the metadata
// of the policy id, an IAMPolicyKey: of a managed policy also who uses it, of
// an inline one its owner. Failing to read the policy fails the call; failing
// to read who uses it is reported in the document.
func GetIAMPolicyDescription(cfg awsV2.Config, id string) (string, error) {
	key, err := ParseIAMPolicyKey(id)
	if err != nil {
		return "", err
	}
	if key.Inline() {
		return marshalIAM(iamInlinePolicyDescription{
			Type: IAMPolicyInline, PolicyName: key.Name, OwnerType: key.OwnerType, Owner: key.Owner,
		})
	}

	client := iam.NewFromConfig(cfg)
	ctx := context.Background()
	out, err := client.GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: &key.ARN})
	if err == nil && out.Policy == nil {
		err = fmt.Errorf("IAM policy %s not found", key.ARN)
	}
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing IAM policy %s: %v", key.ARN, err))
		return "", err
	}

	d := iamManagedPolicyDescription{Type: iamManagedPolicyType(key.ARN), Policy: out.Policy}
	d.AttachedTo, err = iamEntitiesForPolicy(ctx, client, key.ARN, types.PolicyUsageTypePermissionsPolicy)
	d.AttachedToError = iamErrorText(err)
	// Only when there are any: moto, and so LocalStack, ignores the usage
	// filter and would return the principals of AttachedTo again.
	if awsV2.ToInt32(out.Policy.PermissionsBoundaryUsageCount) > 0 {
		d.BoundaryOf, err = iamEntitiesForPolicy(ctx, client, key.ARN, types.PolicyUsageTypePermissionsBoundary)
		d.BoundaryOfError = iamErrorText(err)
	}
	return marshalIAM(d)
}

// iamEntitiesForPolicy lists the principals that use the managed policy arn
// in the way of usage. It returns nil when a page fails.
func iamEntitiesForPolicy(ctx context.Context, client *iam.Client, arn string, usage types.PolicyUsageType) (*iamPolicyEntities, error) {
	type output = iam.ListEntitiesForPolicyOutput
	pages, err := iamPages(ctx,
		iam.NewListEntitiesForPolicyPaginator(client, &iam.ListEntitiesForPolicyInput{PolicyArn: &arn, PolicyUsageFilter: usage}),
		func(o *output) []*output { return []*output{o} })
	if err != nil {
		return nil, err
	}
	// Not nil, so an empty list marshals as [].
	e := iamPolicyEntities{PolicyUsers: []types.PolicyUser{}, PolicyGroups: []types.PolicyGroup{}, PolicyRoles: []types.PolicyRole{}}
	for _, o := range pages {
		e.PolicyUsers = append(e.PolicyUsers, o.PolicyUsers...)
		e.PolicyGroups = append(e.PolicyGroups, o.PolicyGroups...)
		e.PolicyRoles = append(e.PolicyRoles, o.PolicyRoles...)
	}
	return &e, nil
}

// iamOwnedPolicy is an inline policy with its owner.
type iamOwnedPolicy struct {
	OwnerType string
	Owner     string
	iamInlinePolicy
}

// GetIAMPolicyDocument returns the JSON describe document of what the policy
// id, an IAMPolicyKey, says: its policy document, that of the default version
// for a managed policy. A document that could not be read is reported in it.
func GetIAMPolicyDocument(cfg awsV2.Config, id string) (string, error) {
	key, err := ParseIAMPolicyKey(id)
	if err != nil {
		return "", err
	}
	client := iam.NewFromConfig(cfg)
	ctx := context.Background()
	if !key.Inline() {
		name := iamManagedPolicyName(key.ARN)
		return marshalIAM(iamManagedPolicies(ctx, client, []types.AttachedPolicy{{PolicyName: &name, PolicyArn: &key.ARN}})[0])
	}
	policies := iamInlinePolicies([]string{key.Name}, func(string) (*string, error) {
		return iamInlinePolicyDocument(ctx, client, key)
	})
	return marshalIAM(iamOwnedPolicy{OwnerType: key.OwnerType, Owner: key.Owner, iamInlinePolicy: policies[0]})
}

// iamInlinePolicyDocument reads the document of the inline policy key, as the
// API returns it.
func iamInlinePolicyDocument(ctx context.Context, client *iam.Client, key IAMPolicyKey) (*string, error) {
	switch key.OwnerType {
	case IAMOwnerUser:
		out, err := client.GetUserPolicy(ctx, &iam.GetUserPolicyInput{UserName: &key.Owner, PolicyName: &key.Name})
		if err != nil {
			return nil, err
		}
		return out.PolicyDocument, nil
	case IAMOwnerGroup:
		out, err := client.GetGroupPolicy(ctx, &iam.GetGroupPolicyInput{GroupName: &key.Owner, PolicyName: &key.Name})
		if err != nil {
			return nil, err
		}
		return out.PolicyDocument, nil
	case IAMOwnerRole:
		out, err := client.GetRolePolicy(ctx, &iam.GetRolePolicyInput{RoleName: &key.Owner, PolicyName: &key.Name})
		if err != nil {
			return nil, err
		}
		return out.PolicyDocument, nil
	}
	return nil, fmt.Errorf("unknown owner type %q of an inline policy", key.OwnerType)
}
