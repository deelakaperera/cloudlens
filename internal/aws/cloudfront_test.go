package aws

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// cfStub answers the CloudFront REST-XML API with canned XML.
//   - pages maps the Marker of a ListDistributions request ("" for the
//     first) to the page; a page whose items start with "!" answers with that
//     error code instead.
//   - dists maps a distribution ID to the inner XML of its <Distribution>.
//   - tags maps a resource ARN to the inner XML of its <Tags>; "!" + code
//     answers with that error.
//
// It records each request and the region it was signed for.
type cfStub struct {
	pages map[string]cfPage
	dists map[string]string
	tags  map[string]string

	mx       sync.Mutex
	requests []cfRequest
}

type cfPage struct {
	items     string
	next      string
	truncated bool
}

type cfRequest struct {
	path    string
	query   url.Values
	signing string
}

const cfNS = `xmlns="http://cloudfront.amazonaws.com/doc/2020-05-31/"`

func (s *cfStub) config(t *testing.T, region string) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mx.Lock()
		s.requests = append(s.requests, cfRequest{path: r.URL.Path, query: r.URL.Query(), signing: signingRegion(r)})
		s.mx.Unlock()
		w.Header().Set("Content-Type", "text/xml")

		switch {
		case r.URL.Path == "/2020-05-31/distribution":
			pg, ok := s.pages[r.URL.Query().Get("Marker")]
			if !ok {
				cfError(w, http.StatusBadRequest, "InvalidArgument")
				return
			}
			if strings.HasPrefix(pg.items, "!") {
				cfError(w, http.StatusInternalServerError, pg.items[1:])
				return
			}
			next := ""
			if pg.next != "" {
				next = "<NextMarker>" + pg.next + "</NextMarker>"
			}
			trunc := "false"
			if pg.truncated {
				trunc = "true"
			}
			_, _ = w.Write([]byte(`<?xml version="1.0"?><DistributionList ` + cfNS + `><Marker>` + r.URL.Query().Get("Marker") +
				`</Marker>` + next + `<MaxItems>100</MaxItems><IsTruncated>` + trunc + `</IsTruncated><Quantity>1</Quantity><Items>` +
				pg.items + `</Items></DistributionList>`))
		case strings.HasPrefix(r.URL.Path, "/2020-05-31/distribution/"):
			body, ok := s.dists[strings.TrimPrefix(r.URL.Path, "/2020-05-31/distribution/")]
			if !ok {
				cfError(w, http.StatusNotFound, "NoSuchDistribution")
				return
			}
			w.Header().Set("ETag", "E2QWRUHAPOMQZL")
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Distribution ` + cfNS + `>` + body + `</Distribution>`))
		case r.URL.Path == "/2020-05-31/tagging":
			body, ok := s.tags[r.URL.Query().Get("Resource")]
			if !ok {
				body = "<Items></Items>"
			}
			if strings.HasPrefix(body, "!") {
				cfError(w, http.StatusForbidden, body[1:])
				return
			}
			_, _ = w.Write([]byte(`<?xml version="1.0"?><Tags ` + cfNS + `>` + body + `</Tags>`))
		default:
			cfError(w, http.StatusBadRequest, "InvalidAction")
		}
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:           region,
		Credentials:      credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint:     aws.String(srv.URL),
		RetryMaxAttempts: 1,
	}
}

// signingRegion is the region of the SigV4 credential scope of a request.
func signingRegion(r *http.Request) string {
	auth := r.Header.Get("Authorization")
	i := strings.Index(auth, "Credential=")
	if i < 0 {
		return ""
	}
	parts := strings.Split(strings.SplitN(auth[i+len("Credential="):], ",", 2)[0], "/")
	if len(parts) < 3 {
		return ""
	}
	return parts[2]
}

func cfError(w http.ResponseWriter, status int, code string) {
	w.WriteHeader(status)
	_, _ = w.Write([]byte(`<?xml version="1.0"?><ErrorResponse ` + cfNS + `><Error><Type>Sender</Type><Code>` + code +
		`</Code><Message>stub: ` + code + `</Message></Error><RequestId>r-1</RequestId></ErrorResponse>`))
}

const cfSummaryFull = `<DistributionSummary>
<Id>E1ABC</Id><ARN>arn:aws:cloudfront::000000000000:distribution/E1ABC</ARN><Status>Deployed</Status>
<LastModifiedTime>2024-03-01T10:20:30Z</LastModifiedTime><DomainName>d111.cloudfront.net</DomainName>
<Aliases><Quantity>2</Quantity><Items><CNAME>www.example.com</CNAME><CNAME>example.com</CNAME></Items></Aliases>
<Origins><Quantity>2</Quantity><Items>
<Origin><Id>s3</Id><DomainName>site.s3.us-east-1.amazonaws.com</DomainName><S3OriginConfig><OriginAccessIdentity></OriginAccessIdentity></S3OriginConfig></Origin>
<Origin><Id>api</Id><DomainName>api.example.com</DomainName></Origin>
</Items></Origins>
<Comment>public site</Comment><PriceClass>PriceClass_100</PriceClass><Enabled>true</Enabled>
<WebACLId>arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2</WebACLId>
<HttpVersion>http2and3</HttpVersion><IsIPV6Enabled>true</IsIPV6Enabled><Staging>false</Staging>
</DistributionSummary>`

func TestGetCloudFrontDistributions(t *testing.T) {
	s := &cfStub{pages: map[string]cfPage{
		"":      {items: cfSummaryFull, next: "E1ABC", truncated: true},
		"E1ABC": {items: `<DistributionSummary><Id>E2BARE</Id></DistributionSummary>`},
	}}
	dists, err := GetCloudFrontDistributions(s.config(t, "ap-south-1"))
	require.NoError(t, err)
	require.Len(t, dists, 2)

	assert.Equal(t, CloudFrontDistributionResp{
		Id:           "E1ABC",
		ARN:          "arn:aws:cloudfront::000000000000:distribution/E1ABC",
		DomainName:   "d111.cloudfront.net",
		Aliases:      []string{"www.example.com", "example.com"},
		Origins:      []string{"site.s3.us-east-1.amazonaws.com", "api.example.com"},
		Status:       "Deployed",
		Enabled:      true,
		PriceClass:   "PriceClass_100",
		HttpVersion:  "http2and3",
		WebACLId:     "arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2",
		Comment:      "public site",
		LastModified: time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC).Local().Format("2006-01-02 15:04:05"),
	}, dists[0])
	// A summary with nothing but an ID (nil pointers everywhere) gives empty fields.
	assert.Equal(t, CloudFrontDistributionResp{Id: "E2BARE"}, dists[1])

	require.Len(t, s.requests, 2)
	assert.Equal(t, "", s.requests[0].query.Get("Marker"))
	assert.Equal(t, "E1ABC", s.requests[1].query.Get("Marker"))
	for _, r := range s.requests {
		assert.Equal(t, "100", r.query.Get("MaxItems"))
	}
}

// CloudFront is global: whichever region is selected, the API is called
// (and signed) in us-east-1, or cn-northwest-1 in the China partition.
func TestCloudFrontRegionPinned(t *testing.T) {
	for region, want := range map[string]string{
		"ap-south-1":     "us-east-1",
		"us-east-1":      "us-east-1",
		"eu-west-3":      "us-east-1",
		"cn-north-1":     "cn-northwest-1",
		"cn-northwest-1": "cn-northwest-1",
	} {
		assert.Equal(t, want, CloudFrontAPIRegion(region), region)

		s := &cfStub{pages: map[string]cfPage{"": {items: cfSummaryFull}}}
		dists, err := GetCloudFrontDistributions(s.config(t, region))
		require.NoError(t, err, region)
		assert.Len(t, dists, 1, region)
		require.Len(t, s.requests, 1)
		assert.Equal(t, want, s.requests[0].signing, region)
	}
}

func TestGetCloudFrontDistributionsStops(t *testing.T) {
	// IsTruncated false ends the list even when a NextMarker is sent.
	s := &cfStub{pages: map[string]cfPage{"": {items: cfSummaryFull, next: "E1ABC"}}}
	dists, err := GetCloudFrontDistributions(s.config(t, "us-east-1"))
	require.NoError(t, err)
	assert.Len(t, dists, 1)
	assert.Len(t, s.requests, 1)

	// A marker that does not move does not loop.
	s = &cfStub{pages: map[string]cfPage{
		"":   {items: cfSummaryFull, next: "E1", truncated: true},
		"E1": {items: `<DistributionSummary><Id>E2</Id></DistributionSummary>`, next: "E1", truncated: true},
	}}
	dists, err = GetCloudFrontDistributions(s.config(t, "us-east-1"))
	require.NoError(t, err)
	assert.Len(t, dists, 2)
	assert.Len(t, s.requests, 2)
}

func TestGetCloudFrontDistributionsPageFails(t *testing.T) {
	for name, pages := range map[string]map[string]cfPage{
		"first page":  {"": {items: "!AccessDenied"}},
		"second page": {"": {items: cfSummaryFull, next: "E1ABC", truncated: true}, "E1ABC": {items: "!ServiceUnavailable"}},
	} {
		s := &cfStub{pages: pages}
		dists, err := GetCloudFrontDistributions(s.config(t, "us-east-1"))
		assert.Error(t, err, name)
		assert.Nil(t, dists, name)
	}
}

const cfDistributionXML = `<Id>E1ABC</Id><ARN>arn:aws:cloudfront::000000000000:distribution/E1ABC</ARN><Status>Deployed</Status>
<LastModifiedTime>2024-03-01T10:20:30Z</LastModifiedTime><InProgressInvalidationBatches>0</InProgressInvalidationBatches>
<DomainName>d111.cloudfront.net</DomainName>
<DistributionConfig><CallerReference>ref-1</CallerReference>
<Aliases><Quantity>1</Quantity><Items><CNAME>www.example.com</CNAME></Items></Aliases>
<Origins><Quantity>1</Quantity><Items><Origin><Id>s3</Id><DomainName>site.s3.us-east-1.amazonaws.com</DomainName>
<S3OriginConfig><OriginAccessIdentity></OriginAccessIdentity></S3OriginConfig><OriginAccessControlId>E3OAC</OriginAccessControlId></Origin></Items></Origins>
<DefaultCacheBehavior><TargetOriginId>s3</TargetOriginId><ViewerProtocolPolicy>redirect-to-https</ViewerProtocolPolicy>
<CachePolicyId>658327ea-f89d-4fab-a63d-7e88639e58f6</CachePolicyId></DefaultCacheBehavior>
<Comment>public site</Comment><Enabled>true</Enabled></DistributionConfig>`

func TestGetCloudFrontDistributionDescription(t *testing.T) {
	arn := "arn:aws:cloudfront::000000000000:distribution/E1ABC"
	s := &cfStub{
		dists: map[string]string{"E1ABC": cfDistributionXML},
		tags:  map[string]string{arn: `<Items><Tag><Key>team</Key><Value>web</Value></Tag></Items>`},
	}
	cfg := s.config(t, "eu-west-1")
	raw, err := GetCloudFrontDistributionDescription(cfg, "E1ABC")
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	assert.Equal(t, "E1ABC", doc["Id"])
	assert.Equal(t, "d111.cloudfront.net", doc["DomainName"])
	assert.Equal(t, "www.example.com", doc["DistributionConfig"].(map[string]any)["Aliases"].(map[string]any)["Items"].([]any)[0])
	assert.Equal(t, []any{map[string]any{"Key": "team", "Value": "web"}}, doc["Tags"])
	assert.NotContains(t, doc, "TagsError")
	assert.NotContains(t, doc, "ResultMetadata")

	require.Len(t, s.requests, 2)
	assert.Equal(t, arn, s.requests[1].query.Get("Resource"))
	for _, r := range s.requests {
		assert.Equal(t, "us-east-1", r.signing)
	}
}

func TestGetCloudFrontDistributionDescriptionTags(t *testing.T) {
	arn := "arn:aws:cloudfront::000000000000:distribution/E1ABC"

	// No tags: an empty list, not null.
	s := &cfStub{dists: map[string]string{"E1ABC": cfDistributionXML}}
	raw, err := GetCloudFrontDistributionDescription(s.config(t, "us-east-1"), "E1ABC")
	require.NoError(t, err)
	assert.Contains(t, raw, `"Tags": []`)

	// A failed tag lookup keeps the distribution and says why there are no tags.
	s = &cfStub{dists: map[string]string{"E1ABC": cfDistributionXML}, tags: map[string]string{arn: "!AccessDenied"}}
	raw, err = GetCloudFrontDistributionDescription(s.config(t, "us-east-1"), "E1ABC")
	require.NoError(t, err)
	assert.Contains(t, raw, `"Id": "E1ABC"`)
	assert.Contains(t, raw, `"TagsError": `)
	assert.Contains(t, raw, "AccessDenied")
}

func TestGetCloudFrontDistributionDescriptionMissing(t *testing.T) {
	s := &cfStub{dists: map[string]string{}}
	raw, err := GetCloudFrontDistributionDescription(s.config(t, "us-east-1"), "E404")
	assert.ErrorContains(t, err, "NoSuchDistribution")
	assert.Equal(t, "", raw)
}

func TestWebACLName(t *testing.T) {
	for id, want := range map[string]string{
		"": "",
		"arn:aws:wafv2:us-east-1:000000000000:global/webacl/site-acl/a1b2-c3": "site-acl",
		"473e64fd-f30b-4765-81a0-62ad96dd167a":                                "473e64fd-f30b-4765-81a0-62ad96dd167a",
		"arn:aws:wafv2:us-east-1:000000000000:global/ipset/x/y":               "arn:aws:wafv2:us-east-1:000000000000:global/ipset/x/y",
	} {
		assert.Equal(t, want, WebACLName(id), id)
	}
}
