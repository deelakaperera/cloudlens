package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// iamStub answers the IAM query API. The key is "<Action>", followed by
// "|<PolicyName>", "|<PolicyArn>", "|<PolicyUsageFilter>", "|<VersionId>" and
// "|<Marker>" for those the request has; the value is the XML inside <ActionResult>, or "!<code>" for a 403 error with that code.
type iamStub map[string]string

func (s iamStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.Form.Get("Action")
		key := action
		for _, p := range []string{"PolicyName", "PolicyArn", "PolicyUsageFilter", "VersionId", "Marker"} {
			if v := r.Form.Get(p); v != "" {
				key += "|" + v
			}
		}
		body, ok := s[key]
		if !ok {
			t.Errorf("unexpected IAM request %s", key)
			body = "!Unexpected"
		}
		w.Header().Set("Content-Type", "text/xml")
		if code, failed := strings.CutPrefix(body, "!"); failed {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprintf(w, `<ErrorResponse><Error><Type>Sender</Type><Code>%s</Code><Message>not authorized</Message></Error></ErrorResponse>`, code)
			return
		}
		fmt.Fprintf(w, `<%[1]sResponse><%[1]sResult>%[2]s</%[1]sResult></%[1]sResponse>`, action, body)
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:           "us-east-1",
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     aws.String(srv.URL),
		RetryMaxAttempts: 1,
	}
}

const (
	iamDevs = `<Group><GroupName>devs</GroupName><GroupId>AGPA1</GroupId><Path>/eng/</Path>` +
		`<Arn>arn:aws:iam::000000000000:group/eng/devs</Arn><CreateDate>2024-05-06T07:08:09Z</CreateDate></Group>`
	iamMore = `<IsTruncated>true</IsTruncated><Marker>m2</Marker>`
	iamLast = `<IsTruncated>false</IsTruncated>`
)

func iamUser(name string) string {
	return `<Users><member><UserName>` + name + `</UserName></member></Users>`
}

func iamNames(name string) string {
	return `<PolicyNames><member>` + name + `</member></PolicyNames>`
}

func iamAttached(name string) string {
	return `<AttachedPolicies><member><PolicyName>` + name + `</PolicyName><PolicyArn>arn:` + name + `</PolicyArn></member></AttachedPolicies>`
}

func TestGetIAMGroupDescription(t *testing.T) {
	cfg := iamStub{
		"GetGroup":                     iamDevs + iamUser("alice") + iamMore,
		"GetGroup|m2":                  iamDevs + iamUser("bob") + iamLast,
		"ListAttachedGroupPolicies":    iamAttached("one") + iamMore,
		"ListAttachedGroupPolicies|m2": iamAttached("two") + iamLast,
		"ListGroupPolicies":            iamNames("logs") + iamMore,
		"ListGroupPolicies|m2":         iamNames("secret") + iamLast,
		"GetGroupPolicy|logs":          `<PolicyDocument>%7B%22Statement%22%3A%7B%22Resource%22%3A%22a+b%2Fc%26d%22%7D%7D</PolicyDocument>`,
		"GetGroupPolicy|secret":        "!AccessDenied",
	}.config(t)

	raw, err := GetIAMGroupDescription(cfg, "devs")
	require.NoError(t, err)
	assert.Contains(t, raw, `"a+b/c&d"`, "the document is embedded decoded, without HTML escapes")

	var d struct {
		Group struct{ GroupName, GroupId, Arn, Path, CreateDate string }
		Users []struct{ UserName string }

		AttachedPolicies []struct{ PolicyName, PolicyArn string }
		InlinePolicies   []struct {
			PolicyName          string
			PolicyDocument      map[string]any
			PolicyDocumentError string
		}
	}
	require.NoError(t, json.Unmarshal([]byte(raw), &d))
	assert.Equal(t, "devs", d.Group.GroupName)
	assert.Equal(t, "AGPA1", d.Group.GroupId)
	assert.Equal(t, "/eng/", d.Group.Path)
	assert.Equal(t, "2024-05-06T07:08:09Z", d.Group.CreateDate)
	require.Len(t, d.Users, 2)
	assert.Equal(t, "alice", d.Users[0].UserName)
	assert.Equal(t, "bob", d.Users[1].UserName)
	require.Len(t, d.AttachedPolicies, 2)
	assert.Equal(t, "arn:two", d.AttachedPolicies[1].PolicyArn)
	require.Len(t, d.InlinePolicies, 2)
	assert.Equal(t, "logs", d.InlinePolicies[0].PolicyName)
	assert.Equal(t, map[string]any{"Statement": map[string]any{"Resource": "a+b/c&d"}}, d.InlinePolicies[0].PolicyDocument)
	assert.Empty(t, d.InlinePolicies[0].PolicyDocumentError)
	assert.Equal(t, "secret", d.InlinePolicies[1].PolicyName)
	assert.Nil(t, d.InlinePolicies[1].PolicyDocument)
	assert.Equal(t, "AccessDenied: not authorized", d.InlinePolicies[1].PolicyDocumentError)
}

