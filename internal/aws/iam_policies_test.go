package aws

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func iamDetailPolicy(arn, counts string) string {
	return `<member><PolicyName>x</PolicyName><Arn>` + arn + `</Arn><CreateDate>2024-05-06T07:08:09Z</CreateDate>` + counts + `</member>`
}

func TestGetIAMPolicies(t *testing.T) {
	const (
		local = "arn:aws:iam::000000000000:policy/"
		aws   = "arn:aws:iam::aws:policy/"
		cn    = "arn:aws-cn:iam::aws:policy/"
		when  = "Mon May  6 07:08:09 2024"
	)
	attach := func(arn string) string {
		return `<AttachedManagedPolicies><member><PolicyArn>` + arn + `</PolicyArn></member></AttachedManagedPolicies>`
	}
	boundary := func(arn string) string {
		return `<PermissionsBoundary><PermissionsBoundaryArn>` + arn + `</PermissionsBoundaryArn></PermissionsBoundary>`
	}
	logs := `<member><PolicyName>logs</PolicyName><PolicyDocument>%7B%7D</PolicyDocument></member>`

	got, err := GetIAMPolicies(iamStub{
		// Policies come before the principals that use them, which are on the
		// second page.
		"GetAccountAuthorizationDetails": `<Policies>` +
			iamDetailPolicy(local+"eng/unused", `<AttachmentCount>0</AttachmentCount>`) +
			iamDetailPolicy(aws+"NotUsed", `<AttachmentCount>0</AttachmentCount><PermissionsBoundaryUsageCount>0</PermissionsBoundaryUsageCount>`) +
			iamDetailPolicy(cn+"NotUsedCN", ``) +
			iamDetailPolicy(aws+"job-function/Counted", `<AttachmentCount>3</AttachmentCount>`) +
			iamDetailPolicy(aws+"CountedBoundary", `<AttachmentCount>0</AttachmentCount><PermissionsBoundaryUsageCount>2</PermissionsBoundaryUsageCount>`) +
			iamDetailPolicy(aws+"BoundaryNoCount", `<AttachmentCount>0</AttachmentCount>`) +
			`</Policies>` + iamMore,
		"GetAccountAuthorizationDetails|m2": `<UserDetailList><member><UserName>bob</UserName>` + boundary(aws+"BoundaryNoCount") +
			`<UserPolicyList>` + logs + `</UserPolicyList></member></UserDetailList>` +
			`<GroupDetailList><member><GroupName>bob</GroupName>` + attach(aws+"Omitted") + `<GroupPolicyList>` + logs + `</GroupPolicyList></member></GroupDetailList>` +
			`<RoleDetailList><member><RoleName>app</RoleName>` + boundary(aws+"Denied") + `<RolePolicyList>` + logs + `</RolePolicyList></member></RoleDetailList>` + iamLast,
		"GetPolicy|" + aws + "Omitted": `<Policy><CreateDate>2024-05-06T07:08:09Z</CreateDate><AttachmentCount>1</AttachmentCount></Policy>`,
		"GetPolicy|" + aws + "Denied":  "!AccessDenied",
	}.config(t))
	require.NoError(t, err)
	assert.Equal(t, []IAMPolicyResp{
		{Key: IAMPolicyKey{ARN: local + "eng/unused"}, PolicyName: "unused", Type: "Customer", CreationTime: when},
		{Key: IAMPolicyKey{ARN: aws + "job-function/Counted"}, PolicyName: "Counted", Type: "AWS", Attached: 3, CreationTime: when},
		{Key: IAMPolicyKey{ARN: aws + "CountedBoundary"}, PolicyName: "CountedBoundary", Type: "AWS", Boundaries: 2, CreationTime: when},
		{Key: IAMPolicyKey{ARN: aws + "BoundaryNoCount"}, PolicyName: "BoundaryNoCount", Type: "AWS", Boundaries: 1, CreationTime: when},
		{Key: IAMPolicyKey{ARN: aws + "Omitted"}, PolicyName: "Omitted", Type: "AWS", Attached: 1, CreationTime: when},
		{Key: IAMPolicyKey{ARN: aws + "Denied"}, PolicyName: "Denied", Type: "AWS", Boundaries: 1, CreationTime: "?"},
		{Key: IAMPolicyKey{OwnerType: "user", Owner: "bob", Name: "logs"}, PolicyName: "logs", Type: "Inline"},
		{Key: IAMPolicyKey{OwnerType: "group", Owner: "bob", Name: "logs"}, PolicyName: "logs", Type: "Inline"},
		{Key: IAMPolicyKey{OwnerType: "role", Owner: "app", Name: "logs"}, PolicyName: "logs", Type: "Inline"},
	}, got)
}

// A failure of any page fails the list: a partial one would look complete.
func TestGetIAMPoliciesFails(t *testing.T) {
	_, err := GetIAMPolicies(iamStub{
		"GetAccountAuthorizationDetails":    iamMore,
		"GetAccountAuthorizationDetails|m2": "!AccessDenied",
	}.config(t))
	assert.ErrorContains(t, err, "AccessDenied")
}

func TestIAMPolicyKey(t *testing.T) {
	for s, want := range map[string]IAMPolicyKey{
		"arn:aws:iam::aws:policy/service-role/X": {ARN: "arn:aws:iam::aws:policy/service-role/X"},
		"role/app/logs":                          {OwnerType: "role", Owner: "app", Name: "logs"},
		"user/a.b+c=d,e@f-g_h/arn:x":             {OwnerType: "user", Owner: "a.b+c=d,e@f-g_h", Name: "arn:x"},
		"group/devs/p":                           {OwnerType: "group", Owner: "devs", Name: "p"},
	} {
		got, err := ParseIAMPolicyKey(s)
		require.NoError(t, err, s)
		assert.Equal(t, want, got)
		assert.Equal(t, s, got.String())
		assert.Equal(t, want.ARN == "", got.Inline())
	}
	for _, s := range []string{"", "logs", "role/app", "role//logs", "role/app/", "role/a/b/c", "policy/app/logs"} {
		_, err := ParseIAMPolicyKey(s)
		assert.Error(t, err, "%q", s)
	}
}
