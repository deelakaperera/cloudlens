package aws

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
	"github.com/rs/zerolog/log"
)

const (
	// eksPageSize is the maxResults of each ListClusters / ListNodegroups
	// page (the API maximum).
	eksPageSize = 100
	// eksConcurrency bounds the DescribeCluster / ListNodegroups /
	// DescribeNodegroup calls that run at the same time: the list APIs only
	// return names, so every row costs one more call.
	eksConcurrency = 8
	// eksTimeFormat sorts as text, so a time column sorts by time.
	eksTimeFormat = "2006-01-02 15:04:05"
)

// EKSClusterResp is one row of the EKS cluster list.
type EKSClusterResp struct {
	Name            string
	Arn             string
	Status          string
	Version         string
	PlatformVersion string
	// Endpoint is the Kubernetes API server URL; empty while the cluster is
	// being created.
	Endpoint string
	VpcId    string
	// NodeGroups is the number of managed node groups. NodeGroupsErr is set
	// when they could not be listed; NodeGroups is 0 then.
	NodeGroups    int
	NodeGroupsErr bool
	Created       string
}

// EKSNodegroupResp is one row of the EKS managed node group list.
type EKSNodegroupResp struct {
	Name    string
	Cluster string
	Arn     string
	Status  string
	// CapacityType is ON_DEMAND, SPOT or CAPACITY_BLOCK.
	CapacityType  string
	InstanceTypes []string
	AmiType       string
	// DesiredSize, MinSize and MaxSize are nil when the API leaves them out.
	DesiredSize    *int32
	MinSize        *int32
	MaxSize        *int32
	Version        string
	ReleaseVersion string
	Created        string
}

// Key is the row key of the node group: EKSNodegroupKey(n.Cluster, n.Name).
func (n EKSNodegroupResp) Key() string {
	return EKSNodegroupKey(n.Cluster, n.Name)
}

// EKSNodegroupKey identifies a node group across clusters: "<cluster>/<node
// group>". Node group names are unique only within their cluster; neither
// name can contain a "/". GetEKSNodegroupDescription takes this key.
func EKSNodegroupKey(cluster, nodegroup string) string {
	return cluster + "/" + nodegroup
}

// GetEKSClusters lists the EKS clusters of the region. ListClusters only
// returns names, so each cluster costs a DescribeCluster and a ListNodegroups
// call (at most eksConcurrency at a time). A cluster deleted in between is
// left out; a failed node group list only marks NodeGroupsErr; any other
// failure fails the whole list.
func GetEKSClusters(cfg awsV2.Config) ([]EKSClusterResp, error) {
	client := eks.NewFromConfig(cfg)
	ctx := context.Background()
	names, err := listEKSClusters(ctx, client)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error listing EKS clusters: %v", err))
		return nil, err
	}

	rows := make([]*EKSClusterResp, len(names))
	err = eksParallel(len(names), func(i int) error {
		c, err := describeEKSCluster(ctx, client, names[i])
		if isEKSNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		row := eksClusterRow(c)
		ngs, err := listEKSNodegroups(ctx, client, names[i])
		if err != nil && !isEKSNotFound(err) {
			log.Info().Msg(fmt.Sprintf("Error listing the node groups of EKS cluster %s: %v", names[i], err))
			row.NodeGroupsErr = true
		}
		row.NodeGroups = len(ngs)
		rows[i] = &row
		return nil
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing EKS clusters: %v", err))
		return nil, err
	}
	out := make([]EKSClusterResp, 0, len(rows))
	for _, r := range rows {
		if r != nil {
			out = append(out, *r)
		}
	}
	return out, nil
}

// GetEKSClusterDescription returns the JSON describe document of the cluster
// name: its types.Cluster.
func GetEKSClusterDescription(cfg awsV2.Config, name string) (string, error) {
	c, err := describeEKSCluster(context.Background(), eks.NewFromConfig(cfg), name)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing EKS cluster %s: %v", name, err))
		return "", err
	}
	return marshalEKS(c)
}

// GetEKSNodegroups lists the managed node groups of cluster, or of every
// cluster in the region when cluster is "". ListNodegroups only returns
// names, so each node group costs a DescribeNodegroup call (at most
// eksConcurrency at a time). A cluster or node group deleted in between is
// left out; any other failure fails the whole list.
func GetEKSNodegroups(cfg awsV2.Config, cluster string) ([]EKSNodegroupResp, error) {
	client := eks.NewFromConfig(cfg)
	ctx := context.Background()

	clusters := []string{cluster}
	if cluster == "" {
		var err error
		if clusters, err = listEKSClusters(ctx, client); err != nil {
			log.Info().Msg(fmt.Sprintf("Error listing EKS clusters: %v", err))
			return nil, err
		}
	}

	// The node group names of each cluster, in cluster order.
	names := make([][]string, len(clusters))
	err := eksParallel(len(clusters), func(i int) error {
		ngs, err := listEKSNodegroups(ctx, client, clusters[i])
		if isEKSNotFound(err) && cluster == "" {
			return nil
		}
		names[i] = ngs
		return err
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error listing EKS node groups: %v", err))
		return nil, err
	}

	type ref struct{ cluster, name string }
	var refs []ref
	for i, ngs := range names {
		for _, n := range ngs {
			refs = append(refs, ref{clusters[i], n})
		}
	}
	rows := make([]*EKSNodegroupResp, len(refs))
	err = eksParallel(len(refs), func(i int) error {
		ng, err := describeEKSNodegroup(ctx, client, refs[i].cluster, refs[i].name)
		if isEKSNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		row := eksNodegroupRow(ng)
		if row.Cluster == "" {
			row.Cluster = refs[i].cluster
		}
		if row.Name == "" {
			row.Name = refs[i].name
		}
		rows[i] = &row
		return nil
	})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing EKS node groups: %v", err))
		return nil, err
	}
	out := make([]EKSNodegroupResp, 0, len(rows))
	for _, r := range rows {
		if r != nil {
			out = append(out, *r)
		}
	}
	return out, nil
}

