package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront"
	"github.com/aws/aws-sdk-go-v2/service/cloudfront/types"
	"github.com/rs/zerolog/log"
)

const (
	// cloudFrontPageSize is the MaxItems of each ListDistributions page.
	cloudFrontPageSize = 100
	// cloudFrontTimeFormat sorts as text, so a time column sorts by time.
	cloudFrontTimeFormat = "2006-01-02 15:04:05"
	// cloudFrontRegion is the region of the CloudFront API in the aws
	// partition: CloudFront is a global service, served from us-east-1.
	cloudFrontRegion = "us-east-1"
	// cloudFrontChinaRegion is the region of the CloudFront API in the
	// aws-cn partition.
	cloudFrontChinaRegion = "cn-northwest-1"
)

// CloudFrontDistributionResp is one row of the CloudFront distribution list.
type CloudFrontDistributionResp struct {
	Id         string
	ARN        string
	DomainName string
	// Aliases are the alternate domain names (CNAMEs).
	Aliases []string
	// Origins are the domain names of the origins, in config order.
	Origins     []string
	Status      string
	Enabled     bool
	Staging     bool
	PriceClass  string
	HttpVersion string
	// WebACLId is the AWS WAF web ACL: an ARN for WAF (v2), an ID for WAF
	// Classic; "" when there is none.
	WebACLId     string
	Comment      string
	LastModified string
}

// CloudFrontAPIRegion is the region the CloudFront API is called in when
// the region region is selected. CloudFront is global: its distributions
// are the same in every region of a partition, so the selected region only
// picks the partition.
func CloudFrontAPIRegion(region string) string {
	if strings.HasPrefix(region, "cn-") {
		return cloudFrontChinaRegion
	}
	return cloudFrontRegion
}

// cloudFrontClient returns a CloudFront client that calls the global API
// whatever region cfg selects (LocalStack and other custom endpoints
// included, which then also sign for us-east-1).
func cloudFrontClient(cfg awsV2.Config) *cloudfront.Client {
	return cloudfront.NewFromConfig(cfg, func(o *cloudfront.Options) {
		o.Region = CloudFrontAPIRegion(cfg.Region)
	})
}

// GetCloudFrontDistributions lists the CloudFront distributions of the
// account. A failed page fails the whole list.
func GetCloudFrontDistributions(cfg awsV2.Config) ([]CloudFrontDistributionResp, error) {
	client := cloudFrontClient(cfg)
	ctx := context.Background()

	var out []CloudFrontDistributionResp
	var marker *string
	for {
		page, err := client.ListDistributions(ctx, &cloudfront.ListDistributionsInput{
			Marker:   marker,
			MaxItems: awsV2.Int32(cloudFrontPageSize),
		})
		if err != nil {
			log.Info().Msg(fmt.Sprintf("Error listing CloudFront distributions: %v", err))
			return nil, err
		}
		list := page.DistributionList
		if list == nil {
			break
		}
		for _, d := range list.Items {
			out = append(out, cloudFrontDistributionRow(d))
		}
		next := awsV2.ToString(list.NextMarker)
		// Stop on the last page, and on a marker that does not move, which
		// would otherwise loop forever.
		if !awsV2.ToBool(list.IsTruncated) || next == "" || next == awsV2.ToString(marker) {
			break
		}
		marker = awsV2.String(next)
	}
	return out, nil
}

// CloudFrontDistributionDescription is the describe document of a
// distribution: the GetDistribution Distribution plus its tags, which only
// ListTagsForResource returns.
type CloudFrontDistributionDescription struct {
	*types.Distribution
	Tags []types.Tag
	// TagsError is set when the tags could not be read.
	TagsError string `json:",omitempty"`
}

// GetCloudFrontDistributionDescription returns the JSON describe document of
// the distribution with ID id.
func GetCloudFrontDistributionDescription(cfg awsV2.Config, id string) (string, error) {
	client := cloudFrontClient(cfg)
	ctx := context.Background()
	out, err := client.GetDistribution(ctx, &cloudfront.GetDistributionInput{Id: awsV2.String(id)})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing CloudFront distribution %s: %v", id, err))
		return "", err
	}
	if out.Distribution == nil {
		return "", fmt.Errorf("CloudFront distribution %s not found", id)
	}

	desc := CloudFrontDistributionDescription{Distribution: out.Distribution, Tags: []types.Tag{}}
	if arn := awsV2.ToString(out.Distribution.ARN); arn != "" {
		tags, err := client.ListTagsForResource(ctx, &cloudfront.ListTagsForResourceInput{Resource: awsV2.String(arn)})
		switch {
		case err != nil:
			log.Warn().Msg(fmt.Sprintf("Error listing tags of CloudFront distribution %s: %v", id, err))
			desc.TagsError = err.Error()
		case tags.Tags != nil && tags.Tags.Items != nil:
			desc.Tags = tags.Tags.Items
		}
	}

	b, err := json.MarshalIndent(desc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func cloudFrontDistributionRow(d types.DistributionSummary) CloudFrontDistributionResp {
	r := CloudFrontDistributionResp{
		Id:           awsV2.ToString(d.Id),
		ARN:          awsV2.ToString(d.ARN),
		DomainName:   awsV2.ToString(d.DomainName),
		Status:       awsV2.ToString(d.Status),
		Enabled:      awsV2.ToBool(d.Enabled),
		Staging:      awsV2.ToBool(d.Staging),
		PriceClass:   string(d.PriceClass),
		HttpVersion:  string(d.HttpVersion),
		WebACLId:     awsV2.ToString(d.WebACLId),
		Comment:      awsV2.ToString(d.Comment),
		LastModified: cloudFrontTime(d.LastModifiedTime),
	}
	if d.Aliases != nil {
		r.Aliases = append(r.Aliases, d.Aliases.Items...)
	}
	if d.Origins != nil {
		for _, o := range d.Origins.Items {
			if dn := awsV2.ToString(o.DomainName); dn != "" {
				r.Origins = append(r.Origins, dn)
			}
		}
	}
	return r
}

// WebACLName names the web ACL of a distribution. AWS WAF (v2) gives an ARN,
// "arn:aws:wafv2:us-east-1:<account>:global/webacl/<name>/<id>", whose name
// is returned; WAF Classic gives an ID, which is returned as is.
func WebACLName(id string) string {
	if !strings.HasPrefix(id, "arn:") {
		return id
	}
	parts := strings.Split(id, "/")
	for i, p := range parts {
		if p == "webacl" && i+1 < len(parts) && parts[i+1] != "" {
			return parts[i+1]
		}
	}
	return id
}

// cloudFrontTime formats a CloudFront time in the local time zone; "" when
// unset.
func cloudFrontTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format(cloudFrontTimeFormat)
}
