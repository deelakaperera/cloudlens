package aws

import (
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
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

func TestGetIAMPolicyDescription(t *testing.T) {
	const arn = "arn:aws:iam::000000000000:policy/eng/read"
	policy := func(boundaries string) string {
		return `<Policy><PolicyName>read</PolicyName><PolicyId>ANPA1</PolicyId><Arn>` + arn + `</Arn><Path>/eng/</Path>` +
			`<DefaultVersionId>v2</DefaultVersionId><AttachmentCount>3</AttachmentCount><PermissionsBoundaryUsageCount>` + boundaries + `</PermissionsBoundaryUsageCount>` +
			`<Description>a &lt; b</Description><CreateDate>2024-05-06T07:08:09Z</CreateDate><UpdateDate>2024-06-07T08:09:10Z</UpdateDate>` +
			`<Tags><member><Key>team</Key><Value>x</Value></member></Tags></Policy>`
	}
	const want = `"Type": "Customer", "Policy": {"PolicyName": "read", "PolicyId": "ANPA1", "Arn": "` + arn + `", "Path": "/eng/",
		"DefaultVersionId": "v2", "AttachmentCount": 3, "IsAttachable": false, "Description": "a < b",
		"CreateDate": "2024-05-06T07:08:09Z", "UpdateDate": "2024-06-07T08:09:10Z", "Tags": [{"Key": "team", "Value": "x"}], `
	const attached, boundary = "ListEntitiesForPolicy|" + arn + "|PermissionsPolicy", "ListEntitiesForPolicy|" + arn + "|PermissionsBoundary"

	raw, err := GetIAMPolicyDescription(iamStub{
		"GetPolicy|" + arn: policy("1"),
		attached: `<PolicyUsers><member><UserName>bob</UserName><UserId>AIDA1</UserId></member></PolicyUsers>` +
			`<PolicyRoles><member><RoleName>app</RoleName><RoleId>AROA1</RoleId></member></PolicyRoles>` + iamMore,
		attached + "|m2": `<PolicyRoles><member><RoleName>ops</RoleName><RoleId>AROA2</RoleId></member></PolicyRoles>` + iamLast,
		boundary:         "!AccessDenied",
	}.config(t), arn)
	require.NoError(t, err)
	assert.JSONEq(t, `{`+want+`"PermissionsBoundaryUsageCount": 1},
		"AttachedTo": {"PolicyUsers": [{"UserName": "bob", "UserId": "AIDA1"}], "PolicyGroups": [],
			"PolicyRoles": [{"RoleName": "app", "RoleId": "AROA1"}, {"RoleName": "ops", "RoleId": "AROA2"}]},
		"BoundaryOfError": "AccessDenied: not authorized"}`, raw)

	// A failed page is an error, not a shorter list. No boundary uses, no call.
	raw, err = GetIAMPolicyDescription(iamStub{
		"GetPolicy|" + arn: policy("0"),
		attached:           `<PolicyUsers><member><UserName>bob</UserName></member></PolicyUsers>` + iamMore,
		attached + "|m2":   "!AccessDenied",
	}.config(t), arn)
	require.NoError(t, err)
	assert.JSONEq(t, `{`+want+`"PermissionsBoundaryUsageCount": 0},
		"AttachedTo": null, "AttachedToError": "AccessDenied: not authorized"}`, raw)

	_, err = GetIAMPolicyDescription(iamStub{"GetPolicy|" + arn: "!NoSuchEntity"}.config(t), arn)
	assert.ErrorContains(t, err, "NoSuchEntity")
	_, err = GetIAMPolicyDescription(iamStub{"GetPolicy|" + arn: ""}.config(t), arn)
	assert.ErrorContains(t, err, "not found")

	raw, err = GetIAMPolicyDescription(iamStub{}.config(t), "group/devs/logs")
	require.NoError(t, err)
	assert.JSONEq(t, `{"Type": "Inline", "PolicyName": "logs", "OwnerType": "group", "Owner": "devs"}`, raw)
	_, err = GetIAMPolicyDescription(iamStub{}.config(t), "logs")
	assert.ErrorContains(t, err, "invalid IAM policy key")
}

func TestGetIAMPolicyDocument(t *testing.T) {
	const (
		arn = "arn:aws:iam::aws:policy/service-role/Read"
		doc = `<PolicyDocument>%7B%22Resource%22%3A%22a+b%2Fc%26d%22%7D</PolicyDocument>`
	)
	uu := map[string]struct {
		stub     iamStub
		id, want string
	}{
		"managed": {iamStub{
			"GetPolicy|" + arn:                `<Policy><DefaultVersionId>v7</DefaultVersionId></Policy>`,
			"GetPolicyVersion|" + arn + "|v7": `<PolicyVersion><VersionId>v7</VersionId><Document>%7B%22a%22%3A1%7D</Document></PolicyVersion>`,
		}, arn, `{"PolicyName": "Read", "PolicyArn": "` + arn + `", "DefaultVersionId": "v7", "PolicyDocument": {"a": 1}}`},
		"managed_denied": {iamStub{"GetPolicy|" + arn: "!AccessDenied"}, arn,
			`{"PolicyName": "Read", "PolicyArn": "` + arn + `", "DefaultVersionId": "", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: not authorized"}`},
		"user": {iamStub{"GetUserPolicy|logs": doc}, "user/bob/logs",
			`{"OwnerType": "user", "Owner": "bob", "PolicyName": "logs", "PolicyDocument": {"Resource": "a+b/c&d"}}`},
		"group": {iamStub{"GetGroupPolicy|logs": doc}, "group/devs/logs",
			`{"OwnerType": "group", "Owner": "devs", "PolicyName": "logs", "PolicyDocument": {"Resource": "a+b/c&d"}}`},
		"role_denied": {iamStub{"GetRolePolicy|logs": "!AccessDenied"}, "role/app/logs",
			`{"OwnerType": "role", "Owner": "app", "PolicyName": "logs", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: not authorized"}`},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			raw, err := GetIAMPolicyDocument(u.stub.config(t), u.id)
			require.NoError(t, err)
			assert.JSONEq(t, u.want, raw)
		})
	}
	_, err := GetIAMPolicyDocument(iamStub{}.config(t), "logs")
	assert.ErrorContains(t, err, "invalid IAM policy key")
}

