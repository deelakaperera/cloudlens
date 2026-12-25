package details

import (
	"fmt"
	"strings"

	"github.com/one2nc/cloudlens/internal/aws"
)

// cloudFrontManagedCachePolicies names the AWS managed cache policies whose
// IDs are fixed and documented.
var cloudFrontManagedCachePolicies = map[string]string{
	"658327ea-f89d-4fab-a63d-7e88639e58f6": "Managed-CachingOptimized",
	"4135ea2d-6df8-44a3-9df3-4b5a84be39ad": "Managed-CachingDisabled",
	"b2884449-e4de-46a7-ac36-70bc7f1ddd6d": "Managed-CachingOptimizedForUncompressedObjects",
}

// cloudFrontDistribution renders a CloudFront distribution describe document
// (aws.CloudFrontDistributionDescription): the JSON of an aws-sdk-go-v2
// types.Distribution plus Tags. A plain types.Distribution renders too.
func cloudFrontDistribution(p *page, doc any) bool {
	d := obj(doc)
	if d == nil || strAt(d, "Id") == "" || obj(at(d, "DistributionConfig")) == nil {
		return false
	}
	c := at(d, "DistributionConfig")

	staging := ""
	if strAt(c, "Staging") == "true" {
		staging = "yes"
	}
	p.heading(0, "DISTRIBUTION")
	p.fields(0, []field{
		{"ID", strAt(d, "Id")},
		{"Domain name", strAt(d, "DomainName")},
		{"Status", strAt(d, "Status")},
		{"Enabled", yesNo(strAt(c, "Enabled"))},
		{"Comment", strAt(c, "Comment")},
		{"Staging", staging},
		{"Continuous deployment", strAt(c, "ContinuousDeploymentPolicyId")},
		{"Price class", strAt(c, "PriceClass")},
		{"HTTP versions", strAt(c, "HttpVersion")},
		{"IPv6", yesNo(strAt(c, "IsIPV6Enabled"))},
		{"Default root object", strAt(c, "DefaultRootObject")},
		{"WAF web ACL", cloudFrontWebACL(strAt(c, "WebACLId"))},
		{"Invalidations running", nonZero(strAt(d, "InProgressInvalidationBatches"))},
		{"Last modified", strAt(d, "LastModifiedTime")},
		{"ARN", strAt(d, "ARN")},
	})

	aliases := strs(at(c, "Aliases", "Items"))
	p.heading(0, fmt.Sprintf("ALTERNATE DOMAIN NAMES (%d)", len(aliases)))
	if len(aliases) == 0 {
		p.line(0, "(none: the distribution is served on its CloudFront domain name only)")
	}
	for _, a := range aliases {
		p.line(0, a)
	}

	section(p, "VIEWER CERTIFICATE", []field{
		{"Certificate", cloudFrontCertificate(at(c, "ViewerCertificate"))},
		{"SSL support", strAt(c, "ViewerCertificate", "SSLSupportMethod")},
		{"Minimum TLS", strAt(c, "ViewerCertificate", "MinimumProtocolVersion")},
	})

	origins := arr(at(c, "Origins", "Items"))
	p.heading(0, fmt.Sprintf("ORIGINS (%d)", len(origins)))
	if len(origins) == 0 {
		p.line(0, "(none)")
	}
	for i, o := range origins {
		if i > 0 {
			p.gap()
		}
		writeCloudFrontOrigin(p, o)
	}

	if groups := arr(at(c, "OriginGroups", "Items")); len(groups) > 0 {
		var rows [][]string
		for _, g := range groups {
			var members []string
			for _, m := range arr(at(g, "Members", "Items")) {
				members = append(members, strAt(m, "OriginId"))
			}
			rows = append(rows, []string{
				strAt(g, "Id"),
				strings.Join(members, ", "),
				strings.Join(strs(at(g, "FailoverCriteria", "StatusCodes", "Items")), ", "),
			})
		}
		p.heading(0, fmt.Sprintf("ORIGIN GROUPS (%d)", len(rows)))
		p.table(0, []string{"ID", "Members (primary first)", "Fail over on"}, rows)
	}

	var behaviors [][]string
	if def := at(c, "DefaultCacheBehavior"); obj(def) != nil {
		behaviors = append(behaviors, cloudFrontBehaviorRow("Default (*)", def))
	}
	for _, b := range arr(at(c, "CacheBehaviors", "Items")) {
		behaviors = append(behaviors, cloudFrontBehaviorRow(strAt(b, "PathPattern"), b))
	}
	p.heading(0, fmt.Sprintf("CACHE BEHAVIORS (%d)", len(behaviors)))
	p.table(0, []string{"Path", "Origin", "Viewer protocol", "Methods", "Cache policy", "Compress", "Functions"}, behaviors)

	if errs := arr(at(c, "CustomErrorResponses", "Items")); len(errs) > 0 {
		var rows [][]string
		for _, e := range errs {
			rows = append(rows, []string{
				strAt(e, "ErrorCode"),
				strAt(e, "ResponseCode"),
				strAt(e, "ResponsePagePath"),
				strAt(e, "ErrorCachingMinTTL"),
			})
		}
		p.heading(0, fmt.Sprintf("CUSTOM ERROR RESPONSES (%d)", len(rows)))
		p.table(0, []string{"Error code", "Response code", "Page", "Min TTL (s)"}, rows)
	}

	section(p, "RESTRICTIONS", []field{
		{"Geo restriction", cloudFrontGeo(at(c, "Restrictions", "GeoRestriction"))},
	})

	logging := at(c, "Logging")
	if obj(logging) != nil {
		p.heading(0, "LOGGING")
		if strAt(logging, "Enabled") == "true" {
			p.fields(0, []field{
				{"Standard logs", "on"},
				{"Bucket", strAt(logging, "Bucket")},
				{"Prefix", strAt(logging, "Prefix")},
				{"Include cookies", yesNo(strAt(logging, "IncludeCookies"))},
			})
		} else {
			p.fields(0, []field{{"Standard logs", "off"}})
		}
	}

	writeTags(p, at(d, "Tags"))
	if e := strAt(d, "TagsError"); e != "" {
		p.line(0, "(tags could not be read: "+e+")")
	}
	return true
}