func TestGetIAMGroupDescriptionEmpty(t *testing.T) {
	raw, err := GetIAMGroupDescription(iamStub{
		"GetGroup": iamDevs, "ListAttachedGroupPolicies": "", "ListGroupPolicies": "",
	}.config(t), "devs")
	require.NoError(t, err)
	var d map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &d))
	delete(d, "Group")
	assert.Equal(t, map[string]any{"Users": []any{}, "AttachedPolicies": []any{}, "InlinePolicies": []any{}}, d)
}

// A list that may not be read is an error in the document, not an empty list,
// also when only a later page fails.
func TestGetIAMGroupDescriptionPoliciesDenied(t *testing.T) {
	raw, err := GetIAMGroupDescription(iamStub{
		"GetGroup":                     iamDevs,
		"ListAttachedGroupPolicies":    iamAttached("one") + iamMore,
		"ListAttachedGroupPolicies|m2": "!AccessDenied",
		"ListGroupPolicies":            "!AccessDenied",
	}.config(t), "devs")
	require.NoError(t, err)
	var d map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &d))
	for _, k := range []string{"AttachedPolicies", "InlinePolicies"} {
		v, ok := d[k]
		assert.True(t, ok, k)
		assert.Nil(t, v, k)
	}
	assert.Equal(t, "AccessDenied: not authorized", d["AttachedPoliciesError"])
	assert.Equal(t, "AccessDenied: not authorized", d["InlinePoliciesError"])
}

func TestGetIAMGroupDescriptionGroupFails(t *testing.T) {
	_, err := GetIAMGroupDescription(iamStub{"GetGroup": "!NoSuchEntity"}.config(t), "gone")
	assert.ErrorContains(t, err, "NoSuchEntity")
	_, err = GetIAMGroupDescription(iamStub{"GetGroup": ""}.config(t), "gone")
	assert.ErrorContains(t, err, "IAM group gone not found")
}

func TestGetUserGroups(t *testing.T) {
	got, err := GetUserGroups(iamStub{
		"ListGroups":    `<Groups><member><GroupName>devs</GroupName><GroupId>AGPA1</GroupId><Arn>arn:devs</Arn></member></Groups>` + iamMore,
		"ListGroups|m2": `<Groups><member><GroupName>ops</GroupName></member></Groups>` + iamLast,
	}.config(t))
	require.NoError(t, err)
	assert.Equal(t, []IAMUSerGroupResp{{GroupId: "AGPA1", GroupName: "devs", ARN: "arn:devs"}, {GroupName: "ops"}}, got)

	_, err = GetUserGroups(iamStub{"ListGroups": "!AccessDenied"}.config(t))
	assert.ErrorContains(t, err, "AccessDenied")
}

func TestIAMPolicyDocument(t *testing.T) {
	uu := map[string]struct {
		doc  *string
		want string
	}{
		"unset":              {nil, ""},
		"blank":              {aws.String(" "), ""},
		"encoded":            {aws.String("%7B%22a%22%3A%20%22b%22%7D"), `{"a": "b"}`},
		"encoded_plus":       {aws.String("%7B%22a%22%3A%22x+y%2Bz%22%7D"), `{"a":"x+y+z"}`},
		"plain":              {aws.String(`{"a":"b"}`), `{"a":"b"}`},
		"plain_with_percent": {aws.String(`{"a":"%2F"}`), `{"a":"%2F"}`},
		"encoded_percent":    {aws.String("%7B%22a%22%3A%22%252F%22%7D"), `{"a":"%2F"}`},
		"not_json":           {aws.String("a%20b"), `"a b"`},
		"bad_escape":         {aws.String("100%"), `"100%"`},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			assert.Equal(t, u.want, string(iamPolicyDocument(u.doc)))
		})
	}
}

