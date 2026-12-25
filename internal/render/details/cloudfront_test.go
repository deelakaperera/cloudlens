package details

import (
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	cl "github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

// cfSite is the describe document of a distribution with an S3 and a custom
// origin, an origin group, two behaviors, functions and logging, as
// GetCloudFrontDistributionDescription marshals it.
func cfSite(t *testing.T) string {
	return marshal(t, cl.CloudFrontDistributionDescription{
		Distribution: &types.Distribution{
			Id:                            aws.String("E1ABC"),
			ARN:                           aws.String("arn:aws:cloudfront::000000000000:distribution/E1ABC"),
			DomainName:                    aws.String("d111.cloudfront.net"),
			Status:                        aws.String("InProgress"),
			LastModifiedTime:              aws.Time(time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC)),
			InProgressInvalidationBatches: aws.Int32(2),
			DistributionConfig: &types.DistributionConfig{
				CallerReference:   aws.String("ref-1"),
				Comment:           aws.String("public site"),
				Enabled:           aws.Bool(true),
				PriceClass:        types.PriceClassPriceClass100,
				HttpVersion:       types.HttpVersionHttp2and3,
				IsIPV6Enabled:     aws.Bool(true),
				DefaultRootObject: aws.String("index.html"),
				WebACLId:          aws.String("arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2"),
				Aliases:           &types.Aliases{Quantity: aws.Int32(2), Items: []string{"www.example.com", "example.com"}},
				ViewerCertificate: &types.ViewerCertificate{
					ACMCertificateArn:      aws.String("arn:aws:acm:us-east-1:000000000000:certificate/c-1"),
					SSLSupportMethod:       types.SSLSupportMethodSniOnly,
					MinimumProtocolVersion: types.MinimumProtocolVersionTLSv122021,
				},
				Origins: &types.Origins{Quantity: aws.Int32(2), Items: []types.Origin{
					{
						Id:                    aws.String("s3-site"),
						DomainName:            aws.String("site.s3.us-east-1.amazonaws.com"),
						OriginPath:            aws.String(""),
						S3OriginConfig:        &types.S3OriginConfig{OriginAccessIdentity: aws.String("")},
						OriginAccessControlId: aws.String("E3OAC"),
						ConnectionAttempts:    aws.Int32(3),
						ConnectionTimeout:     aws.Int32(10),
						OriginShield:          &types.OriginShield{Enabled: aws.Bool(true), OriginShieldRegion: aws.String("us-east-1")},
					},
					{
						Id:         aws.String("api"),
						DomainName: aws.String("api.example.com"),
						OriginPath: aws.String("/v1"),
						CustomOriginConfig: &types.CustomOriginConfig{
							HTTPPort:               aws.Int32(80),
							HTTPSPort:              aws.Int32(443),
							OriginProtocolPolicy:   types.OriginProtocolPolicyHttpsOnly,
							OriginSslProtocols:     &types.OriginSslProtocols{Quantity: aws.Int32(1), Items: []types.SslProtocol{types.SslProtocolTLSv12}},
							OriginReadTimeout:      aws.Int32(30),
							OriginKeepaliveTimeout: aws.Int32(5),
						},
						CustomHeaders: &types.CustomHeaders{Quantity: aws.Int32(1), Items: []types.OriginCustomHeader{
							{HeaderName: aws.String("X-Origin-Verify"), HeaderValue: aws.String("s3cr3t-value")},
						}},
					},
				}},
				OriginGroups: &types.OriginGroups{Quantity: aws.Int32(1), Items: []types.OriginGroup{{
					Id:               aws.String("failover"),
					Members:          &types.OriginGroupMembers{Quantity: aws.Int32(2), Items: []types.OriginGroupMember{{OriginId: aws.String("s3-site")}, {OriginId: aws.String("api")}}},
					FailoverCriteria: &types.OriginGroupFailoverCriteria{StatusCodes: &types.StatusCodes{Quantity: aws.Int32(2), Items: []int32{500, 503}}},
				}}},
				DefaultCacheBehavior: &types.DefaultCacheBehavior{
					TargetOriginId:       aws.String("s3-site"),
					ViewerProtocolPolicy: types.ViewerProtocolPolicyRedirectToHttps,
					CachePolicyId:        aws.String("658327ea-f89d-4fab-a63d-7e88639e58f6"),
					Compress:             aws.Bool(true),
					AllowedMethods:       &types.AllowedMethods{Quantity: aws.Int32(2), Items: []types.Method{types.MethodGet, types.MethodHead}},
					FunctionAssociations: &types.FunctionAssociations{Quantity: aws.Int32(1), Items: []types.FunctionAssociation{
						{EventType: types.EventTypeViewerRequest, FunctionARN: aws.String("arn:aws:cloudfront::000000000000:function/add-index")},
					}},
				},
				CacheBehaviors: &types.CacheBehaviors{Quantity: aws.Int32(1), Items: []types.CacheBehavior{{
					PathPattern:          aws.String("/api/*"),
					TargetOriginId:       aws.String("api"),
					ViewerProtocolPolicy: types.ViewerProtocolPolicyHttpsOnly,
					MinTTL:               aws.Int64(0),
					DefaultTTL:           aws.Int64(60),
					MaxTTL:               aws.Int64(300),
					Compress:             aws.Bool(false),
					LambdaFunctionAssociations: &types.LambdaFunctionAssociations{Quantity: aws.Int32(1), Items: []types.LambdaFunctionAssociation{
						{EventType: types.EventTypeOriginRequest, LambdaFunctionARN: aws.String("arn:aws:lambda:us-east-1:000000000000:function:auth-edge:3")},
					}},
				}}},
				CustomErrorResponses: &types.CustomErrorResponses{Quantity: aws.Int32(1), Items: []types.CustomErrorResponse{
					{ErrorCode: aws.Int32(404), ResponseCode: aws.String("200"), ResponsePagePath: aws.String("/index.html"), ErrorCachingMinTTL: aws.Int64(10)},
				}},
				Restrictions: &types.Restrictions{GeoRestriction: &types.GeoRestriction{
					RestrictionType: types.GeoRestrictionTypeWhitelist, Quantity: aws.Int32(2), Items: []string{"US", "CA"},
				}},
				Logging: &types.LoggingConfig{Enabled: aws.Bool(true), Bucket: aws.String("logs.s3.amazonaws.com"), Prefix: aws.String("cf/"), IncludeCookies: aws.Bool(false)},
			},
		},
		Tags: []types.Tag{{Key: aws.String("team"), Value: aws.String("web")}},
	})
}

