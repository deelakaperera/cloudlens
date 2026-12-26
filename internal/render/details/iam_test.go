package details

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRenderIAMGroup(t *testing.T) {
	out := Render("iam:g", `{
  "Group": {"Arn": "arn:aws:iam::000000000000:group/eng/devs", "CreateDate": "2024-05-06T07:08:09Z", "GroupId": "AGPA1", "GroupName": "devs", "Path": "/eng/"},
  "Users": [{"Arn": "arn:alice", "CreateDate": "2024-01-02T03:04:05Z", "Path": "/", "UserId": "AIDA1", "UserName": "alice", "Tags": null}],
  "AttachedPolicies": [{"PolicyArn": "arn:aws:iam::aws:policy/ReadOnlyAccess", "PolicyName": "ReadOnlyAccess"}],
  "InlinePolicies": [
    {"PolicyName": "logs", "PolicyDocument": {"Version": "2012-10-17", "Statement": [
      {"Sid": "Read", "Effect": "Allow", "Action": ["logs:Get*", "logs:List*"], "Resource": "*"},
      {"Effect": "Deny", "NotAction": "iam:*", "Resource": []}]}},
    {"PolicyName": "secret", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: no"}
  ]
}`)
	assert.Equal(t, `GROUP
─────
Name      devs
ID        AGPA1
ARN       arn:aws:iam::000000000000:group/eng/devs
Path      /eng/
Created   2024-05-06T07:08:09Z

USERS (1)
─────────
┌───────┬───────┬───────────┬──────────────────────┐
│ Name  │ ID    │ ARN       │ Created              │
├───────┼───────┼───────────┼──────────────────────┤
│ alice │ AIDA1 │ arn:alice │ 2024-01-02T03:04:05Z │
└───────┴───────┴───────────┴──────────────────────┘

ATTACHED MANAGED POLICIES (1)
─────────────────────────────
┌────────────────┬────────────────────────────────────────┐
│ Name           │ ARN                                    │
├────────────────┼────────────────────────────────────────┤
│ ReadOnlyAccess │ arn:aws:iam::aws:policy/ReadOnlyAccess │
└────────────────┴────────────────────────────────────────┘

INLINE POLICIES (2)
───────────────────
  logs
  ────
  Version   2012-10-17

  Statement 1: Allow (Read)
    Action     logs:Get*
               logs:List*
    Resource   *

  Statement 2: Deny
    NotAction   iam:*
    Resource    []

  secret
  ──────
  (document could not be read: AccessDenied: no)
`, out)
}

func TestRenderIAMGroupEmptyAndDenied(t *testing.T) {
	out := Render("iam:g", `{"Group": {"GroupName": "devs"}, "Users": [], "AttachedPolicies": [], "InlinePolicies": []}`)
	assert.Contains(t, out, "USERS (0)\n─────────\n(none)\n")
	assert.Contains(t, out, "ATTACHED MANAGED POLICIES (0)\n─────────────────────────────\n(none)\n")
	assert.Contains(t, out, "INLINE POLICIES (0)\n───────────────────\n(none)\n")

	out = Render("iam:g", `{"Group": {"GroupName": "devs"}, "Users": [],
		"AttachedPolicies": null, "AttachedPoliciesError": "AccessDenied: a",
		"InlinePolicies": null, "InlinePoliciesError": "AccessDenied: i"}`)
	assert.Contains(t, out, "ATTACHED MANAGED POLICIES\n─────────────────────────\n(could not be read: AccessDenied: a)\n")
	assert.Contains(t, out, "INLINE POLICIES\n───────────────\n(could not be read: AccessDenied: i)\n")
}

func TestWritePolicyDocument(t *testing.T) {
	uu := map[string]struct{ doc, want string }{
		"trust_policy_single_statement": {
			`{"Statement": {"Effect": "Allow", "Principal": {"Service": ["ec2.amazonaws.com", "lambda.amazonaws.com"], "AWS": "123"},
			  "Action": "sts:AssumeRole", "Condition": {"StringEquals": {"sts:ExternalId": ["a", "b"], "aws:x": ""}, "Bool": {"aws:MultiFactorAuthPresent": true}}}}`,
			`Statement 1: Allow
  Principal   Service: ec2.amazonaws.com
              Service: lambda.amazonaws.com
              AWS: 123
  Action      sts:AssumeRole
  Condition   StringEquals  sts:ExternalId = a, b
              StringEquals  aws:x = ""
              Bool  aws:MultiFactorAuthPresent = true
`},
		"any_principal": {`{"Statement": [{"Effect": "Allow", "Principal": "*"}]}`, "Statement 1: Allow\n  Principal   *\n"},
		"unknown_elements_are_kept": {
			`{"Id": "x", "Statement": [{"Action": "", "New": {"a": 1}}, 7]}`,
			"Id   x\n\nStatement 1: (no effect)\n  Action   \"\"\n  New      {\"a\":1}\n\nStatement 2: 7\n"},
		"no_statements": {`{"Version": "2012-10-17"}`, "Version   2012-10-17\n(no statements)\n"},
		"null":          {`null`, "(no document)\n"},
		"text":          {`"a b"`, "(not a policy document)\na b\n"},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			var p page
			writePolicyDocument(&p, 0, mustParse(t, u.doc))
			assert.Equal(t, u.want, p.String())
		})
	}
}

func TestRenderIAMGroupOtherShape(t *testing.T) {
	assert.Equal(t, "a   b\n", Render("iam:g", `{"a": "b"}`))
}