func TestGetIAMRoleDescription(t *testing.T) {
	raw, err := GetIAMRoleDescription(iamStub{
		"GetRole": `<Role><RoleName>app</RoleName><RoleId>AROA1</RoleId><Path>/svc/</Path><Arn>arn:app</Arn>` +
			`<CreateDate>2024-05-06T07:08:09Z</CreateDate><Description>d</Description><MaxSessionDuration>7200</MaxSessionDuration>` +
			`<AssumeRolePolicyDocument>%7B%22Statement%22%3A%7B%22Resource%22%3A%22a+b%2Fc%26d%22%7D%7D</AssumeRolePolicyDocument>` +
			`<PermissionsBoundary><PermissionsBoundaryType>Policy</PermissionsBoundaryType><PermissionsBoundaryArn>arn:b</PermissionsBoundaryArn></PermissionsBoundary>` +
			`<RoleLastUsed><LastUsedDate>2024-06-07T08:09:10Z</LastUsedDate><Region>eu-west-1</Region></RoleLastUsed>` +
			`<Tags><member><Key>team</Key><Value>x</Value></member></Tags></Role>`,
	}.config(t), "app")
	require.NoError(t, err)
	assert.JSONEq(t, `{"Role": {"RoleName": "app", "RoleId": "AROA1", "Path": "/svc/", "Arn": "arn:app",
		"CreateDate": "2024-05-06T07:08:09Z", "Description": "d", "MaxSessionDuration": 7200,
		"AssumeRolePolicyDocument": {"Statement": {"Resource": "a+b/c&d"}},
		"PermissionsBoundary": {"PermissionsBoundaryType": "Policy", "PermissionsBoundaryArn": "arn:b"},
		"RoleLastUsed": {"LastUsedDate": "2024-06-07T08:09:10Z", "Region": "eu-west-1"},
		"Tags": [{"Key": "team", "Value": "x"}]}}`, raw)

	_, err = GetIAMRoleDescription(iamStub{"GetRole": "!NoSuchEntity"}.config(t), "gone")
	assert.ErrorContains(t, err, "NoSuchEntity")
	_, err = GetIAMRoleDescription(iamStub{"GetRole": ""}.config(t), "gone")
	assert.ErrorContains(t, err, "IAM role gone not found")
}

func TestGetIAMRolePermissions(t *testing.T) {
	version := func(id string) string { return `<Policy><DefaultVersionId>` + id + `</DefaultVersionId></Policy>` }
	raw, err := GetIAMRolePermissions(iamStub{
		"GetRole":                     `<Role><RoleName>app</RoleName><PermissionsBoundary><PermissionsBoundaryArn>arn:b</PermissionsBoundaryArn></PermissionsBoundary></Role>`,
		"ListAttachedRolePolicies":    iamAttached("one") + iamMore,
		"ListAttachedRolePolicies|m2": iamAttached("two") + iamLast,
		"GetPolicy|arn:one":           version("v3"),
		"GetPolicyVersion|arn:one|v3": `<PolicyVersion><VersionId>v3</VersionId><Document>%7B%22a%22%3A%22x+y%22%7D</Document></PolicyVersion>`,
		"GetPolicy|arn:two":           version("v1"),
		"GetPolicyVersion|arn:two|v1": "!AccessDenied",
		"ListRolePolicies":            iamNames("logs") + iamMore,
		"ListRolePolicies|m2":         iamNames("secret") + iamLast,
		"GetRolePolicy|logs":          `<PolicyDocument>%7B%22b%22%3A1%7D</PolicyDocument>`,
		"GetRolePolicy|secret":        "!AccessDenied",
	}.config(t), "app")
	require.NoError(t, err)
	assert.JSONEq(t, `{"RoleName": "app", "PermissionsBoundary": {"PermissionsBoundaryArn": "arn:b", "PermissionsBoundaryType": ""},
		"AttachedPolicies": [
			{"PolicyName": "one", "PolicyArn": "arn:one", "DefaultVersionId": "v3", "PolicyDocument": {"a": "x+y"}},
			{"PolicyName": "two", "PolicyArn": "arn:two", "DefaultVersionId": "", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: not authorized"}],
		"InlinePolicies": [
			{"PolicyName": "logs", "PolicyDocument": {"b": 1}},
			{"PolicyName": "secret", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: not authorized"}]}`, raw)
}

