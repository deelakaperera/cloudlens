package details

import (
	"fmt"
	"strings"
)

// iamGroup renders an IAM group describe document (internal/aws
// GetIAMGroupDescription).
func iamGroup(p *page, doc any) bool {
	g := at(doc, "Group")
	if strAt(g, "GroupName") == "" {
		return false
	}

	p.heading(0, "GROUP")
	p.fields(0, []field{
		{"Name", strAt(g, "GroupName")},
		{"ID", strAt(g, "GroupId")},
		{"ARN", strAt(g, "Arn")},
		{"Path", strAt(g, "Path")},
		{"Created", strAt(g, "CreateDate")},
	})

	var users [][]string
	for _, u := range arr(at(doc, "Users")) {
		users = append(users, []string{strAt(u, "UserName"), strAt(u, "UserId"), strAt(u, "Arn"), strAt(u, "CreateDate")})
	}
	p.heading(0, fmt.Sprintf("USERS (%d)", len(users)))
	p.table(0, []string{"Name", "ID", "ARN", "Created"}, users)

	writeAttachedPolicies(p, doc)
	writeInlinePolicies(p, doc)
	return true
}

// iamRole renders the describe document of an IAM role's metadata
// (internal/aws GetIAMRoleDescription).
func iamRole(p *page, doc any) bool {
	r := at(doc, "Role")
	if strAt(r, "RoleName") == "" {
		return false
	}

	lastUsed := joinNonEmpty(strAt(r, "RoleLastUsed", "LastUsedDate"), strAt(r, "RoleLastUsed", "Region"))
	if lastUsed == "" {
		lastUsed = "(no use recorded)"
	}
	session := strAt(r, "MaxSessionDuration")
	if session != "" {
		session += " seconds"
	}
	p.heading(0, "ROLE")
	p.fields(0, []field{
		{"Name", strAt(r, "RoleName")},
		{"ID", strAt(r, "RoleId")},
		{"ARN", strAt(r, "Arn")},
		{"Path", strAt(r, "Path")},
		{"Description", strAt(r, "Description")},
		{"Created", strAt(r, "CreateDate")},
		{"Max session", session},
		{"Last used", lastUsed},
		{"Permissions boundary", firstNonEmpty(strAt(r, "PermissionsBoundary", "PermissionsBoundaryArn"), "(none)")},
	})

	p.heading(0, "TRUST POLICY")
	writePolicyDocument(p, 0, at(r, "AssumeRolePolicyDocument"))
	writeTags(p, at(r, "Tags"))
	return true
}

// iamRolePermissions renders the describe document of what an IAM role allows
// (internal/aws GetIAMRolePermissions).
func iamRolePermissions(p *page, doc any) bool {
	name := strAt(doc, "RoleName")
	if name == "" {
		return false
	}
	p.heading(0, "ROLE PERMISSIONS")
	p.fields(0, []field{{"Role", name}})
	if e := strAt(doc, "PermissionsBoundaryError"); e != "" {
		p.gap()
		p.line(0, "The permissions boundary could not be read: "+e)
		p.line(0, "If the role has one, it can limit what is listed below.")
	} else if arn := strAt(doc, "PermissionsBoundary", "PermissionsBoundaryArn"); arn != "" {
		p.gap()
		p.line(0, "Permissions boundary: "+arn)
		p.line(0, "It can limit what is listed below.")
	}
	writeManagedPolicies(p, doc)
	writeInlinePolicies(p, doc)
	return true
}

// iamPolicy renders the describe document of an IAM policy's metadata
// (internal/aws GetIAMPolicyDescription).
func iamPolicy(p *page, doc any) bool {
	if owner := strAt(doc, "Owner"); owner != "" {
		p.heading(0, "POLICY")
		p.fields(0, []field{
			{"Name", strAt(doc, "PolicyName")},
			{"Type", strAt(doc, "Type")},
			{"Owner", strAt(doc, "OwnerType") + "/" + owner},
		})
		p.gap()
		p.line(0, "An inline policy is part of its owner: it has no ARN, ID, versions, dates or tags.")
		return true
	}

	m := at(doc, "Policy")
	if strAt(m, "Arn") == "" {
		return false
	}
	p.heading(0, "POLICY")
	p.fields(0, []field{
		{"Name", strAt(m, "PolicyName")},
		{"Type", strAt(doc, "Type")},
		{"ARN", strAt(m, "Arn")},
		{"ID", strAt(m, "PolicyId")},
		{"Path", strAt(m, "Path")},
		{"Description", strAt(m, "Description")},
		{"Default version", strAt(m, "DefaultVersionId")},
		{"Attachments", strAt(m, "AttachmentCount")},
		{"Boundary uses", firstNonEmpty(strAt(m, "PermissionsBoundaryUsageCount"), "(not reported)")},
		{"Created", strAt(m, "CreateDate")},
		{"Updated", strAt(m, "UpdateDate")},
	})
	writePolicyEntities(p, "ATTACHED TO", at(doc, "AttachedTo"), strAt(doc, "AttachedToError"))
	if e := strAt(doc, "BoundaryOfError"); e != "" || at(doc, "BoundaryOf") != nil {
		writePolicyEntities(p, "PERMISSIONS BOUNDARY OF", at(doc, "BoundaryOf"), e)
	}
	writeTags(p, at(m, "Tags"))
	return true
}

