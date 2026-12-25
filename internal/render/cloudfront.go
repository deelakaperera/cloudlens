package render

import (
	"fmt"
	"strings"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// CloudFront renders CloudFront distributions.
type CloudFront struct {
}

// Header returns a header row.
func (CloudFront) Header() Header {
	return Header{
		HeaderColumn{Name: "ID", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Domain-Name", SortIndicatorIdx: 7, Align: tview.AlignLeft},
		HeaderColumn{Name: "Aliases", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Origins", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Status", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Enabled", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Price-Class", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "HTTP", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "WAF", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Comment", SortIndicatorIdx: 2, Align: tview.AlignLeft},
		HeaderColumn{Name: "Last-Modified", SortIndicatorIdx: 3, Align: tview.AlignLeft},
	}
}

// Render renders a distribution row. The row ID is the distribution ID.
func (CloudFront) Render(o interface{}, ns string, row *Row) error {
	d, ok := o.(aws.CloudFrontDistributionResp)
	if !ok {
		return fmt.Errorf("expected aws.CloudFrontDistributionResp, but got %T", o)
	}

	status := d.Status
	if d.Staging {
		status = strings.TrimSpace(status + " (staging)")
	}
	row.ID = d.Id
	row.Fields = Fields{
		d.Id,
		d.DomainName,
		firstAndMore(d.Aliases),
		firstAndMore(d.Origins),
		status,
		rdsYesNo(d.Enabled),
		strings.TrimPrefix(d.PriceClass, "PriceClass_"),
		d.HttpVersion,
		aws.WebACLName(d.WebACLId),
		d.Comment,
		d.LastModified,
	}
	return nil
}

// firstAndMore shows a list in a narrow cell: its first item and how many
// more there are, "a.example.com (+2)".
func firstAndMore(ss []string) string {
	switch len(ss) {
	case 0:
		return ""
	case 1:
		return ss[0]
	}
	return fmt.Sprintf("%s (+%d)", ss[0], len(ss)-1)
}