func TestRenderCloudFrontDistribution(t *testing.T) {
	out := Render("cloudfront", cfSite(t))

	for _, want := range []string{
		"DISTRIBUTION\n",
		"ID                      E1ABC\n",
		"Domain name             d111.cloudfront.net\n",
		"Status                  InProgress\n",
		"Enabled                 yes\n",
		"Comment                 public site\n",
		"Price class             PriceClass_100\n",
		"HTTP versions           http2and3\n",
		"IPv6                    yes\n",
		"Default root object     index.html\n",
		"WAF web ACL             site-acl\n                        arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2\n",
		"Invalidations running   2\n",
		"Last modified           2024-03-01T10:20:30Z\n",
		"ALTERNATE DOMAIN NAMES (2)\n──────────────────────────\nwww.example.com\nexample.com\n",
		"Certificate   ACM arn:aws:acm:us-east-1:000000000000:certificate/c-1\n",
		"SSL support   sni-only\n",
		"Minimum TLS   TLSv1.2_2021\n",
		"ORIGINS (2)\n",
		"Origin s3-site\n",
		"  Domain name             site.s3.us-east-1.amazonaws.com\n",
		"  Type                    S3\n",
		"  Origin access control   E3OAC\n",
		"  Origin Shield           on (us-east-1)\n",
		"  Connection              3 attempts, 10 s timeout\n",
		"Origin api\n",
		"  Path                 /v1\n",
		"  Type                 custom\n",
		"  Protocol             https-only\n",
		"  Ports                HTTP 80, HTTPS 443\n",
		"  TLS to origin        TLSv1.2\n",
		"  Read timeout         30 s\n",
		"  Keep-alive timeout   5 s\n",
		"  Custom headers       X-Origin-Verify\n",
		"ORIGIN GROUPS (1)\n",
		"│ failover │ s3-site, api            │ 500, 503     │",
		"CACHE BEHAVIORS (2)\n",
		"│ Default (*) │ s3-site │ redirect-to-https │ GET,HEAD │ Managed-CachingOptimized │ yes      │ viewer-request add-index     │",
		"│ /api/*      │ api     │ https-only        │          │ legacy, TTL 0/60/300     │ no       │ origin-request λ auth-edge:3 │",
		"CUSTOM ERROR RESPONSES (1)\n",
		"│ 404        │ 200           │ /index.html │ 10          │",
		"Geo restriction   allow: US, CA\n",
		"Standard logs     on\n",
		"Bucket            logs.s3.amazonaws.com\n",
		"Prefix            cf/\n",
		"Include cookies   no\n",
		"TAGS (1)\n",
		"│ team │ web   │",
	} {
		assert.Contains(t, out, want)
	}
	// A custom header value is often a shared secret with the origin.
	assert.NotContains(t, out, "s3cr3t-value")
	// Sections come in this order.
	last := -1
	for _, h := range []string{"DISTRIBUTION", "ALTERNATE DOMAIN NAMES", "VIEWER CERTIFICATE", "ORIGINS", "ORIGIN GROUPS",
		"CACHE BEHAVIORS", "CUSTOM ERROR RESPONSES", "RESTRICTIONS", "LOGGING", "TAGS"} {
		i := strings.Index(out, "\n"+h)
		if h == "DISTRIBUTION" {
			i = strings.Index(out, h)
		}
		assert.Greater(t, i, last, h)
		last = i
	}
}

