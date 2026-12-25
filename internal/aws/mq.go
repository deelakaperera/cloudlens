package aws

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mq"
	"github.com/aws/aws-sdk-go-v2/service/mq/types"
	"github.com/rs/zerolog/log"
)

const (
	// mqWorkers bounds the concurrent DescribeBroker / DescribeUser calls.
	mqWorkers = 5
	// mqMaxUserDetails bounds the DescribeUser calls of one broker describe.
	// Users past it are listed by name only.
	mqMaxUserDetails = 50
	// mqTimeFormat sorts as text, so the Created column sorts by time.
	mqTimeFormat = "2006-01-02 15:04:05"
)

// MQBrokerResp is one row of the Amazon MQ broker list.
type MQBrokerResp struct {
	BrokerId       string
	BrokerName     string
	BrokerArn      string
	EngineType     string
	EngineVersion  string
	DeploymentMode string
	State          string
	InstanceType   string
	Created        string
	// ConsoleURLs has one web console URL per broker instance: two for an
	// active/standby broker. Empty when the broker has none yet (e.g. while it
	// is being created) or when DescribeBroker failed.
	ConsoleURLs []string
}

// GetMQBrokers lists the Amazon MQ brokers of the region. ListBrokers does
// not return the engine version or the console URLs, so each broker is also
// described, mqWorkers at a time. A failed DescribeBroker leaves those fields
// empty; a failed ListBrokers page fails the whole list.
func GetMQBrokers(cfg awsV2.Config) ([]MQBrokerResp, error) {
	client := mq.NewFromConfig(cfg)
	ctx := context.Background()

	var brokers []MQBrokerResp
	p := mq.NewListBrokersPaginator(client, &mq.ListBrokersInput{MaxResults: awsV2.Int32(100)})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			log.Info().Msg(fmt.Sprintf("Error listing Amazon MQ brokers: %v", err))
			return nil, err
		}
		for _, b := range page.BrokerSummaries {
			brokers = append(brokers, MQBrokerResp{
				BrokerId:       awsV2.ToString(b.BrokerId),
				BrokerName:     awsV2.ToString(b.BrokerName),
				BrokerArn:      awsV2.ToString(b.BrokerArn),
				EngineType:     string(b.EngineType),
				DeploymentMode: string(b.DeploymentMode),
				State:          string(b.BrokerState),
				InstanceType:   awsV2.ToString(b.HostInstanceType),
				Created:        mqTime(b.Created),
			})
		}
	}

	forEachBounded(len(brokers), func(i int) {
		b := &brokers[i]
		if b.BrokerId == "" {
			return
		}
		out, err := client.DescribeBroker(ctx, &mq.DescribeBrokerInput{BrokerId: awsV2.String(b.BrokerId)})
		if err != nil {
			log.Warn().Msg(fmt.Sprintf("Error describing Amazon MQ broker %s: %v", b.BrokerId, err))
			return
		}
		b.EngineVersion = awsV2.ToString(out.EngineVersion)
		b.ConsoleURLs = consoleURLs(out.BrokerInstances)
	})
	return brokers, nil
}

// GetMQConsoleURLs returns the current web console URLs of a broker, one per
// broker instance.
func GetMQConsoleURLs(cfg awsV2.Config, brokerId string) ([]string, error) {
	out, err := mq.NewFromConfig(cfg).DescribeBroker(context.Background(), &mq.DescribeBrokerInput{BrokerId: awsV2.String(brokerId)})
	if err != nil {
		return nil, err
	}
	return consoleURLs(out.BrokerInstances), nil
}

// MQUser is a broker user as the describe document shows it: the
// UserSummary of DescribeBroker plus, for ActiveMQ, the DescribeUser fields.
// Amazon MQ never returns passwords.
type MQUser struct {
	Username        string
	PendingChange   string   `json:",omitempty"`
	ConsoleAccess   *bool    `json:",omitempty"`
	Groups          []string `json:",omitempty"`
	ReplicationUser *bool    `json:",omitempty"`
	// DetailsError is set when DescribeUser failed or was skipped for this user.
	DetailsError string `json:",omitempty"`
}

// MQBrokerDescription is the describe document of a broker: the
// DescribeBroker output with Users replaced by the richer MQUser list.
type MQBrokerDescription struct {
	*mq.DescribeBrokerOutput
	// Shadow the embedded fields: ResultMetadata carries nothing for a
	// reader, and Users is replaced by the MQUser list.
	ResultMetadata *struct{} `json:"ResultMetadata,omitempty"`
	Users          []MQUser  `json:"Users"`
}

// GetMQBrokerDescription returns the JSON describe document of a broker.
func GetMQBrokerDescription(cfg awsV2.Config, brokerId string) (string, error) {
	client := mq.NewFromConfig(cfg)
	ctx := context.Background()
	out, err := client.DescribeBroker(ctx, &mq.DescribeBrokerInput{BrokerId: awsV2.String(brokerId)})
	if err != nil {
		log.Info().Msg(fmt.Sprintf("Error describing Amazon MQ broker %s: %v", brokerId, err))
		return "", err
	}

	desc := MQBrokerDescription{DescribeBrokerOutput: out, Users: []MQUser{}}
	for _, u := range out.Users {
		desc.Users = append(desc.Users, MQUser{
			Username:      awsV2.ToString(u.Username),
			PendingChange: string(u.PendingChange),
		})
	}
	// Console access and groups come from DescribeUser, which only ActiveMQ
	// brokers support: RabbitMQ users live in the broker itself.
	// The API has returned "ActiveMQ" as well as "ACTIVEMQ".
	if strings.EqualFold(string(out.EngineType), string(types.EngineTypeActivemq)) {
		forEachBounded(len(desc.Users), func(i int) {
			u := &desc.Users[i]
			if i >= mqMaxUserDetails {
				u.DetailsError = fmt.Sprintf("not described: only the first %d users are", mqMaxUserDetails)
				return
			}
			uo, err := client.DescribeUser(ctx, &mq.DescribeUserInput{BrokerId: awsV2.String(brokerId), Username: awsV2.String(u.Username)})
			if err != nil {
				log.Warn().Msg(fmt.Sprintf("Error describing Amazon MQ user %s of %s: %v", u.Username, brokerId, err))
				u.DetailsError = err.Error()
				return
			}
			u.ConsoleAccess = uo.ConsoleAccess
			u.Groups = uo.Groups
			u.ReplicationUser = uo.ReplicationUser
		})
	}

	b, err := json.MarshalIndent(desc, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func consoleURLs(instances []types.BrokerInstance) []string {
	var urls []string
	for _, in := range instances {
		if u := awsV2.ToString(in.ConsoleURL); u != "" {
			urls = append(urls, u)
		}
	}
	return urls
}

// mqTime formats a broker time in the local time zone; "" when unset.
func mqTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Local().Format(mqTimeFormat)
}

// forEachBounded calls f(0..n-1) on at most mqWorkers goroutines and waits.
func forEachBounded(n int, f func(i int)) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, mqWorkers)
	for i := 0; i < n; i++ {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer func() { <-sem; wg.Done() }()
			f(i)
		}(i)
	}
	wg.Wait()
}