// The Shift+P lists read every page, and a failed page fails the list.
func TestGetPoliciesOfPrincipals(t *testing.T) {
	lists := map[string]func(awsV2.Config) (any, error){
		"ListAttachedUserPolicies":  func(c awsV2.Config) (any, error) { return GetPoliciesOfUser(c, "x") },
		"ListAttachedGroupPolicies": func(c awsV2.Config) (any, error) { return GetPoliciesOfGrp(c, "x") },
		"ListAttachedRolePolicies":  func(c awsV2.Config) (any, error) { return GetPoliciesOfRoles(c, "x") },
	}
	want := map[string]any{
		"ListAttachedUserPolicies":  []IAMUSerPolicyResponse{{"arn:one", "one"}, {"arn:two", "two"}},
		"ListAttachedGroupPolicies": []IAMUSerGroupPolicyResponse{{"arn:one", "one"}, {"arn:two", "two"}},
		"ListAttachedRolePolicies":  []IamRolePolicyResponse{{"arn:one", "one"}, {"arn:two", "two"}},
	}
	for action, list := range lists {
		t.Run(action, func(t *testing.T) {
			got, err := list(iamStub{action: iamAttached("one") + iamMore, action + "|m2": iamAttached("two") + iamLast}.config(t))
			require.NoError(t, err)
			assert.Equal(t, want[action], got)
			_, err = list(iamStub{action: iamAttached("one") + iamMore, action + "|m2": "!AccessDenied"}.config(t))
			assert.ErrorContains(t, err, "AccessDenied")
		})
	}
}