// A distribution with the defaults: CloudFront certificate, no aliases, no
// path behaviors, logging off, no geo restriction, and tags that failed to
// load. Optional sections are left out; none panics on nil fields.
func TestRenderCloudFrontDistributionSparse(t *testing.T) {
	out := Render("cloudfront", marshal(t, cl.CloudFrontDistributionDescription{
		Distribution: &types.Distribution{
			Id:         aws.String("E2"),
			DomainName: aws.String("d2.cloudfront.net"),
			Status:     aws.String("Deployed"),
			DistributionConfig: &types.DistributionConfig{
				Enabled:           aws.Bool(false),
				Staging:           aws.Bool(true),
				Aliases:           &types.Aliases{Quantity: aws.Int32(0)},
				ViewerCertificate: &types.ViewerCertificate{CloudFrontDefaultCertificate: aws.Bool(true), MinimumProtocolVersion: types.MinimumProtocolVersionTLSv1},
				Origins: &types.Origins{Quantity: aws.Int32(2), Items: []types.Origin{
					{Id: aws.String("o"), DomainName: aws.String("o.example.com")},
					{Id: aws.String("vpc"), DomainName: aws.String("internal-alb.example.com"), VpcOriginConfig: &types.VpcOriginConfig{
						VpcOriginId: aws.String("vo_1"), OriginReadTimeout: aws.Int32(45), OriginKeepaliveTimeout: aws.Int32(15),
					}},
				}},
				DefaultCacheBehavior: &types.DefaultCacheBehavior{
					TargetOriginId:       aws.String("o"),
					ViewerProtocolPolicy: types.ViewerProtocolPolicyAllowAll,
				},
				Restrictions: &types.Restrictions{GeoRestriction: &types.GeoRestriction{RestrictionType: types.GeoRestrictionTypeNone, Quantity: aws.Int32(0)}},
				Logging:      &types.LoggingConfig{Enabled: aws.Bool(false), Bucket: aws.String(""), Prefix: aws.String("")},
			},
		},
		TagsError: "AccessDenied: not allowed",
	}))

	for _, want := range []string{
		"Enabled       no\n",
		"Staging       yes\n",
		"ALTERNATE DOMAIN NAMES (0)\n──────────────────────────\n(none: the distribution is served on its CloudFront domain name only)\n",
		"Certificate   CloudFront default (*.cloudfront.net)\n",
		"Origin o\n  Domain name   o.example.com\n",
		"Origin vpc\n",
		"  Type                 VPC origin\n",
		"  VPC origin           vo_1\n",
		"  Read timeout         45 s\n",
		"  Keep-alive timeout   15 s\n",
		"│ Default (*) │ o      │ allow-all       │         │              │          │           │",
		"Geo restriction   none\n",
		"Standard logs   off\n",
		"TAGS (0)\n",
		"(tags could not be read: AccessDenied: not allowed)\n",
	} {
		assert.Contains(t, out, want)
	}
	for _, absent := range []string{"ORIGIN GROUPS", "CUSTOM ERROR RESPONSES", "Invalidations running", "WAF web ACL", "Bucket"} {
		assert.NotContains(t, out, absent)
	}
}

// The renderer only claims CloudFront documents; anything else falls back
// to the generic rendering.
func TestRenderCloudFrontOtherShape(t *testing.T) {
	out := Render("cloudfront", `{"Id": "E1", "Name": "x"}`)
	assert.NotContains(t, out, "DISTRIBUTION")
	assert.Contains(t, out, "E1")
}

func TestArnName(t *testing.T) {
	for arn, want := range map[string]string{
		"arn:aws:cloudfront::000000000000:function/add-index":        "add-index",
		"arn:aws:lambda:us-east-1:000000000000:function:auth-edge:3": "auth-edge:3",
		"plain": "plain",
		"":      "",
	} {
		assert.Equal(t, want, arnName(arn), arn)
	}
}
