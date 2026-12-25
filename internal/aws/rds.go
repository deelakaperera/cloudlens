package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/rs/zerolog/log"
)

const (
	// rdsPageSize is the MaxRecords of each Describe* page (the API maximum).
	rdsPageSize = 100
	// rdsTimeFormat sorts as text, so a time column sorts by time.
	rdsTimeFormat = "2006-01-02 15:04:05"
)

// RDSInstanceResp is one row of the RDS DB instance list. Aurora cluster
// members are DB instances too; ClusterId names their cluster.
type RDSInstanceResp struct {
	InstanceId    string
	InstanceArn   string
	ClusterId     string
	Engine        string
	EngineVersion string
	InstanceClass string
	Status        string
	MultiAZ       bool
	// Endpoint is "address:port"; empty while the instance is being created.
	Endpoint string
	// AllocatedStorage is in GiB. Aurora, DocumentDB and Neptune report 1:
	// their storage belongs to the cluster (see UsesClusterStorage).
	AllocatedStorage int32
	VpcId            string
	Created          string
}

// UsesClusterStorage tells whether instances of the engine keep their storage
// and backups in their DB cluster: Aurora (aurora-mysql, aurora-postgresql,
// ...), DocumentDB and Neptune, whose instances DescribeDBInstances also
// returns. Such an instance reports AllocatedStorage 1, and its backups are
// DB cluster snapshots.
func UsesClusterStorage(engine string) bool {
	e := strings.ToLower(engine)
	return strings.HasPrefix(e, "aurora") || e == "docdb" || e == "neptune"
}

// GetRDSInstances lists the RDS DB instances of the region, Aurora cluster
// members included. A failed page fails the whole list.
func GetRDSInstances(cfg awsV2.Config) ([]RDSInstanceResp, error) {
	instances, err := describeDBInstances(cfg, nil)
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error listing RDS DB instances: %v", err))
		return nil, err
	}
	out := make([]RDSInstanceResp, 0, len(instances))
	for _, in := range instances {
		out = append(out, rdsInstanceRow(in))
	}
	return out, nil
}

// GetRDSInstanceDescription returns the JSON describe document of a DB
// instance: its types.DBInstance.
func GetRDSInstanceDescription(cfg awsV2.Config, instanceId string) (string, error) {
	instances, err := describeDBInstances(cfg, awsV2.String(instanceId))
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing RDS DB instance %s: %v", instanceId, err))
		return "", err
	}
	if len(instances) == 0 {
		return "", fmt.Errorf("DB instance %s not found", instanceId)
	}
	b, err := json.MarshalIndent(instances[0], "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// describeDBInstances reads every DescribeDBInstances page; id, when set,
// selects one instance.
func describeDBInstances(cfg awsV2.Config, id *string) ([]types.DBInstance, error) {
	ctx := context.Background()
	p := rds.NewDescribeDBInstancesPaginator(rds.NewFromConfig(cfg), &rds.DescribeDBInstancesInput{
		DBInstanceIdentifier: id,
		MaxRecords:           awsV2.Int32(rdsPageSize),
	})
	var all []types.DBInstance
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		all = append(all, page.DBInstances...)
	}
	return all, nil
}

func rdsInstanceRow(in types.DBInstance) RDSInstanceResp {
	r := RDSInstanceResp{
		InstanceId:       awsV2.ToString(in.DBInstanceIdentifier),
		InstanceArn:      awsV2.ToString(in.DBInstanceArn),
		ClusterId:        awsV2.ToString(in.DBClusterIdentifier),
		Engine:           awsV2.ToString(in.Engine),
		EngineVersion:    awsV2.ToString(in.EngineVersion),
		InstanceClass:    awsV2.ToString(in.DBInstanceClass),
		Status:           awsV2.ToString(in.DBInstanceStatus),
		MultiAZ:          awsV2.ToBool(in.MultiAZ),
		Endpoint:         rdsEndpoint(in.Endpoint),
		AllocatedStorage: awsV2.ToInt32(in.AllocatedStorage),
		Created:          rdsTime(in.InstanceCreateTime),
	}
	if in.DBSubnetGroup != nil {
		r.VpcId = awsV2.ToString(in.DBSubnetGroup.VpcId)
	}
	return r
}

// rdsEndpoint formats an endpoint as "address:port"; "" when there is none.
func rdsEndpoint(e *types.Endpoint) string {
	if e == nil || awsV2.ToString(e.Address) == "" {
		return ""
	}
	if e.Port == nil {
		return awsV2.ToString(e.Address)
	}
	return fmt.Sprintf("%s:%d", awsV2.ToString(e.Address), awsV2.ToInt32(e.Port))
}

// rdsTime formats an RDS time in the local time zone; "" when unset.
func rdsTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format(rdsTimeFormat)
}
