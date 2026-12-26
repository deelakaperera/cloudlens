package render

import (
	"fmt"
	"strconv"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// IamPolicy renders managed and inline IAM policies.
type IamPolicy struct {
}

// Header returns a header row.
func (IamPolicy) Header() Header {
	return Header{
		HeaderColumn{Name: "Policy-Name", SortIndicatorIdx: 7, Align: tview.AlignLeft},
		HeaderColumn{Name: "Type", SortIndicatorIdx: 1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Attached-To", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Policy-ARN", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft, Time: true},
	}
}

// Render renders a policy row. The row ID is the aws.IAMPolicyKey of the
// policy. Attached-To is the owner of an inline policy, and the number of
// principals a managed policy is attached to.
func (IamPolicy) Render(o interface{}, ns string, row *Row) error {
	p, ok := o.(aws.IAMPolicyResp)
	if !ok {
		return fmt.Errorf("expected aws.IAMPolicyResp, but got %T", o)
	}

	attachedTo := strconv.Itoa(p.Attached)
	switch {
	case p.Key.Inline():
		attachedTo = p.Key.OwnerType + "/" + p.Key.Owner
	case p.Boundaries > 0:
		attachedTo += fmt.Sprintf(" (boundary: %d)", p.Boundaries)
	}
	row.ID = p.Key.String()
	row.Fields = Fields{
		p.PolicyName,
		p.Type,
		attachedTo,
		p.Key.ARN,
		p.CreationTime,
	}
	return nil
}
