package details

import (
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/stretchr/testify/assert"
)

// rdsPostgres is the describe document of a Multi-AZ PostgreSQL instance
// with a pending class change, as GetRDSInstanceDescription marshals it.
func rdsPostgres(t *testing.T) string {
	return marshal(t, types.DBInstance{
		DBInstanceIdentifier:      aws.String("orders-db"),
		DBInstanceArn:             aws.String("arn:aws:rds:us-east-1:000000000000:db:orders-db"),
		DbiResourceId:             aws.String("db-ABC"),
		Engine:                    aws.String("postgres"),
		EngineVersion:             aws.String("16.3"),
		DBInstanceClass:           aws.String("db.m6g.large"),
		DBInstanceStatus:          aws.String("modifying"),
		PercentProgress:           aws.String("45"),
		DBName:                    aws.String("orders"),
		MasterUsername:            aws.String("admin"),
		MasterUserSecret:          &types.MasterUserSecret{SecretArn: aws.String("arn:aws:secretsmanager:us-east-1:000000000000:secret:rds-1"), SecretStatus: aws.String("active")},
		MultiAZ:                   aws.Bool(true),
		PubliclyAccessible:        aws.Bool(false),
		DeletionProtection:        aws.Bool(true),
		AutoMinorVersionUpgrade:   aws.Bool(true),
		AvailabilityZone:          aws.String("us-east-1a"),
		SecondaryAvailabilityZone: aws.String("us-east-1b"),
		Endpoint:                  &types.Endpoint{Address: aws.String("orders-db.abc.us-east-1.rds.amazonaws.com"), Port: aws.Int32(5432)},
		DbInstancePort:            aws.Int32(0),
		DBSubnetGroup: &types.DBSubnetGroup{
			DBSubnetGroupName: aws.String("db-subnets"),
			VpcId:             aws.String("vpc-1"),
			Subnets: []types.Subnet{
				{SubnetIdentifier: aws.String("subnet-a"), SubnetAvailabilityZone: &types.AvailabilityZone{Name: aws.String("us-east-1a")}},
				{SubnetIdentifier: aws.String("subnet-b")},
			},
		},
		VpcSecurityGroups:                  []types.VpcSecurityGroupMembership{{VpcSecurityGroupId: aws.String("sg-1"), Status: aws.String("active")}},
		StorageType:                        aws.String("gp3"),
		AllocatedStorage:                   aws.Int32(100),
		MaxAllocatedStorage:                aws.Int32(500),
		Iops:                               aws.Int32(3000),
		StorageThroughput:                  aws.Int32(125),
		StorageEncrypted:                   aws.Bool(true),
		KmsKeyId:                           aws.String("arn:aws:kms:us-east-1:000000000000:key/k-1"),
		BackupRetentionPeriod:              aws.Int32(7),
		PreferredBackupWindow:              aws.String("03:00-03:30"),
		PreferredMaintenanceWindow:         aws.String("sun:05:00-sun:05:30"),
		LatestRestorableTime:               aws.Time(time.Date(2024, 5, 1, 12, 0, 0, 0, time.UTC)),
		InstanceCreateTime:                 aws.Time(time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC)),
		PendingModifiedValues:              &types.PendingModifiedValues{DBInstanceClass: aws.String("db.m6g.xlarge")},
		PerformanceInsightsEnabled:         aws.Bool(true),
		PerformanceInsightsRetentionPeriod: aws.Int32(7),
		MonitoringInterval:                 aws.Int32(60),
		EnabledCloudwatchLogsExports:       []string{"postgresql", "upgrade"},
		ReadReplicaDBInstanceIdentifiers:   []string{"orders-db-replica"},
		DBParameterGroups:                  []types.DBParameterGroupStatus{{DBParameterGroupName: aws.String("default.postgres16"), ParameterApplyStatus: aws.String("in-sync")}},
		OptionGroupMemberships:             []types.OptionGroupMembership{{OptionGroupName: aws.String("default:postgres-16"), Status: aws.String("in-sync")}},
		TagList:                            []types.Tag{{Key: aws.String("team"), Value: aws.String("payments")}},
	})
}

