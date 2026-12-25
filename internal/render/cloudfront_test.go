package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestCloudFrontRender(t *testing.T) {
	var cf CloudFront
	r := NewRow(11)
	err := cf.Render(aws.CloudFrontDistributionResp{
		Id: "E1ABC", DomainName: "d111.cloudfront.net",
		Aliases:     []string{"www.example.com", "example.com", "cdn.example.com"},
		Origins:     []string{"site.s3.us-east-1.amazonaws.com"},
		Status:      "Deployed",
		Enabled:     true,
		PriceClass:  "PriceClass_100",
		HttpVersion: "http2and3",
		WebACLId:    "arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2",
		Comment:     "public site", LastModified: "2024-03-01 10:20:30",
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "E1ABC", r.ID, "row ID is the distribution ID")
	assert.Equal(t, Fields{"E1ABC", "d111.cloudfront.net", "www.example.com (+2)", "site.s3.us-east-1.amazonaws.com",
		"Deployed", "yes", "100", "http2and3", "site-acl", "public site", "2024-03-01 10:20:30"}, r.Fields)

	h := cf.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"ID", "Domain-Name", "Aliases", "Origins", "Status", "Enabled", "Price-Class", "HTTP", "WAF", "Comment", "Last-Modified"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	// The highlighted letter of each sortable column is its sort key.
	for name, key := range map[string]byte{"ID": 'I', "Domain-Name": 'N', "Aliases": 'A', "Origins": 'O', "Status": 'S', "Comment": 'm', "Last-Modified": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

func TestCloudFrontRenderSparse(t *testing.T) {
	var cf CloudFront
	r := NewRow(11)
	assert.Nil(t, cf.Render(aws.CloudFrontDistributionResp{Id: "E2"}, "", &r))
	assert.Equal(t, Fields{"E2", "", "", "", "", "no", "", "", "", "", ""}, r.Fields)

	r = NewRow(11)
	assert.Nil(t, cf.Render(aws.CloudFrontDistributionResp{
		Id: "E3", Status: "InProgress", Staging: true, PriceClass: "PriceClass_All",
		Aliases: []string{"a.example.com"}, Origins: []string{"o1.example.com", "o2.example.com"},
		WebACLId: "473e64fd-f30b-4765-81a0-62ad96dd167a",
	}, "", &r))
	assert.Equal(t, "a.example.com", r.Fields[2])
	assert.Equal(t, "o1.example.com (+1)", r.Fields[3])
	assert.Equal(t, "InProgress (staging)", r.Fields[4])
	assert.Equal(t, "All", r.Fields[6])
	assert.Equal(t, "473e64fd-f30b-4765-81a0-62ad96dd167a", r.Fields[8], "a WAF Classic ID is shown as is")
}

func TestCloudFrontRenderWrongType(t *testing.T) {
	var cf CloudFront
	r := NewRow(11)
	assert.EqualError(t, cf.Render("x", "", &r), "expected aws.CloudFrontDistributionResp, but got string")
}