// writePolicyEntities writes the table of the users, groups and roles that
// use a policy, or errText when they could not be read.
func writePolicyEntities(p *page, title string, entities any, errText string) {
	if errText != "" {
		p.heading(0, title)
		p.line(0, "(could not be read: "+errText+")")
		return
	}
	var rows [][]string
	for _, typ := range []string{"User", "Group", "Role"} {
		for _, e := range arr(at(entities, "Policy"+typ+"s")) {
			rows = append(rows, []string{typ, strAt(e, typ+"Name"), strAt(e, typ+"Id")})
		}
	}
	p.heading(0, fmt.Sprintf("%s (%d)", title, len(rows)))
	p.table(0, []string{"Type", "Name", "ID"}, rows)
}

// iamPolicyDocument renders the describe document of what an IAM policy says
// (internal/aws GetIAMPolicyDocument).
func iamPolicyDocument(p *page, doc any) bool {
	name := strAt(doc, "PolicyName")
	if name == "" {
		return false
	}
	owner := strAt(doc, "Owner")
	if owner != "" {
		owner = strAt(doc, "OwnerType") + "/" + owner
	}
	p.heading(0, "POLICY DOCUMENT")
	p.fields(0, []field{
		{"Policy", name},
		{"Owner", owner},
		{"ARN", strAt(doc, "PolicyArn")},
		{"Default version", strAt(doc, "DefaultVersionId")},
	})
	p.gap()
	writeDescribedPolicy(p, 0, doc)
	return true
}

// writeManagedPolicies writes the ATTACHED MANAGED POLICIES section of an IAM
// describe document whose AttachedPolicies have the document of their default
// version: each of them with its document, or the AttachedPoliciesError.
func writeManagedPolicies(p *page, doc any) {
	const title = "ATTACHED MANAGED POLICIES"
	if e := strAt(doc, "AttachedPoliciesError"); e != "" {
		p.heading(0, title)
		p.line(0, "(could not be read: "+e+")")
		return
	}
	policies := arr(at(doc, "AttachedPolicies"))
	p.heading(0, fmt.Sprintf("%s (%d)", title, len(policies)))
	if len(policies) == 0 {
		p.line(0, "(none)")
	}
	for _, m := range policies {
		p.heading(2, strAt(m, "PolicyName"))
		p.fields(2, []field{
			{"ARN", strAt(m, "PolicyArn")},
			{"Default version", strAt(m, "DefaultVersionId")},
		})
		p.gap()
		writeDescribedPolicy(p, 2, m)
	}
}

// writeDescribedPolicy writes the PolicyDocument of a policy in an IAM
// describe document, or its PolicyDocumentError.
func writeDescribedPolicy(p *page, indent int, policy any) {
	if e := strAt(policy, "PolicyDocumentError"); e != "" {
		p.line(indent, "(document could not be read: "+e+")")
		return
	}
	writePolicyDocument(p, indent, at(policy, "PolicyDocument"))
}

// writeAttachedPolicies writes the ATTACHED MANAGED POLICIES table of an IAM
// describe document: its AttachedPolicies, or its AttachedPoliciesError.
func writeAttachedPolicies(p *page, doc any) {
	const title = "ATTACHED MANAGED POLICIES"
	if e := strAt(doc, "AttachedPoliciesError"); e != "" {
		p.heading(0, title)
		p.line(0, "(could not be read: "+e+")")
		return
	}
	var rows [][]string
	for _, a := range arr(at(doc, "AttachedPolicies")) {
		rows = append(rows, []string{strAt(a, "PolicyName"), strAt(a, "PolicyArn")})
	}
	p.heading(0, fmt.Sprintf("%s (%d)", title, len(rows)))
	p.table(0, []string{"Name", "ARN"}, rows)
}

