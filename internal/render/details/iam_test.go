package details

import (
	"testing"

	"github.com/one2nc/cloudlens/internal"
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

func TestRenderIAMRole(t *testing.T) {
	out := Render("iam:r", `{"Role": {"Arn": "arn:app", "AssumeRolePolicyDocument": {"Statement": [
	    {"Effect": "Allow", "Principal": {"Service": "ec2.amazonaws.com"}, "Action": "sts:AssumeRole"}]},
	  "CreateDate": "2024-05-06T07:08:09Z", "Description": "The app", "MaxSessionDuration": 7200, "Path": "/svc/",
	  "PermissionsBoundary": {"PermissionsBoundaryArn": "arn:b", "PermissionsBoundaryType": "Policy"},
	  "RoleId": "AROA1", "RoleLastUsed": {"LastUsedDate": "2024-06-07T08:09:10Z", "Region": "eu-west-1"},
	  "RoleName": "app", "Tags": [{"Key": "team", "Value": "x"}]}}`)
	assert.Equal(t, `ROLE
────
Name                   app
ID                     AROA1
ARN                    arn:app
Path                   /svc/
Description            The app
Created                2024-05-06T07:08:09Z
Max session            7200 seconds
Last used              2024-06-07T08:09:10Z (eu-west-1)
Permissions boundary   arn:b

TRUST POLICY
────────────
Statement 1: Allow
  Principal   Service: ec2.amazonaws.com
  Action      sts:AssumeRole

TAGS (1)
────────
┌──────┬───────┐
│ Key  │ Value │
├──────┼───────┤
│ team │ x     │
└──────┴───────┘
`, out)

	out = Render("iam:r", `{"Role": {"RoleName": "app", "RoleLastUsed": null, "PermissionsBoundary": null, "Tags": null}}`)
	assert.Contains(t, out, "Last used              (no use recorded)\nPermissions boundary   (none)\n")
	assert.Contains(t, out, "TAGS (0)\n────────\n(none)\n")
}

func TestRenderIAMRolePermissions(t *testing.T) {
	out := Render(internal.RolePermissions, `{"RoleName": "app",
	  "AttachedPolicies": [
	    {"PolicyName": "one", "PolicyArn": "arn:one", "DefaultVersionId": "v3", "PolicyDocument": {"Version": "2012-10-17",
	      "Statement": {"Effect": "Allow", "Action": "s3:Get*", "Resource": "*"}}},
	    {"PolicyName": "two", "PolicyArn": "arn:two", "DefaultVersionId": "", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: no"}],
	  "InlinePolicies": [{"PolicyName": "logs", "PolicyDocument": {"Statement": [{"Effect": "Deny", "Action": "logs:*", "Resource": "*"}]}}]}`)
	assert.Equal(t, `ROLE PERMISSIONS
────────────────
Role   app

ATTACHED MANAGED POLICIES (2)
─────────────────────────────
  one
  ───
  ARN               arn:one
  Default version   v3

  Version   2012-10-17

  Statement 1: Allow
    Action     s3:Get*
    Resource   *

  two
  ───
  ARN   arn:two

  (document could not be read: AccessDenied: no)

INLINE POLICIES (1)
───────────────────
  logs
  ────
  Statement 1: Deny
    Action     logs:*
    Resource   *
`, out)

	out = Render(internal.RolePermissions, `{"RoleName": "app", "AttachedPolicies": null, "AttachedPoliciesError": "AccessDenied: a", "InlinePolicies": []}`)
	assert.Contains(t, out, "ATTACHED MANAGED POLICIES\n─────────────────────────\n(could not be read: AccessDenied: a)\n")
	assert.Contains(t, out, "INLINE POLICIES (0)\n───────────────────\n(none)\n")
}

func TestRenderIAMRolePermissionsBoundary(t *testing.T) {
	out := Render(internal.RolePermissions, `{"RoleName": "app", "PermissionsBoundary": {"PermissionsBoundaryArn": "arn:b"}, "AttachedPolicies": [], "InlinePolicies": []}`)
	assert.Contains(t, out, "Role   app\n\nPermissions boundary: arn:b\nIt can limit what is listed below.\n\nATTACHED")
	out = Render(internal.RolePermissions, `{"RoleName": "app", "PermissionsBoundaryError": "AccessDenied: a", "AttachedPolicies": [], "InlinePolicies": []}`)
	assert.Contains(t, out, "The permissions boundary could not be read: AccessDenied: a\n")
	out = Render(internal.RolePermissions, `{"RoleName": "app", "AttachedPolicies": [], "InlinePolicies": []}`)
	assert.NotContains(t, out, "boundary")
}

func TestRenderIAMPolicy(t *testing.T) {
	out := Render("iam:p", `{"Type": "Customer", "Policy": {"PolicyName": "read", "PolicyId": "ANPA1", "Arn": "arn:read", "Path": "/eng/",
	  "DefaultVersionId": "v2", "AttachmentCount": 2, "PermissionsBoundaryUsageCount": 1, "Description": "Reads",
	  "CreateDate": "2024-05-06T07:08:09Z", "UpdateDate": "2024-06-07T08:09:10Z", "Tags": [{"Key": "team", "Value": "x"}]},
	  "AttachedTo": {"PolicyUsers": [], "PolicyGroups": [{"GroupName": "devs", "GroupId": "AGPA1"}], "PolicyRoles": [{"RoleName": "app", "RoleId": "AROA1"}]},
	  "BoundaryOf": {"PolicyUsers": [{"UserName": "bob", "UserId": "AIDA1"}], "PolicyGroups": [], "PolicyRoles": []}}`)
	assert.Equal(t, `POLICY
──────
Name              read
Type              Customer
ARN               arn:read
ID                ANPA1
Path              /eng/
Description       Reads
Default version   v2
Attachments       2
Boundary uses     1
Created           2024-05-06T07:08:09Z
Updated           2024-06-07T08:09:10Z

ATTACHED TO (2)
───────────────
┌───────┬──────┬───────┐
│ Type  │ Name │ ID    │
├───────┼──────┼───────┤
│ Group │ devs │ AGPA1 │
│ Role  │ app  │ AROA1 │
└───────┴──────┴───────┘

PERMISSIONS BOUNDARY OF (1)
───────────────────────────
┌──────┬──────┬───────┐
│ Type │ Name │ ID    │
├──────┼──────┼───────┤
│ User │ bob  │ AIDA1 │
└──────┴──────┴───────┘

TAGS (1)
────────
┌──────┬───────┐
│ Key  │ Value │
├──────┼───────┤
│ team │ x     │
└──────┴───────┘
`, out)

	out = Render("iam:p", `{"Type": "AWS", "Policy": {"Arn": "arn:read"}, "AttachedTo": null, "AttachedToError": "AccessDenied: a", "BoundaryOfError": "AccessDenied: b"}`)
	assert.Contains(t, out, "ATTACHED TO\n───────────\n(could not be read: AccessDenied: a)\n")
	assert.Contains(t, out, "PERMISSIONS BOUNDARY OF\n───────────────────────\n(could not be read: AccessDenied: b)\n")
	assert.Contains(t, out, "Boundary uses   (not reported)\n")

	out = Render("iam:p", `{"Type": "Inline", "PolicyName": "logs", "OwnerType": "role", "Owner": "app"}`)
	assert.Contains(t, out, "Name    logs\nType    Inline\nOwner   role/app\n")
}

func TestRenderIAMPolicyDocument(t *testing.T) {
	out := Render(internal.PolicyDocument, `{"PolicyName": "read", "PolicyArn": "arn:read", "DefaultVersionId": "v2",
	  "PolicyDocument": {"Statement": {"Effect": "Allow", "Action": "s3:Get*", "Resource": "*"}}}`)
	assert.Equal(t, `POLICY DOCUMENT
───────────────
Policy            read
ARN               arn:read
Default version   v2

Statement 1: Allow
  Action     s3:Get*
  Resource   *
`, out)
	out = Render(internal.PolicyDocument, `{"OwnerType": "user", "Owner": "bob", "PolicyName": "logs", "PolicyDocument": null, "PolicyDocumentError": "AccessDenied: a"}`)
	assert.Contains(t, out, "Policy   logs\nOwner    user/bob\n\n(document could not be read: AccessDenied: a)\n")
}
