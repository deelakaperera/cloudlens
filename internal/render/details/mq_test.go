package details

import (
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mq"
	"github.com/aws/aws-sdk-go-v2/service/mq/types"
	cl "github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

// mqActiveStandby is the describe document (aws.MQBrokerDescription) of an
// ActiveMQ active/standby broker, as GetMQBrokerDescription marshals it.
func mqActiveStandby(t *testing.T) string {
	return marshal(t, cl.MQBrokerDescription{
		DescribeBrokerOutput: &mq.DescribeBrokerOutput{
			BrokerId:                aws.String("b-1234"),
			BrokerName:              aws.String("orders"),
			BrokerArn:               aws.String("arn:aws:mq:us-east-1:000000000000:broker:orders:b-1234"),
			BrokerState:             types.BrokerStateRunning,
			EngineType:              types.EngineTypeActivemq,
			EngineVersion:           aws.String("5.18"),
			PendingEngineVersion:    aws.String("5.19"),
			DeploymentMode:          types.DeploymentModeActiveStandbyMultiAz,
			HostInstanceType:        aws.String("mq.m5.large"),
			StorageType:             types.BrokerStorageTypeEfs,
			AuthenticationStrategy:  types.AuthenticationStrategySimple,
			AutoMinorVersionUpgrade: aws.Bool(true),
			PubliclyAccessible:      aws.Bool(false),
			Created:                 aws.Time(time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC)),
			SubnetIds:               []string{"subnet-a", "subnet-b"},
			SecurityGroups:          []string{"sg-1"},
			EncryptionOptions:       &types.EncryptionOptions{UseAwsOwnedKey: aws.Bool(true)},
			Logs:                    &types.LogsSummary{General: aws.Bool(true), Audit: aws.Bool(false)},
			MaintenanceWindowStartTime: &types.WeeklyStartTime{
				DayOfWeek: types.DayOfWeekSunday, TimeOfDay: aws.String("03:00"), TimeZone: aws.String("UTC"),
			},
			Configurations: &types.Configurations{Current: &types.ConfigurationId{Id: aws.String("c-1"), Revision: aws.Int32(2)}},
			BrokerInstances: []types.BrokerInstance{
				{ConsoleURL: aws.String("https://b-1234-1.mq.us-east-1.amazonaws.com:8162"), IpAddress: aws.String("10.0.1.5"),
					Endpoints: []string{"ssl://b-1234-1.mq.us-east-1.amazonaws.com:61617", "amqp+ssl://b-1234-1.mq.us-east-1.amazonaws.com:5671"}},
				{ConsoleURL: aws.String("https://b-1234-2.mq.us-east-1.amazonaws.com:8162"), IpAddress: aws.String("10.0.2.5"),
					Endpoints: []string{"ssl://b-1234-2.mq.us-east-1.amazonaws.com:61617"}},
			},
			Tags: map[string]string{"team": "core", "env": "dev"},
		},
		Users: []cl.MQUser{
			{Username: "admin", ConsoleAccess: aws.Bool(true), Groups: []string{"admins", "ops"}},
			{Username: "app", ConsoleAccess: aws.Bool(false), PendingChange: "UPDATE", ReplicationUser: aws.Bool(false)},
			{Username: "gone", DetailsError: "NotFoundException: no such user"},
		},
	})
}

func TestRenderMQBroker(t *testing.T) {
	out := Render("mq", mqActiveStandby(t))

	// The console URLs come first.
	assert.True(t, strings.HasPrefix(out, "WEB CONSOLE\n───────────\n"), out)
	assert.Contains(t, out, "URL (instance 1)   https://b-1234-1.mq.us-east-1.amazonaws.com:8162\n")
	assert.Contains(t, out, "URL (instance 2)   https://b-1234-2.mq.us-east-1.amazonaws.com:8162\n")
	assert.Contains(t, out, "Only the active instance serves the console")
	assert.Contains(t, out, "Sign in            a broker user with console access (see USERS)\n")
	assert.Contains(t, out, "Password           set at creation or on update; not retrievable from AWS\n")
	assert.Less(t, strings.Index(out, "WEB CONSOLE"), strings.Index(out, "BROKER\n"))

	for _, want := range []string{
		"Broker ID            b-1234\n",
		"Engine               ActiveMQ 5.18 (pending: 5.19)\n",
		"Deployment mode      ACTIVE_STANDBY_MULTI_AZ\n",
		"Instance type        mq.m5.large\n",
		"Maintenance window   SUNDAY 03:00 UTC\n",
		"Created              2024-03-01T10:20:30Z\n",
		"Encryption           AWS owned key\n",
		"Configuration        c-1 (revision 2)\n",
		"Logs                 general\n",
		"Publicly accessible   false\n",
		"Subnets               subnet-a\n                      subnet-b\n",
		"Security groups       sg-1\n",
		"BROKER INSTANCES (2)",
		"  IP address    10.0.1.5\n",
		"  Endpoints     ssl://b-1234-1.mq.us-east-1.amazonaws.com:61617\n                amqp+ssl://b-1234-1.mq.us-east-1.amazonaws.com:5671\n",
		"USERS (3)",
		"│ admin    │ yes            │ admins, ops │                  │                │",
		"│ app      │ no             │             │ no               │ UPDATE         │",
		"│ gone     │ ?              │             │                  │                │",
		"(gone: NotFoundException: no such user)\n",
		mqPasswordNote + "\n",
		"TAGS (2)",
		"│ env  │ dev   │",
	} {
		assert.Contains(t, out, want)
	}
	// Tags sort by key.
	assert.Less(t, strings.Index(out, "│ env "), strings.Index(out, "│ team "))
	assert.NotContains(t, out, "ACTIONS REQUIRED")
}