// GetEKSNodegroupDescription returns the JSON describe document of the node
// group with the given EKSNodegroupKey: its types.Nodegroup.
func GetEKSNodegroupDescription(cfg awsV2.Config, key string) (string, error) {
	cluster, name, ok := strings.Cut(key, "/")
	if !ok || cluster == "" || name == "" {
		return "", fmt.Errorf("not an EKS node group: %q", key)
	}
	ng, err := describeEKSNodegroup(context.Background(), eks.NewFromConfig(cfg), cluster, name)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing EKS node group %s: %v", key, err))
		return "", err
	}
	return marshalEKS(ng)
}

func marshalEKS(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// listEKSClusters reads every ListClusters page.
func listEKSClusters(ctx context.Context, client *eks.Client) ([]string, error) {
	p := eks.NewListClustersPaginator(client, &eks.ListClustersInput{MaxResults: awsV2.Int32(eksPageSize)})
	var all []string
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Clusters...)
	}
	return all, nil
}

// listEKSNodegroups reads every ListNodegroups page of cluster.
func listEKSNodegroups(ctx context.Context, client *eks.Client, cluster string) ([]string, error) {
	p := eks.NewListNodegroupsPaginator(client, &eks.ListNodegroupsInput{
		ClusterName: awsV2.String(cluster),
		MaxResults:  awsV2.Int32(eksPageSize),
	})
	var all []string
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, page.Nodegroups...)
	}
	return all, nil
}

func describeEKSCluster(ctx context.Context, client *eks.Client, name string) (*types.Cluster, error) {
	out, err := client.DescribeCluster(ctx, &eks.DescribeClusterInput{Name: awsV2.String(name)})
	if err != nil {
		return nil, err
	}
	if out.Cluster == nil {
		return nil, fmt.Errorf("EKS cluster %s not found", name)
	}
	return out.Cluster, nil
}

func describeEKSNodegroup(ctx context.Context, client *eks.Client, cluster, name string) (*types.Nodegroup, error) {
	out, err := client.DescribeNodegroup(ctx, &eks.DescribeNodegroupInput{
		ClusterName:   awsV2.String(cluster),
		NodegroupName: awsV2.String(name),
	})
	if err != nil {
		return nil, err
	}
	if out.Nodegroup == nil {
		return nil, fmt.Errorf("EKS node group %s of cluster %s not found", name, cluster)
	}
	return out.Nodegroup, nil
}

// isEKSNotFound tells whether err is a ResourceNotFoundException: the
// cluster or node group was deleted after it was listed.
func isEKSNotFound(err error) bool {
	var nf *types.ResourceNotFoundException
	return errors.As(err, &nf)
}

// eksParallel runs f(0) ... f(n-1) with at most eksConcurrency running at a
// time, and returns the error of the lowest index that failed.
func eksParallel(n int, f func(i int) error) error {
	errs := make([]error, n)
	sem := make(chan struct{}, eksConcurrency)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			errs[i] = f(i)
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func eksClusterRow(c *types.Cluster) EKSClusterResp {
	r := EKSClusterResp{
		Name:            awsV2.ToString(c.Name),
		Arn:             awsV2.ToString(c.Arn),
		Status:          string(c.Status),
		Version:         awsV2.ToString(c.Version),
		PlatformVersion: awsV2.ToString(c.PlatformVersion),
		Endpoint:        awsV2.ToString(c.Endpoint),
		Created:         eksTime(c.CreatedAt),
	}
	if c.ResourcesVpcConfig != nil {
		r.VpcId = awsV2.ToString(c.ResourcesVpcConfig.VpcId)
	}
	return r
}

func eksNodegroupRow(ng *types.Nodegroup) EKSNodegroupResp {
	r := EKSNodegroupResp{
		Name:           awsV2.ToString(ng.NodegroupName),
		Cluster:        awsV2.ToString(ng.ClusterName),
		Arn:            awsV2.ToString(ng.NodegroupArn),
		Status:         string(ng.Status),
		CapacityType:   string(ng.CapacityType),
		InstanceTypes:  ng.InstanceTypes,
		AmiType:        string(ng.AmiType),
		Version:        awsV2.ToString(ng.Version),
		ReleaseVersion: awsV2.ToString(ng.ReleaseVersion),
		Created:        eksTime(ng.CreatedAt),
	}
	if sc := ng.ScalingConfig; sc != nil {
		r.DesiredSize, r.MinSize, r.MaxSize = sc.DesiredSize, sc.MinSize, sc.MaxSize
	}
	return r
}

// eksTime formats an EKS time in the local time zone; "" when unset.
func eksTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format(eksTimeFormat)
}
