package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// RDS renders RDS DB instances.
type RDS struct {
}

// Header returns a header row.
func (RDS) Header() Header {
	return Header{
		HeaderColumn{Name: "DB-Identifier", SortIndicatorIdx: 3, Align: tview.AlignLeft},
		HeaderColumn{Name: "Cluster", SortIndicatorIdx: 1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Engine", SortIndicatorIdx: 2, Align: tview.AlignLeft},
		HeaderColumn{Name: "Class", SortIndicatorIdx: 2, Align: tview.AlignLeft},
		HeaderColumn{Name: "Status", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Multi-AZ", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Endpoint", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Storage-GB", SortIndicatorIdx: -1, Align: tview.AlignRight},
		HeaderColumn{Name: "VPC", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft},
	}
}

// Render renders a DB instance row. The row ID is the DB instance identifier.
func (RDS) Render(o interface{}, ns string, row *Row) error {
	in, ok := o.(aws.RDSInstanceResp)
	if !ok {
		return fmt.Errorf("expected aws.RDSInstanceResp, but got %T", o)
	}

	row.ID = in.InstanceId
	row.Fields = Fields{
		in.InstanceId,
		in.ClusterId,
		strings.TrimSpace(in.Engine + " " + in.EngineVersion),
		in.InstanceClass,
		in.Status,
		rdsYesNo(in.MultiAZ),
		in.Endpoint,
		rdsStorage(in),
		in.VpcId,
		in.Created,
	}
	return nil
}

func rdsYesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// rdsStorage is the allocated storage in GiB. Aurora, DocumentDB and Neptune
// instances report a placeholder: their storage belongs to the cluster.
func rdsStorage(in aws.RDSInstanceResp) string {
	if aws.UsesClusterStorage(in.Engine) {
		return "-"
	}
	if in.AllocatedStorage <= 0 {
		return ""
	}
	return strconv.Itoa(int(in.AllocatedStorage))
}
