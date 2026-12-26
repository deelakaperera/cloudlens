package aws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// iamStub answers the IAM query API. The key is "<Action>", followed by
// "|<PolicyName>" and "|<Marker>" when the request has them; the value is the
// XML inside <ActionResult>, or "!<code>" for a 403 error with that code.
type iamStub map[string]string

func (s iamStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		action := r.Form.Get("Action")
		key := action
		for _, p := range []string{"PolicyName", "Marker"} {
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