func TestRenderRDSInstance(t *testing.T) {
	out := Render("rds", rdsPostgres(t))

	for _, want := range []string{
		"DB INSTANCE",
		"Identifier            orders-db",
		"Status                modifying (45%)",
		"Engine                postgres 16.3",
		"Class                 db.m6g.large (pending: db.m6g.xlarge)",
		"Read replicas         orders-db-replica",
		"Master password       in Secrets Manager: arn:aws:secretsmanager:us-east-1:000000000000:secret:rds-1 (active)",
		"Deletion protection   yes",
		"Created               2024-03-01T10:20:30Z",
		"CONNECTIVITY",
		"Endpoint              orders-db.abc.us-east-1.rds.amazonaws.com:5432",
		"Publicly accessible   no",
		"Subnet group          db-subnets",
		"Subnets               subnet-a (us-east-1a)\n                      subnet-b",
		"Multi-AZ              yes",
		"SECURITY GROUPS (1)",
		"│ sg-1     │ active │",
		"Allocated       100 GiB",
		"Max allocated   500 GiB",
		"Throughput      125 MiB/s",
		"Encrypted       yes, KMS key arn:aws:kms:us-east-1:000000000000:key/k-1",
		"Backup retention     7 days",
		"Latest restorable    2024-05-01T12:00:00Z",
		"Performance Insights   on, 7 days retention",
		"Enhanced monitoring    every 60 s",
		"Log exports            postgresql, upgrade",
		"Parameter group   default.postgres16 (in-sync)",
		"Option group      default:postgres-16 (in-sync)",
		"TAGS (1)",
		"│ team │ payments │",
	} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, "Port ", "the endpoint carries the port")
	assert.NotContains(t, out, "Aurora")
	order := []string{"DB INSTANCE", "CONNECTIVITY", "SECURITY GROUPS", "STORAGE", "BACKUP & MAINTENANCE", "MONITORING", "PARAMETER & OPTION GROUPS", "TAGS"}
	last := -1
	for _, h := range order {
		i := strings.Index(out, h)
		assert.Greater(t, i, last, h)
		last = i
	}
}

// An Aurora member and an instance still being created: cluster-owned
// storage is not shown as 1 GiB, and missing fields leave no empty lines.
func TestRenderRDSInstanceAuroraAndSparse(t *testing.T) {
	out := Render("rds", marshal(t, types.DBInstance{
		DBInstanceIdentifier:  aws.String("shop-1"),
		DBClusterIdentifier:   aws.String("shop"),
		Engine:                aws.String("aurora-mysql"),
		AllocatedStorage:      aws.Int32(1),
		BackupRetentionPeriod: aws.Int32(1),
		StorageEncrypted:      aws.Bool(false),
	}))
	assert.Contains(t, out, "DB cluster   shop")
	assert.Contains(t, out, "The storage belongs to the DB cluster and grows automatically.")
	assert.Contains(t, out, "Backups of this instance are snapshots of its DB cluster.")
	assert.Contains(t, out, "Backup retention   1 day")
	assert.Contains(t, out, "Encrypted   no")
	assert.NotContains(t, out, "GiB")

	out = Render("rds", marshal(t, types.DBInstance{
		DBInstanceIdentifier:  aws.String("new-db"),
		DBInstanceStatus:      aws.String("creating"),
		DbInstancePort:        aws.Int32(3306),
		BackupRetentionPeriod: aws.Int32(0),
	}))
	assert.Contains(t, out, "Status       creating\n")
	assert.Contains(t, out, "Port   3306")
	assert.Contains(t, out, "SECURITY GROUPS (0)\n───────────────────\n(none)")
	assert.Contains(t, out, "0 days (automated backups off)")
	assert.NotContains(t, out, "MONITORING")
	assert.NotContains(t, out, "PARAMETER & OPTION GROUPS")
	assert.Contains(t, out, "TAGS (0)")
}

// RDS reports 0 for settings that do not apply: gp2 storage has no
// throughput, and most instances have DbInstancePort 0.
func TestRenderRDSInstanceZeroValues(t *testing.T) {
	out := Render("rds", marshal(t, types.DBInstance{
		DBInstanceIdentifier: aws.String("new-db"),
		Engine:               aws.String("mysql"),
		DBInstanceStatus:     aws.String("creating"),
		DbInstancePort:       aws.Int32(0),
		StorageType:          aws.String("gp2"),
		AllocatedStorage:     aws.Int32(20),
		StorageThroughput:    aws.Int32(0),
		Iops:                 aws.Int32(0),
		MaxAllocatedStorage:  aws.Int32(0),
	}))
	assert.Contains(t, out, "Allocated   20 GiB")
	assert.NotContains(t, out, "Throughput")
	assert.NotContains(t, out, "IOPS")
	assert.NotContains(t, out, "Max allocated")
	assert.NotContains(t, out, "Port")
	assert.NotContains(t, out, "CONNECTIVITY", "no connectivity fields yet")
}

// DocumentDB and Neptune instances keep storage in the cluster as Aurora does.
func TestRenderRDSInstanceDocDB(t *testing.T) {
	out := Render("rds", marshal(t, types.DBInstance{
		DBInstanceIdentifier: aws.String("docs-1"),
		DBClusterIdentifier:  aws.String("docs"),
		Engine:               aws.String("docdb"),
		AllocatedStorage:     aws.Int32(1),
	}))
	assert.Contains(t, out, "The storage belongs to the DB cluster")
	assert.NotContains(t, out, "GiB")
}

// A document of another shape falls back to the generic rendering.
func TestRenderRDSInstanceOtherShape(t *testing.T) {
	out := Render("rds", `{"DBInstances":[{"DBInstanceIdentifier":"x"}]}`)
	assert.NotContains(t, out, "DB INSTANCE")
	assert.Contains(t, out, "x")
}
