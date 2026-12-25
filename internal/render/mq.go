package render

import (
	"fmt"
	"strings"

	"github.com/derailed/tview"
	"github.com/one2nc/cloudlens/internal/aws"
)

// MQ renders Amazon MQ brokers.
type MQ struct {
}

// Header returns a header row.
func (MQ) Header() Header {
	return Header{
		HeaderColumn{Name: "Broker-Id", SortIndicatorIdx: 7, Align: tview.AlignLeft},
		HeaderColumn{Name: "Name", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Engine", SortIndicatorIdx: 2, Align: tview.AlignLeft},
		HeaderColumn{Name: "Deployment-Mode", SortIndicatorIdx: 11, Align: tview.AlignLeft},
		HeaderColumn{Name: "State", SortIndicatorIdx: 0, Align: tview.AlignLeft},
		HeaderColumn{Name: "Instance-Type", SortIndicatorIdx: -1, Align: tview.AlignLeft},
		HeaderColumn{Name: "Created", SortIndicatorIdx: 4, Align: tview.AlignLeft},
		HeaderColumn{Name: "Console-URL", SortIndicatorIdx: -1, Align: tview.AlignLeft},
	}
}

// Render renders a broker row. The row ID is the broker ID.
func (MQ) Render(o interface{}, ns string, row *Row) error {
	b, ok := o.(aws.MQBrokerResp)
	if !ok {
		return fmt.Errorf("expected aws.MQBrokerResp, but got %T", o)
	}

	row.ID = b.BrokerId
	row.Fields = Fields{
		b.BrokerId,
		b.BrokerName,
		mqEngine(b.EngineType, b.EngineVersion),
		b.DeploymentMode,
		b.State,
		b.InstanceType,
		b.Created,
		strings.Join(b.ConsoleURLs, " "),
	}
	return nil
}

var mqEngineNames = map[string]string{
	"ACTIVEMQ": "ActiveMQ",
	"RABBITMQ": "RabbitMQ",
}

// mqEngine names an engine and its version: "ActiveMQ 5.18".
func mqEngine(engine, version string) string {
	if n, ok := mqEngineNames[strings.ToUpper(engine)]; ok {
		engine = n
	}
	return strings.TrimSpace(engine + " " + version)
}
