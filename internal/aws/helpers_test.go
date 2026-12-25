package aws

import (
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestNameTag(t *testing.T) {
	uu := map[string]struct {
		tags []types.Tag
		want string
	}{
		"nil_tags": {},
		"no_name_tag": {
			tags: []types.Tag{{Key: aws.String("env"), Value: aws.String("prod")}},
		},
		"name_among_others": {
			tags: []types.Tag{
				{Key: aws.String("env"), Value: aws.String("prod")},
				{Key: aws.String("Name"), Value: aws.String("main-vpc")},
			},
			want: "main-vpc",
		},
		"key_is_case_sensitive": {
			tags: []types.Tag{{Key: aws.String("name"), Value: aws.String("lower")}},
		},
		"name_with_nil_value": {
			tags: []types.Tag{{Key: aws.String("Name")}},
		},
		"nil_key_skipped": {
			tags: []types.Tag{{Value: aws.String("orphan")}, {Key: aws.String("Name"), Value: aws.String("ok")}},
			want: "ok",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			if got := NameTag(u.tags); got != u.want {
				t.Errorf("NameTag() = %q, want %q", got, u.want)
			}
		})
	}
}