// A single-instance broker has one URL and no active/standby note.
func TestRenderMQBrokerSingleInstance(t *testing.T) {
	out := Render("mq", `{"BrokerId":"b-1","EngineType":"ACTIVEMQ","BrokerState":"RUNNING",
"BrokerInstances":[{"ConsoleURL":"https://b-1-1:8162","Endpoints":["ssl://b-1-1:61617"]}],"Users":[]}`)
	assert.Contains(t, out, "WEB CONSOLE\n───────────\nURL        https://b-1-1:8162\nSign in    ")
	assert.NotContains(t, out, "active instance")
	assert.Contains(t, out, "USERS (0)\n─────────\n(none)\n"+mqPasswordNote)
	assert.Contains(t, out, "TAGS (0)")
}

func TestRenderMQBrokerCases(t *testing.T) {
	for name, tc := range map[string]struct {
		doc       string
		want, not []string
	}{
		"being created: no URL yet": {
			doc:  `{"BrokerId":"b-1","BrokerState":"CREATION_IN_PROGRESS","EngineType":"ACTIVEMQ","BrokerInstances":[]}`,
			want: []string{"(no console URL yet: the broker is CREATION_IN_PROGRESS)", "BROKER INSTANCES (0)\n────────────────────\n(none)"},
		},
		"no state, no instances key": {
			doc:  `{"BrokerId":"b-1"}`,
			want: []string{"(no console URL yet: the broker is not running)", "USERS (0)"},
		},
		"rabbitmq has no API users": {
			doc: `{"BrokerId":"b-1","EngineType":"RABBITMQ","EngineVersion":"3.13","BrokerInstances":[{"ConsoleURL":"https://b-1.mq.us-east-1.amazonaws.com","Endpoints":["amqps://b-1.mq.us-east-1.amazonaws.com:5671"]}],"Users":[]}`,
			want: []string{
				"URL        https://b-1.mq.us-east-1.amazonaws.com\n",
				"Sign in    the RabbitMQ admin user set when the broker was created\n",
				"Engine      RabbitMQ 3.13\n",
				"(none: RabbitMQ users are managed in the RabbitMQ web console, not through the Amazon MQ API)",
				mqPasswordNote,
			},
			not: []string{"IP address", "NETWORK"},
		},
		"plain DescribeBroker users": {
			doc:  `{"BrokerId":"b-1","EngineType":"ACTIVEMQ","Users":[{"Username":"admin","PendingChange":"CREATE"}]}`,
			want: []string{"│ admin    │                │        │                  │ CREATE         │"},
		},
		"customer KMS key and actions required": {
			doc: `{"BrokerId":"b-1","EncryptionOptions":{"KmsKeyId":"arn:aws:kms:k","UseAwsOwnedKey":false},"Logs":{"General":false,"Audit":false},
"ActionsRequired":[{"ActionRequiredCode":"CR_CONFIGURATION","ActionRequiredInfo":"reboot needed"}],"PendingSecurityGroups":["sg-2"],"SecurityGroups":["sg-1"]}`,
			want: []string{"Encryption   KMS key arn:aws:kms:k\n", "Logs         off\n", "ACTIONS REQUIRED (1)", "│ CR_CONFIGURATION │ reboot needed │", "Security groups   sg-1 (pending: sg-2)\n"},
		},
		"null and wrong-typed fields": {
			doc:  `{"BrokerId":"b-1","BrokerInstances":[null,{"ConsoleURL":null,"Endpoints":null}],"Users":[null,{"Username":"u","Groups":null}],"Tags":null,"SubnetIds":"x"}`,
			want: []string{"(no console URL yet", "BROKER INSTANCES (2)", "USERS (1)", "TAGS (0)"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			out := Render("mq", tc.doc)
			for _, w := range tc.want {
				assert.Contains(t, out, w)
			}
			for _, n := range tc.not {
				assert.NotContains(t, out, n)
			}
		})
	}
}

// A document without a BrokerId is not a broker: the generic rendering runs.
func TestRenderMQNotABroker(t *testing.T) {
	out := Render("mq", `{"Message":"hello"}`)
	assert.NotContains(t, out, "WEB CONSOLE")
	assert.Contains(t, out, "hello")
}
