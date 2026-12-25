package render

import (
	"testing"

	"github.com/one2nc/cloudlens/internal/aws"
	"github.com/stretchr/testify/assert"
)

func TestMQRender(t *testing.T) {
	var mq MQ
	r := NewRow(8)
	err := mq.Render(aws.MQBrokerResp{
		BrokerId: "b-1", BrokerName: "orders", EngineType: "ACTIVEMQ", EngineVersion: "5.18",
		DeploymentMode: "ACTIVE_STANDBY_MULTI_AZ", State: "RUNNING", InstanceType: "mq.m5.large",
		Created: "2024-03-01 10:20:30", ConsoleURLs: []string{"https://b-1-1:8162", "https://b-1-2:8162"},
	}, "", &r)

	assert.Nil(t, err)
	assert.Equal(t, "b-1", r.ID, "row ID is the broker ID")
	assert.Equal(t, Fields{"b-1", "orders", "ActiveMQ 5.18", "ACTIVE_STANDBY_MULTI_AZ", "RUNNING", "mq.m5.large",
		"2024-03-01 10:20:30", "https://b-1-1:8162 https://b-1-2:8162"}, r.Fields)

	h := mq.Header()
	assert.Equal(t, len(h), len(r.Fields))
	for i, name := range []string{"Broker-Id", "Name", "Engine", "Deployment-Mode", "State", "Instance-Type", "Created", "Console-URL"} {
		assert.Equal(t, i, h.IndexOf(name, false), name)
	}
	// The highlighted letter of each sortable column is its sort key.
	for name, key := range map[string]byte{"Broker-Id": 'I', "Name": 'N', "Engine": 'g', "Deployment-Mode": 'M', "State": 'S', "Created": 't'} {
		c := h[h.IndexOf(name, false)]
		assert.Equal(t, key, c.Name[c.SortIndicatorIdx], name)
	}
}

// Fields missing from the API (no version, no URL yet) render as empty cells.
func TestMQRenderSparse(t *testing.T) {
	var mq MQ
	r := NewRow(8)
	assert.Nil(t, mq.Render(aws.MQBrokerResp{BrokerId: "b-2", EngineType: "RABBITMQ", State: "CREATION_IN_PROGRESS"}, "", &r))
	assert.Equal(t, Fields{"b-2", "", "RabbitMQ", "", "CREATION_IN_PROGRESS", "", "", ""}, r.Fields)

	r = NewRow(8)
	assert.Nil(t, mq.Render(aws.MQBrokerResp{EngineType: "NEWMQ", EngineVersion: "1"}, "", &r))
	assert.Equal(t, "NEWMQ 1", r.Fields[2])
}

func TestMQRenderWrongType(t *testing.T) {
	var mq MQ
	r := NewRow(8)
	assert.Error(t, mq.Render(aws.VpcResp{}, "", &r))
}
