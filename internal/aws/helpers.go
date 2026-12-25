package aws

import (
	"sort"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func GetAllRegions() []string {
	regions := []string{
		"us-east-1", "us-east-2", "us-west-1", "us-west-2", "af-south-1", "ap-east-1",
		"ap-southeast-3", "ap-south-1", "ap-northeast-3", "ap-northeast-2",
		"ap-southeast-1", "ap-southeast-2", "ap-northeast-1", "ca-central-1", "eu-central-1",
		"eu-west-1", "eu-west-2", "eu-south-1", "eu-west-3", "eu-north-1",
		"me-south-1", "me-central-1", "sa-east-1", "us-gov-east-1", "us-gov-west-1"}

	sort.Strings(regions)
	return regions
}

// NameTag returns the value of the EC2 "Name" tag, the name the AWS console
// shows for a resource. It returns "" when the tag is absent. Tag keys are
// case-sensitive, so a "name" tag is not the Name tag.
func NameTag(tags []types.Tag) string {
	for _, t := range tags {
		if aws.ToString(t.Key) == "Name" {
			return aws.ToString(t.Value)
		}
	}
	return ""
}