// writeInlinePolicies writes the INLINE POLICIES section of an IAM describe
// document: each of its InlinePolicies with its document, or its
// InlinePoliciesError.
func writeInlinePolicies(p *page, doc any) {
	const title = "INLINE POLICIES"
	if e := strAt(doc, "InlinePoliciesError"); e != "" {
		p.heading(0, title)
		p.line(0, "(could not be read: "+e+")")
		return
	}
	policies := arr(at(doc, "InlinePolicies"))
	p.heading(0, fmt.Sprintf("%s (%d)", title, len(policies)))
	if len(policies) == 0 {
		p.line(0, "(none)")
	}
	for _, i := range policies {
		p.heading(2, strAt(i, "PolicyName"))
		writeDescribedPolicy(p, 2, i)
	}
}

// writePolicyDocument writes an IAM policy document (identity, resource or
// trust policy): its version and one block per statement. Elements it does
// not know are written as well, so nothing the policy says is left out.
func writePolicyDocument(p *page, indent int, doc any) {
	d := obj(doc)
	if d == nil {
		if isEmpty(doc) {
			p.line(indent, "(no document)")
			return
		}
		p.line(indent, "(not a policy document)")
		p.line(indent, compact(doc))
		return
	}

	var ff []field
	for _, k := range d.keys {
		if k != "Statement" {
			ff = append(ff, field{k, policyValue(d.get(k))})
		}
	}
	p.fields(indent, ff)

	// A single statement may be written without the array.
	stmts := arr(d.get("Statement"))
	if s := obj(d.get("Statement")); s != nil {
		stmts = []any{s}
	}
	if len(stmts) == 0 {
		p.line(indent, "(no statements)")
	}
	for i, s := range stmts {
		p.gap()
		writePolicyStatement(p, indent, i+1, s)
	}
}

// policyElements is the order in which the elements of a statement are
// written; any other element follows.
var policyElements = []string{"Principal", "NotPrincipal", "Action", "NotAction", "Resource", "NotResource", "Condition"}

func writePolicyStatement(p *page, indent, n int, stmt any) {
	s := obj(stmt)
	if s == nil {
		p.line(indent, fmt.Sprintf("Statement %d: %s", n, policyValue(stmt)))
		return
	}
	effect := strAt(s, "Effect")
	if effect == "" {
		effect = "(no effect)"
	}
	title := fmt.Sprintf("Statement %d: %s", n, effect)
	if sid := strAt(s, "Sid"); sid != "" {
		title += " (" + sid + ")"
	}
	p.line(indent, title)

	known := map[string]bool{"Effect": true, "Sid": true}
	var ff []field
	for _, k := range policyElements {
		known[k] = true
		v, ok := s.vals[k]
		if !ok {
			continue
		}
		switch k {
		case "Principal", "NotPrincipal":
			ff = append(ff, field{k, policyPrincipal(v)})
		case "Condition":
			ff = append(ff, field{k, policyCondition(v)})
		default:
			ff = append(ff, field{k, policyValue(v)})
		}
	}
	for _, k := range s.keys {
		if !known[k] {
			ff = append(ff, field{k, policyValue(s.get(k))})
		}
	}
	p.fields(indent+2, ff)
}

// policyPrincipal formats a principal: "*", or one "type: principal" line per
// principal of {"AWS": "arn" | ["arn", ...], "Service": ...}.
func policyPrincipal(v any) string {
	o := obj(v)
	if o == nil || len(o.keys) == 0 {
		return policyValue(v)
	}
	var lines []string
	for _, typ := range o.keys {
		for _, id := range strings.Split(policyValue(o.get(typ)), "\n") {
			lines = append(lines, typ+": "+id)
		}
	}
	return strings.Join(lines, "\n")
}

// policyCondition formats {"operator": {"key": value | [values]}} as one
// "operator  key = value, value" line per key.
func policyCondition(v any) string {
	o := obj(v)
	if o == nil || len(o.keys) == 0 {
		return policyValue(v)
	}
	var lines []string
	for _, op := range o.keys {
		keys := obj(o.get(op))
		if keys == nil || len(keys.keys) == 0 {
			lines = append(lines, op+"  "+compact(o.get(op)))
			continue
		}
		for _, k := range keys.keys {
			vals := strings.ReplaceAll(policyValue(keys.get(k)), "\n", ", ")
			lines = append(lines, op+"  "+k+" = "+vals)
		}
	}
	return strings.Join(lines, "\n")
}

// policyValue formats a policy value: a scalar as text, a list of scalars as
// one line each, anything else as compact JSON. It is never "", which
// page.fields would leave out: an empty value matters in a policy.
func policyValue(v any) string {
	if isScalarList(v) {
		lines := make([]string, len(arr(v)))
		for i, e := range arr(v) {
			lines[i] = policyValue(e)
		}
		return strings.Join(lines, "\n")
	}
	if s := compact(v); s != "" {
		return s
	}
	if v == nil {
		return "null"
	}
	return `""`
}
