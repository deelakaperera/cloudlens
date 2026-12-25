package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// RDSBackup renders RDS backups: DB snapshots and DB cluster snapshots.
type RDSBackup struct {
}

// Header returns a header row.
func (RDSBackup) Header() Header {
	return Header{
		HeaderColumn{Name: "Snapshot-ID", SortIndicatorIdx: 9, Align: tview.AlignLeft},
		HeaderColumn{Name: "Source", SortIndicatorIdx: 1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Kind", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Type", SortIndicatorIdx: 1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Engine", SortIndicatorIdx: 2, Align: tview.AlignLeft},
		HeaderColumn{Name: "Status", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Size-GB", SortIndicatorIdx: -1, Align: tview.AlignRight},
		HeaderColumn{Name: "Encrypted", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft},
	}
}

// Render renders a backup row. The row ID is the aws.RDSBackupKey of the
// backup ("snapshot/<id>" or "cluster-snapshot/<id>"): DB snapshot and DB
// cluster snapshot identifiers can be the same.
func (RDSBackup) Render(o interface{}, ns string, row *Row) error {
	b, ok := o.(aws.RDSBackupResp)
	if !ok {
		return fmt.Errorf("expected aws.RDSBackupResp, but got %T", o)
	}

	row.ID = b.Key()
	row.Fields = Fields{
		b.SnapshotId,
		b.SourceId,
		b.Kind,
		b.Type,
		strings.TrimSpace(b.Engine + " " + b.EngineVersion),
		rdsBackupStatus(b.Status, b.Progress),
		rdsBackupSize(b),
		rdsYesNo(b.Encrypted),
		b.Created,
	}
	return nil
}

// rdsBackupStatus adds the progress of a snapshot that is still being made:
// "creating (45%)".
func rdsBackupStatus(status string, progress int32) string {
	if status == "" || progress <= 0 || progress >= 100 {
		return status
	}
	return fmt.Sprintf("%s (%d%%)", status, progress)
}

// rdsBackupSize is the allocated storage in GiB. Snapshots of Aurora,
// DocumentDB and Neptune report a placeholder, like their instances.
func rdsBackupSize(b aws.RDSBackupResp) string {
	if aws.UsesClusterStorage(b.Engine) {
		return "-"
	}
	if b.AllocatedStorage <= 0 {
		return ""
	}
	return strconv.Itoa(int(b.AllocatedStorage))
}