// writeCloudFrontOrigin writes one origin: its ID, then its fields. Custom
// header values are left out: origins often use them as a shared secret.
func writeCloudFrontOrigin(p *page, o any) {
	custom := at(o, "CustomOriginConfig")
	kind := "custom"
	switch {
	case obj(at(o, "S3OriginConfig")) != nil:
		kind = "S3"
	case obj(at(o, "VpcOriginConfig")) != nil:
		kind = "VPC origin"
	case obj(custom) == nil:
		kind = ""
	}

	ports := ""
	if obj(custom) != nil {
		ports = joinNonEmptyWith(", ",
			prefixed("HTTP ", strAt(custom, "HTTPPort")),
			prefixed("HTTPS ", strAt(custom, "HTTPSPort")))
	}
	var headers []string
	for _, h := range arr(at(o, "CustomHeaders", "Items")) {
		headers = append(headers, strAt(h, "HeaderName"))
	}
	shield := ""
	if strAt(o, "OriginShield", "Enabled") == "true" {
		shield = joinNonEmpty("on", strAt(o, "OriginShield", "OriginShieldRegion"))
	}

	p.line(0, "Origin "+strAt(o, "Id"))
	p.fields(2, []field{
		{"Domain name", strAt(o, "DomainName")},
		{"Path", strAt(o, "OriginPath")},
		{"Type", kind},
		{"Protocol", strAt(custom, "OriginProtocolPolicy")},
		{"Ports", ports},
		{"TLS to origin", strings.Join(strs(at(custom, "OriginSslProtocols", "Items")), ", ")},
		{"Origin access control", strAt(o, "OriginAccessControlId")},
		{"Origin access identity", strAt(o, "S3OriginConfig", "OriginAccessIdentity")},
		{"VPC origin", strAt(o, "VpcOriginConfig", "VpcOriginId")},
		{"Origin Shield", shield},
		{"Connection", cloudFrontConnection(strAt(o, "ConnectionAttempts"), strAt(o, "ConnectionTimeout"))},
		{"Read timeout", seconds(firstNonEmpty(strAt(custom, "OriginReadTimeout"), strAt(o, "S3OriginConfig", "OriginReadTimeout"),
			strAt(o, "VpcOriginConfig", "OriginReadTimeout")))},
		{"Keep-alive timeout", seconds(firstNonEmpty(strAt(custom, "OriginKeepaliveTimeout"), strAt(o, "VpcOriginConfig", "OriginKeepaliveTimeout")))},
		{"Custom headers", strings.Join(headers, ", ")},
	})
}

