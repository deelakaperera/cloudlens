package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// EKS renders EKS clusters.
type EKS struct {
}

// Header returns a header row.
func (EKS) Header() Header {
	return Header{
		HeaderColumn{Name: "Name", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Status", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Version", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Platform", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Endpoint", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "VPC", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Node-Groups", SortIndicatorIdx: 5, Align: tview.AlignRight},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft},
	}
}

// Render renders a cluster row. The row ID is the cluster name.
func (EKS) Render(o interface{}, ns string, row *Row) error {
	c, ok := o.(aws.EKSClusterResp)
	if !ok {
		return fmt.Errorf("expected aws.EKSClusterResp, but got %T", o)
	}

	nodeGroups := strconv.Itoa(c.NodeGroups)
	if c.NodeGroupsErr {
		nodeGroups = "?"
	}
	row.ID = c.Name
	row.Fields = Fields{
		c.Name,
		c.Status,
		c.Version,
		c.PlatformVersion,
		eksEndpoint(c.Endpoint),
		c.VpcId,
		nodeGroups,
		c.Created,
	}
	return nil
}

// eksEndpoint shortens a cluster endpoint for a table cell. The API server
// URL is "https://<32 hex>.<suffix>.<region>.eks.amazonaws.com"; the scheme
// and the common EKS domain are dropped, and the long ID is cut to its first
// 8 characters: "A95FBC0B….gr7.us-east-1". The details page has the full URL.
func eksEndpoint(url string) string {
	host := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	host = strings.TrimSuffix(host, "/")
	for _, suffix := range []string{".eks.amazonaws.com.cn", ".eks.amazonaws.com"} {
		if h, ok := strings.CutSuffix(host, suffix); ok {
			host = h
			break
		}
	}
	id, rest, found := strings.Cut(host, ".")
	if !found || len(id) <= 12 {
		return host
	}
	return id[:8] + "…." + rest
}

// EKSNodegroup renders EKS managed node groups.
type EKSNodegroup struct {
}

// Header returns a header row.
func (EKSNodegroup) Header() Header {
	return Header{
		HeaderColumn{Name: "Name", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Cluster", SortIndicatorIdx: 1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Status", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Capacity", SortIndicatorIdx: 7, Align: tview.AlignLeft},
		HeaderColumn{Name: "Instance-Types", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "AMI-Type", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Desired", SortIndicatorIdx: -1, Align: tview.AlignRight},
		HeaderColumn{Name: "Min", SortIndicatorIdx: -1, Align: tview.AlignRight},
		HeaderColumn{Name: "Max", SortIndicatorIdx: -1, Align: tview.AlignRight},
		HeaderColumn{Name: "Version", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Release", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft},
	}
}

// Render renders a node group row. The row ID is the aws.EKSNodegroupKey of
// the node group ("<cluster>/<node group>"): node group names are unique only
// within their cluster.
func (EKSNodegroup) Render(o interface{}, ns string, row *Row) error {
	n, ok := o.(aws.EKSNodegroupResp)
	if !ok {
		return fmt.Errorf("expected aws.EKSNodegroupResp, but got %T", o)
	}

	row.ID = n.Key()
	row.Fields = Fields{
		n.Name,
		n.Cluster,
		n.Status,
		n.CapacityType,
		firstAndMore(n.InstanceTypes),
		n.AmiType,
		eksSize(n.DesiredSize),
		eksSize(n.MinSize),
		eksSize(n.MaxSize),
		n.Version,
		n.ReleaseVersion,
		n.Created,
	}
	return nil
}

func eksSize(n *int32) string {
	if n == nil {
		return ""
	}
	return strconv.Itoa(int(*n))
}
