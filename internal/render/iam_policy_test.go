package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIamPolicyRender(t *testing.T) {
	arn := "arn:aws:iam::000000000000:policy/eng/read"
	uu := map[string]struct {
		in     aws.IAMPolicyResp
		id     string
		fields Fields
	}{
		"managed": {
			aws.IAMPolicyResp{Key: aws.IAMPolicyKey{ARN: arn}, PolicyName: "read", Type: "Customer", Attached: 2, CreationTime: "t"},
			arn, Fields{"read", "Customer", "2", arn, "t"},
		},
		"boundary": {
			aws.IAMPolicyResp{Key: aws.IAMPolicyKey{ARN: arn}, PolicyName: "read", Type: "Customer", Boundaries: 1},
			arn, Fields{"read", "Customer", "0 (boundary: 1)", arn, ""},
		},
		"inline": {
			aws.IAMPolicyResp{Key: aws.IAMPolicyKey{OwnerType: "role", Owner: "app", Name: "logs"}, PolicyName: "logs", Type: "Inline"},
			"role/app/logs", Fields{"logs", "Inline", "role/app", "", ""},
		},
	}
	for k, u := range uu {
		t.Run(k, func(t *testing.T) {
			var r Row
			require.NoError(t, IamPolicy{}.Render(u.in, "", &r))
			assert.Equal(t, u.id, r.ID)
			assert.Equal(t, u.fields, r.Fields)
			assert.Len(t, r.Fields, len(IamPolicy{}.Header()))
		})
	}
	assert.Error(t, IamPolicy{}.Render("x", "", &Row{}))
}
