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
		if e := strAt(i, "PolicyDocumentError"); e != "" {
			p.line(2, "(document could not be read: "+e+")")
			continue
		}
		writePolicyDocument(p, 2, at(i, "PolicyDocument"))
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