// cloudFrontBehaviorRow is a CACHE BEHAVIORS row of a default or path
// cache behavior.
func cloudFrontBehaviorRow(path string, b any) []string {
	policy := strAt(b, "CachePolicyId")
	if name, ok := cloudFrontManagedCachePolicies[policy]; ok {
		policy = name
	}
	if policy == "" && (strAt(b, "MinTTL") != "" || strAt(b, "DefaultTTL") != "" || strAt(b, "MaxTTL") != "") {
		policy = fmt.Sprintf("legacy, TTL %s/%s/%s", firstNonEmpty(strAt(b, "MinTTL"), "-"),
			firstNonEmpty(strAt(b, "DefaultTTL"), "-"), firstNonEmpty(strAt(b, "MaxTTL"), "-"))
	}
	var fns []string
	for _, f := range arr(at(b, "FunctionAssociations", "Items")) {
		fns = append(fns, strAt(f, "EventType")+" "+arnName(strAt(f, "FunctionARN")))
	}
	for _, f := range arr(at(b, "LambdaFunctionAssociations", "Items")) {
		fns = append(fns, strAt(f, "EventType")+" λ "+arnName(strAt(f, "LambdaFunctionARN")))
	}
	return []string{
		path,
		strAt(b, "TargetOriginId"),
		strAt(b, "ViewerProtocolPolicy"),
		strings.Join(strs(at(b, "AllowedMethods", "Items")), ","),
		policy,
		yesNo(strAt(b, "Compress")),
		strings.Join(fns, "; "),
	}
}

// cloudFrontCertificate names the viewer certificate.
func cloudFrontCertificate(vc any) string {
	switch {
	case obj(vc) == nil:
		return ""
	case strAt(vc, "ACMCertificateArn") != "":
		return "ACM " + strAt(vc, "ACMCertificateArn")
	case strAt(vc, "IAMCertificateId") != "":
		return "IAM " + strAt(vc, "IAMCertificateId")
	case strAt(vc, "CloudFrontDefaultCertificate") == "true":
		return "CloudFront default (*.cloudfront.net)"
	}
	return strAt(vc, "Certificate")
}

// cloudFrontGeo describes a geo restriction: "none", "allow: US, CA" or
// "block: RU".
func cloudFrontGeo(g any) string {
	t := strAt(g, "RestrictionType")
	countries := strings.Join(strs(at(g, "Items")), ", ")
	switch t {
	case "whitelist":
		t = "allow"
	case "blacklist":
		t = "block"
	}
	if countries == "" {
		return t
	}
	return t + ": " + countries
}

// cloudFrontWebACL shows the name of a WAF (v2) web ACL with its ARN.
func cloudFrontWebACL(id string) string {
	if name := aws.WebACLName(id); name != id {
		return name + "\n" + id
	}
	return id
}

func cloudFrontConnection(attempts, timeout string) string {
	return joinNonEmptyWith(", ", suffixed(attempts, " attempts"), suffixed(timeout, " s timeout"))
}

// arnName is the last part of an ARN: the name (and version) of a function.
func arnName(arn string) string {
	if i := strings.LastIndexAny(arn, ":/"); i >= 0 && i+1 < len(arn) {
		// A Lambda@Edge ARN ends in ":<function>:<version>".
		if j := strings.LastIndex(arn[:i], ":function:"); j >= 0 {
			return arn[j+len(":function:"):]
		}
		return arn[i+1:]
	}
	return arn
}

func seconds(v string) string {
	return suffixed(v, " s")
}

func prefixed(prefix, v string) string {
	if v == "" {
		return ""
	}
	return prefix + v
}

func suffixed(v, suffix string) string {
	if v == "" {
		return ""
	}
	return v + suffix
}

func joinNonEmptyWith(sep string, ss ...string) string {
	var out []string
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return strings.Join(out, sep)
}