// No policies and policies that may not be listed are told apart.
func TestGetIAMRolePermissionsEmptyAndDenied(t *testing.T) {
	raw, err := GetIAMRolePermissions(iamStub{
		"GetRole": `<Role><RoleName>app</RoleName></Role>`, "ListAttachedRolePolicies": "", "ListRolePolicies": "",
	}.config(t), "app")
	require.NoError(t, err)
	assert.JSONEq(t, `{"RoleName": "app", "AttachedPolicies": [], "InlinePolicies": []}`, raw)

	raw, err = GetIAMRolePermissions(iamStub{
		"GetRole": "!AccessDenied", "ListAttachedRolePolicies": "!AccessDenied", "ListRolePolicies": "!AccessDenied",
	}.config(t), "app")
	require.NoError(t, err)
	assert.JSONEq(t, `{"RoleName": "app", "PermissionsBoundaryError": "AccessDenied: not authorized",
		"AttachedPolicies": null, "AttachedPoliciesError": "AccessDenied: not authorized",
		"InlinePolicies": null, "InlinePoliciesError": "AccessDenied: not authorized"}`, raw)
}

func TestIAMDefaultPolicyVersionMissing(t *testing.T) {
	client := iam.NewFromConfig(iamStub{"GetPolicy|arn:a": "<Policy></Policy>"}.config(t))
	_, err := iamDefaultPolicyVersion(context.Background(), client, "arn:a")
	assert.ErrorContains(t, err, "no default version")
}

func TestGetIamRoles(t *testing.T) {
	got, err := GetIamRoles(iamStub{
		"ListRoles":    `<Roles><member><RoleName>app</RoleName><RoleId>AROA1</RoleId><Arn>arn:app</Arn><CreateDate>2024-05-06T07:08:09Z</CreateDate></member></Roles>` + iamMore,
		"ListRoles|m2": `<Roles><member><RoleName>ops</RoleName></member></Roles>` + iamLast,
	}.config(t))
	require.NoError(t, err)
	assert.Equal(t, []IamRoleResp{
		{RoleId: "AROA1", RoleName: "app", ARN: "arn:app", CreationTime: "Mon May  6 07:08:09 2024"},
		{RoleName: "ops"},
	}, got)

	_, err = GetIamRoles(iamStub{"ListRoles": "!AccessDenied"}.config(t))
	assert.ErrorContains(t, err, "AccessDenied")
}

func TestGetUsers(t *testing.T) {
	got, err := GetUsers(iamStub{
		"ListUsers":    `<Users><member><UserName>ann</UserName><UserId>AIDA1</UserId><Arn>arn:ann</Arn><CreateDate>2024-05-06T07:08:09Z</CreateDate></member></Users>` + iamMore,
		"ListUsers|m2": iamUser("bob") + iamLast,
	}.config(t))
	require.NoError(t, err)
	assert.Equal(t, []IAMUSerResp{
		{UserId: "AIDA1", UserName: "ann", ARN: "arn:ann", CreationTime: "Mon May  6 07:08:09 2024"},
		{UserName: "bob"},
	}, got)

	_, err = GetUsers(iamStub{"ListUsers": "!AccessDenied"}.config(t))
	assert.ErrorContains(t, err, "AccessDenied")
	_, err = GetUsers(iamStub{"ListUsers": iamUser("ann") + iamMore, "ListUsers|m2": "!AccessDenied"}.config(t))
	assert.ErrorContains(t, err, "AccessDenied", "a failed page fails the list")
}

func TestGetGroupUsers(t *testing.T) {
	got, err := GetGroupUsers(iamStub{
		"GetGroup":    iamDevs + `<Users><member><UserName>ann</UserName><UserId>AIDA1</UserId><Arn>arn:ann</Arn></member></Users>` + iamMore,
		"GetGroup|m2": iamDevs + iamUser("bob") + iamLast,
	}.config(t), "devs")
	require.NoError(t, err)
	assert.Equal(t, []IAMUSerResp{{UserId: "AIDA1", UserName: "ann", ARN: "arn:ann"}, {UserName: "bob"}}, got)

	_, err = GetGroupUsers(iamStub{"GetGroup": "!AccessDenied"}.config(t), "devs")
	assert.ErrorContains(t, err, "AccessDenied")
	_, err = GetGroupUsers(iamStub{"GetGroup": iamDevs + iamUser("ann") + iamMore, "GetGroup|m2": "!AccessDenied"}.config(t), "devs")
	assert.ErrorContains(t, err, "AccessDenied", "a failed page fails the list")
}
