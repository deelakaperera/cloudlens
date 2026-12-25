package details

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rds/types"
	"github.com/stretchr/testify/assert"
)

// assertField checks that out has a "key   value" line.
func assertField(t *testing.T, out, key, val string) {
	t.Helper()
	re := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(key) + ` {3,}` + regexp.QuoteMeta(val) + `$`)
	assert.Regexp(t, re, out, key)
}

// The describe documents are SDK values marshalled as
// GetRDSBackupDescription does, so an SDK field rename fails here.
func TestRenderRDSDBSnapshot(t *testing.T) {
	out := Render("rds:b", marshal(t, types.DBSnapshot{
		DBSnapshotIdentifier:       aws.String("orders-copy"),
		DBSnapshotArn:              aws.String("arn:aws:rds:us-east-1:000000000000:snapshot:orders-copy"),
		DBInstanceIdentifier:       aws.String("orders-db"),
		DbiResourceId:              aws.String("db-ABC"),
		SnapshotType:               aws.String("manual"),
		Status:                     aws.String("creating"),
		PercentProgress:            aws.Int32(45),
		Engine:                     aws.String("postgres"),
		EngineVersion:              aws.String("16.3"),
		SnapshotCreateTime:         aws.Time(time.Date(2024, 5, 3, 1, 0, 0, 0, time.UTC)),
		OriginalSnapshotCreateTime: aws.Time(time.Date(2024, 5, 1, 3, 10, 0, 0, time.UTC)),
		SnapshotDatabaseTime:       aws.Time(time.Date(2024, 5, 1, 3, 9, 0, 0, time.UTC)),
		SourceDBSnapshotIdentifier: aws.String("arn:aws:rds:eu-west-1:000000000000:snapshot:orders-before-upgrade"),
		SourceRegion:               aws.String("eu-west-1"),
		AllocatedStorage:           aws.Int32(100),
		StorageType:                aws.String("gp3"),
		Iops:                       aws.Int32(3000),
		StorageThroughput:          aws.Int32(0),
		Encrypted:                  aws.Bool(true),
		KmsKeyId:                   aws.String("arn:aws:kms:us-east-1:000000000000:key/k-1"),
		VpcId:                      aws.String("vpc-1"),
		AvailabilityZone:           aws.String("us-east-1a"),
		Port:                       aws.Int32(5432),
		MasterUsername:             aws.String("admin"),
		LicenseModel:               aws.String("postgresql-license"),
		OptionGroupName:            aws.String("default:postgres-16"),
		InstanceCreateTime:         aws.Time(time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC)),
		TagList:                    []types.Tag{{Key: aws.String("team"), Value: aws.String("payments")}},
	}))

	assertField(t, out, "Identifier", "orders-copy")
	assertField(t, out, "Type", "manual")
	assertField(t, out, "Status", "creating (45%)")
	assertField(t, out, "DB instance", "orders-db")
	assertField(t, out, "Engine", "postgres 16.3")
	assertField(t, out, "Created", "2024-05-03T01:00:00Z")
	assertField(t, out, "Database time", "2024-05-01T03:09:00Z")
	assertField(t, out, "Originally created", "2024-05-01T03:10:00Z")
	assertField(t, out, "Copied from", "arn:aws:rds:eu-west-1:000000000000:snapshot:orders-before-upgrade")
	assertField(t, out, "Source region", "eu-west-1")
	assertField(t, out, "ARN", "arn:aws:rds:us-east-1:000000000000:snapshot:orders-copy")
	assertField(t, out, "Resource ID", "db-ABC")
	assertField(t, out, "Size", "100 GiB")
	assertField(t, out, "IOPS", "3000")
	assertField(t, out, "Encrypted", "yes, KMS key arn:aws:kms:us-east-1:000000000000:key/k-1")
	assertField(t, out, "VPC", "vpc-1")
	assertField(t, out, "Availability zone", "us-east-1a")
	assertField(t, out, "Port", "5432")
	assertField(t, out, "Option group", "default:postgres-16")
	assertField(t, out, "Instance created", "2024-03-01T10:20:30Z")
	assert.Contains(t, out, "│ team │ payments │")
	assert.NotContains(t, out, "Throughput", "0 is not set")
	assert.NotContains(t, out, "CLUSTER")

	last := -1
	for _, h := range []string{"DB SNAPSHOT", "STORAGE", "SOURCE DATABASE", "TAGS (1)"} {
		i := strings.Index(out, h)
		assert.Greater(t, i, last, h)
		last = i
	}
}

func TestRenderRDSClusterSnapshot(t *testing.T) {
	created := time.Date(2024, 5, 2, 4, 0, 0, 0, time.UTC)
	out := Render("rds:b", marshal(t, types.DBClusterSnapshot{
		DBClusterSnapshotIdentifier: aws.String("rds:shop-aurora-2024-05-02-04-00"),
		DBClusterSnapshotArn:        aws.String("arn:aws:rds:us-east-1:000000000000:cluster-snapshot:rds:shop-aurora-2024-05-02-04-00"),
		DBClusterIdentifier:         aws.String("shop-aurora"),
		DbClusterResourceId:         aws.String("cluster-XYZ"),
		SnapshotType:                aws.String("automated"),
		Status:                      aws.String("available"),
		PercentProgress:             aws.Int32(100),
		Engine:                      aws.String("aurora-mysql"),
		EngineVersion:               aws.String("8.0.mysql_aurora.3.05.2"),
		EngineMode:                  aws.String("provisioned"),
		SnapshotCreateTime:          &created,
		AllocatedStorage:            aws.Int32(1),
		StorageEncrypted:            aws.Bool(false),
		AvailabilityZones:           []string{"us-east-1a", "us-east-1b"},
		Port:                        aws.Int32(0),
		ClusterCreateTime:           aws.Time(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)),
	}))

	assert.Contains(t, out, "DB CLUSTER SNAPSHOT")
	assertField(t, out, "Identifier", "rds:shop-aurora-2024-05-02-04-00")
	assertField(t, out, "Status", "available")
	assertField(t, out, "DB cluster", "shop-aurora")
	assertField(t, out, "Engine mode", "provisioned")
	assertField(t, out, "Resource ID", "cluster-XYZ")
	assertField(t, out, "Encrypted", "no")
	assertField(t, out, "Availability zone", "us-east-1a, us-east-1b")
	assertField(t, out, "Cluster created", "2023-01-01T00:00:00Z")
	assertField(t, out, "Created", "2024-05-02T04:00:00Z")
	assert.Contains(t, out, "The snapshot holds the DB cluster volume.")
	assert.NotContains(t, out, "GiB", "Aurora reports a placeholder size")
	assert.NotContains(t, out, "Port")
	assert.NotContains(t, out, "Originally created")
	assert.Contains(t, out, "TAGS (0)")
}

// A snapshot with only an identifier: no empty sections, no panic.
func TestRenderRDSSnapshotSparse(t *testing.T) {
	out := Render("rds:b", marshal(t, types.DBSnapshot{DBSnapshotIdentifier: aws.String("bare")}))
	assertField(t, out, "Identifier", "bare")
	assert.NotContains(t, out, "STORAGE")
	assert.NotContains(t, out, "SOURCE DATABASE")
}

// Another document shape gets the generic rendering.
func TestRenderRDSBackupOtherShape(t *testing.T) {
	out := Render("rds:b", `{"Foo": "bar"}`)
	assert.Contains(t, out, "bar")
	assert.NotContains(t, out, "SNAPSHOT")
}
