// Package details renders the JSON of a describe view as readable plain
// text: key fields, tables and tags. Resources with a dedicated renderer get
// a curated page; every other resource gets the generic rendering.
package details

import (
	"strings"

	"github.com/one2nc/cloudlens/internal"
	"github.com/rs/zerolog/log"
)

// renderFunc writes the details of a parsed describe document. It returns
// false when the document does not have the shape it expects; the generic
// rendering is used then.
type renderFunc func(p *page, doc any) bool

// renderers maps a resource name (as passed to the describe view) to its
// dedicated renderer.
var renderers = map[string]renderFunc{
	internal.LowercaseSg:           securityGroups,
	internal.LowercaseVPC:          vpc,
	internal.LowercaseSubnet:       subnet,
	internal.LowercaseEc2:          ec2Instances,
	internal.LowercaseMQ:           mqBroker,
	internal.LowercaseRDS:          rdsInstance,
	internal.LowercaseRDSBackup:    rdsBackup,
	internal.LowercaseCloudFront:   cloudFrontDistribution,
	internal.LowercaseEKS:          eksCluster,
	internal.LowercaseEKSNodegroup: eksNodegroup,
	internal.LowercaseIamGroup:     iamGroup,
	internal.LowercaseIamRole:      iamRole,
	internal.RolePermissions:       iamRolePermissions,
	internal.LowercaseIamPolicy:    iamPolicy,
	internal.PolicyDocument:        iamPolicyDocument,
}

// Render returns the details page of raw, the describe output of resource.
// Text that is not JSON (e.g. an error message) is returned unchanged.
func Render(resource, raw string) (out string) {
	if strings.TrimSpace(raw) == "" {
		return raw
	}
	doc, err := parse(raw)
	if err != nil {
		return raw
	}
	defer func() {
		// A renderer bug must not take the TUI down: show the JSON instead.
		if r := recover(); r != nil {
			log.Error().Msgf("details: rendering %q failed: %v", resource, r)
			out = raw
		}
	}()

	return renderDoc(resource, doc)
}

// NoDetails is the page of a document with nothing to show.
const NoDetails = "(no details)\n"

// renderDoc renders a parsed document with the resource's renderer, or
// generically when there is none or the document has another shape.
func renderDoc(resource string, doc any) string {
	var p page
	if f := lookup(resource); f != nil && f(&p, doc) {
		return p.String()
	}
	p = page{}
	generic(&p, doc)
	if strings.TrimSpace(p.b.String()) == "" {
		return NoDetails
	}
	return p.String()
}

func lookup(resource string) renderFunc {
	if f, ok := renderers[resource]; ok {
		return f
	}
	return renderers[strings.ToLower(resource)]
}
