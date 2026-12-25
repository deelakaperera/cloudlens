package dao

import (
	"context"
	"errors"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

// errNoAWSSession is returned when the context holds no AWS config.
var errNoAWSSession = errors.New("no AWS session in context")

// MQ lists and describes Amazon MQ brokers.
type MQ struct {
	Accessor
	ctx context.Context
}

func (m *MQ) Init(ctx context.Context) {
	m.ctx = ctx
}

func (m *MQ) List(ctx context.Context) ([]Object, error) {
	cfg, ok := ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return nil, errNoAWSSession
	}
	brokers, err := aws.GetMQBrokers(cfg)
	if err != nil {
		return nil, err
	}
	objs := make([]Object, len(brokers))
	for i, b := range brokers {
		objs[i] = b
	}
	return objs, nil
}

func (m *MQ) Get(ctx context.Context, path string) (Object, error) {
	return nil, nil
}

// Describe returns the describe document of the broker with ID brokerId.
func (m *MQ) Describe(brokerId string) (string, error) {
	if m.ctx == nil {
		return "", errNoAWSSession
	}
	cfg, ok := m.ctx.Value(internal.KeySession).(awsV2.Config)
	if !ok {
		return "", errNoAWSSession
	}
	return aws.GetMQBrokerDescription(cfg, brokerId)
}
