package aws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mqStub answers the Amazon MQ REST-JSON API (ListBrokers, DescribeBroker,
// DescribeUser) from canned bodies. A body of the form "!<status> <type>"
// answers with that error instead. It records every request path and the
// highest number of requests it served at once.
type mqStub struct {
	// list pages keyed by the nextToken of the request ("" for the first).
	pages map[string]string
	// brokers: DescribeBroker bodies keyed by broker ID.
	brokers map[string]string
	// users: DescribeUser bodies keyed by "<broker>/<user>"; "" means a
	// default body with console access on.
	users map[string]string
	delay time.Duration

	mx               sync.Mutex
	requests         []string
	inFlight, maxPar int
}

func (s *mqStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mx.Lock()
		s.requests = append(s.requests, r.URL.Path+"?"+r.URL.RawQuery)
		s.inFlight++
		if s.inFlight > s.maxPar {
			s.maxPar = s.inFlight
		}
		s.mx.Unlock()
		defer func() {
			s.mx.Lock()
			s.inFlight--
			s.mx.Unlock()
		}()
		time.Sleep(s.delay)

		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		var body string
		var ok bool
		switch {
		case r.Method == http.MethodGet && len(parts) == 2 && parts[1] == "brokers":
			body, ok = s.pages[r.URL.Query().Get("nextToken")]
		case r.Method == http.MethodGet && len(parts) == 3 && parts[1] == "brokers":
			body, ok = s.brokers[parts[2]]
		case r.Method == http.MethodGet && len(parts) == 5 && parts[3] == "users":
			body, ok = s.users[parts[2]+"/"+parts[4]]
			if ok && body == "" {
				body = fmt.Sprintf(`{"brokerId":%q,"username":%q,"consoleAccess":true,"groups":["admins"]}`, parts[2], parts[4])
			}
		}
		if !ok {
			body = "!404 NotFoundException"
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(body, "!") {
			var status int
			var typ string
			_, _ = fmt.Sscanf(body, "!%d %s", &status, &typ)
			w.Header().Set("X-Amzn-ErrorType", typ)
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"message":"%s from stub"}`, typ)
			return
		}
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: aws.String(srv.URL),
	}
}

func (s *mqStub) paths(prefix string) []string {
	s.mx.Lock()
	defer s.mx.Unlock()
	var out []string
	for _, r := range s.requests {
		if strings.HasPrefix(r, prefix) {
			out = append(out, r)
		}
	}
	return out
}

func mqSummary(id, name, engine, mode, state string) string {
	return fmt.Sprintf(`{"brokerArn":"arn:aws:mq:us-east-1:000000000000:broker:%s:%s","brokerId":%q,"brokerName":%q,
"brokerState":%q,"created":"2024-03-01T10:20:30Z","deploymentMode":%q,"engineType":%q,"hostInstanceType":"mq.t3.micro"}`,
		name, id, id, name, state, mode, engine)
}

func TestGetMQBrokers(t *testing.T) {
	s := &mqStub{
		pages: map[string]string{
			"": `{"brokerSummaries":[` + mqSummary("b-1", "orders", "ACTIVEMQ", "ACTIVE_STANDBY_MULTI_AZ", "RUNNING") + `,` +
				mqSummary("b-2", "events", "RABBITMQ", "SINGLE_INSTANCE", "RUNNING") + `],"nextToken":"tok"}`,
			"tok": `{"brokerSummaries":[` + mqSummary("b-3", "new", "ACTIVEMQ", "SINGLE_INSTANCE", "CREATION_IN_PROGRESS") + `]}`,
		},
		brokers: map[string]string{
			"b-1": `{"brokerId":"b-1","engineVersion":"5.18","brokerInstances":[
{"consoleURL":"https://b-1-1.mq.us-east-1.amazonaws.com:8162","endpoints":["ssl://b-1-1:61617"],"ipAddress":"10.0.0.1"},
{"consoleURL":"https://b-1-2.mq.us-east-1.amazonaws.com:8162","endpoints":["ssl://b-1-2:61617"],"ipAddress":"10.0.0.2"}]}`,
			"b-2": "!403 ForbiddenException",
			"b-3": `{"brokerId":"b-3","engineVersion":"5.18","brokerInstances":[]}`,
		},
	}
	brokers, err := GetMQBrokers(s.config(t))
	require.NoError(t, err)
	require.Len(t, brokers, 3)

	created := time.Date(2024, 3, 1, 10, 20, 30, 0, time.UTC).Local().Format("2006-01-02 15:04:05")
	assert.Equal(t, MQBrokerResp{
		BrokerId: "b-1", BrokerName: "orders", BrokerArn: "arn:aws:mq:us-east-1:000000000000:broker:orders:b-1",
		EngineType: "ACTIVEMQ", EngineVersion: "5.18", DeploymentMode: "ACTIVE_STANDBY_MULTI_AZ", State: "RUNNING",
		InstanceType: "mq.t3.micro", Created: created,
		ConsoleURLs: []string{"https://b-1-1.mq.us-east-1.amazonaws.com:8162", "https://b-1-2.mq.us-east-1.amazonaws.com:8162"},
	}, brokers[0])
	// A failed DescribeBroker keeps the broker, without version or URL.
	assert.Equal(t, "b-2", brokers[1].BrokerId)
	assert.Equal(t, "RABBITMQ", brokers[1].EngineType)
	assert.Equal(t, "", brokers[1].EngineVersion)
	assert.Nil(t, brokers[1].ConsoleURLs)
	// A broker being created has no console URL yet.
	assert.Equal(t, "CREATION_IN_PROGRESS", brokers[2].State)
	assert.Nil(t, brokers[2].ConsoleURLs)

	list := s.paths("/v1/brokers?")
	require.Len(t, list, 2)
	assert.Contains(t, list[0], "maxResults=100")
	assert.NotContains(t, list[0], "nextToken")
	assert.Contains(t, list[1], "nextToken=tok")
	// One DescribeBroker per broker; no other calls.
	assert.ElementsMatch(t, []string{"/v1/brokers/b-1?", "/v1/brokers/b-2?", "/v1/brokers/b-3?"}, s.paths("/v1/brokers/"))
}

func TestGetMQBrokersBoundsDescribeCalls(t *testing.T) {
	s := &mqStub{pages: map[string]string{}, brokers: map[string]string{}, delay: 20 * time.Millisecond}
	var items []string
	for i := 0; i < 12; i++ {
		id := fmt.Sprintf("b-%02d", i)
		items = append(items, mqSummary(id, "n"+id, "ACTIVEMQ", "SINGLE_INSTANCE", "RUNNING"))
		s.brokers[id] = fmt.Sprintf(`{"brokerId":%q,"brokerInstances":[{"consoleURL":"https://%s"}]}`, id, id)
	}
	s.pages[""] = `{"brokerSummaries":[` + strings.Join(items, ",") + `]}`

	brokers, err := GetMQBrokers(s.config(t))
	require.NoError(t, err)
	require.Len(t, brokers, 12)
	for _, b := range brokers {
		assert.Equal(t, []string{"https://" + b.BrokerId}, b.ConsoleURLs)
	}
	assert.Len(t, s.paths("/v1/brokers/"), 12)
	assert.LessOrEqual(t, s.maxPar, mqWorkers)
	assert.Greater(t, s.maxPar, 1, "describe calls should overlap")
}

// Amazon MQ is a LocalStack Pro service: on the community edition the list
// call fails. The error must come back, not a panic or a partial list.
func TestGetMQBrokersListFails(t *testing.T) {
	for name, pages := range map[string]map[string]string{
		"first page":  {"": "!501 InternalFailure"},
		"second page": {"": `{"brokerSummaries":[` + mqSummary("b-1", "a", "ACTIVEMQ", "SINGLE_INSTANCE", "RUNNING") + `],"nextToken":"t"}`, "t": "!403 ForbiddenException"},
	} {
		t.Run(name, func(t *testing.T) {
			s := &mqStub{pages: pages}
			brokers, err := GetMQBrokers(s.config(t))
			assert.Error(t, err)
			assert.Nil(t, brokers)
			assert.Empty(t, s.paths("/v1/brokers/"), "no DescribeBroker after a failed list")
		})
	}
}

// Only the enum members are required in a BrokerSummary; every pointer field
// may be missing.
func TestGetMQBrokersSparseSummary(t *testing.T) {
	s := &mqStub{
		pages:   map[string]string{"": `{"brokerSummaries":[{"deploymentMode":"SINGLE_INSTANCE","engineType":"ACTIVEMQ"},{"brokerId":"b-1","deploymentMode":"SINGLE_INSTANCE","engineType":"RABBITMQ"}]}`},
		brokers: map[string]string{"b-1": `{"brokerInstances":[{},{"consoleURL":""},{"consoleURL":"https://b-1"}]}`},
	}
	brokers, err := GetMQBrokers(s.config(t))
	require.NoError(t, err)
	require.Len(t, brokers, 2)
	assert.Equal(t, MQBrokerResp{EngineType: "ACTIVEMQ", DeploymentMode: "SINGLE_INSTANCE"}, brokers[0])
	assert.Equal(t, []string{"https://b-1"}, brokers[1].ConsoleURLs)
	assert.Equal(t, []string{"/v1/brokers/b-1?"}, s.paths("/v1/brokers/"), "no DescribeBroker without an ID")
}

func TestGetMQConsoleURLs(t *testing.T) {
	s := &mqStub{brokers: map[string]string{
		"b-1": `{"brokerInstances":[{"consoleURL":"https://a"},{"consoleURL":"https://b"}]}`,
		"b-2": `{"brokerState":"CREATION_IN_PROGRESS"}`,
	}}
	cfg := s.config(t)

	urls, err := GetMQConsoleURLs(cfg, "b-1")
	require.NoError(t, err)
	assert.Equal(t, []string{"https://a", "https://b"}, urls)

	urls, err = GetMQConsoleURLs(cfg, "b-2")
	require.NoError(t, err)
	assert.Empty(t, urls)

	_, err = GetMQConsoleURLs(cfg, "b-missing")
	assert.ErrorContains(t, err, "NotFoundException")
}

func TestGetMQBrokerDescriptionActiveMQ(t *testing.T) {
	s := &mqStub{
		brokers: map[string]string{"b-1": `{"brokerId":"b-1","brokerName":"orders","engineType":"ACTIVEMQ","engineVersion":"5.18",
"brokerInstances":[{"consoleURL":"https://b-1-1:8162","endpoints":["ssl://b-1-1:61617"]}],
"users":[{"username":"admin"},{"username":"app","pendingChange":"UPDATE"},{"username":"gone"}],
"tags":{"team":"core"}}`},
		users: map[string]string{
			"b-1/admin": "",
			"b-1/app":   `{"username":"app","consoleAccess":false,"replicationUser":false}`,
			"b-1/gone":  "!404 NotFoundException",
		},
	}
	raw, err := GetMQBrokerDescription(s.config(t), "b-1")
	require.NoError(t, err)

	var doc map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	assert.NotContains(t, doc, "ResultMetadata")
	assert.Equal(t, "b-1", doc["BrokerId"])
	assert.Equal(t, "https://b-1-1:8162", doc["BrokerInstances"].([]any)[0].(map[string]any)["ConsoleURL"])
	assert.Equal(t, map[string]any{"team": "core"}, doc["Tags"])
	users := doc["Users"].([]any)
	require.Len(t, users, 3)
	assert.Equal(t, map[string]any{"Username": "admin", "ConsoleAccess": true, "Groups": []any{"admins"}}, users[0])
	assert.Equal(t, map[string]any{"Username": "app", "PendingChange": "UPDATE", "ConsoleAccess": false, "ReplicationUser": false}, users[1])
	assert.Equal(t, "gone", users[2].(map[string]any)["Username"])
	assert.Contains(t, users[2].(map[string]any)["DetailsError"], "NotFoundException")
	assert.NotContains(t, raw, "Password")
}

// The API has returned the engine type as "ActiveMQ": users are still described.
func TestGetMQBrokerDescriptionMixedCaseEngine(t *testing.T) {
	s := &mqStub{
		brokers: map[string]string{"b-1": `{"brokerId":"b-1","engineType":"ActiveMQ","users":[{"username":"admin"}]}`},
		users:   map[string]string{"b-1/admin": ""},
	}
	raw, err := GetMQBrokerDescription(s.config(t), "b-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"ConsoleAccess": true`)
	assert.Len(t, s.paths("/v1/brokers/b-1/users/"), 1)
}

// RabbitMQ users are not managed through the Amazon MQ API: no DescribeUser.
func TestGetMQBrokerDescriptionRabbitMQ(t *testing.T) {
	s := &mqStub{brokers: map[string]string{"b-1": `{"brokerId":"b-1","engineType":"RABBITMQ"}`}}
	raw, err := GetMQBrokerDescription(s.config(t), "b-1")
	require.NoError(t, err)
	assert.Contains(t, raw, `"Users": []`)
	assert.Empty(t, s.paths("/v1/brokers/b-1/users"))
}

func TestGetMQBrokerDescriptionCapsUserDetails(t *testing.T) {
	var names []string
	users := map[string]string{}
	for i := 0; i < mqMaxUserDetails+3; i++ {
		n := fmt.Sprintf("u%03d", i)
		names = append(names, fmt.Sprintf(`{"username":%q}`, n))
		users["b-1/"+n] = ""
	}
	s := &mqStub{
		brokers: map[string]string{"b-1": `{"brokerId":"b-1","engineType":"ACTIVEMQ","users":[` + strings.Join(names, ",") + `]}`},
		users:   users,
	}
	raw, err := GetMQBrokerDescription(s.config(t), "b-1")
	require.NoError(t, err)

	var doc MQBrokerDescription
	require.NoError(t, json.Unmarshal([]byte(raw), &doc))
	require.Len(t, doc.Users, mqMaxUserDetails+3)
	assert.Len(t, s.paths("/v1/brokers/b-1/users/"), mqMaxUserDetails)
	assert.NotNil(t, doc.Users[mqMaxUserDetails-1].ConsoleAccess)
	assert.Nil(t, doc.Users[mqMaxUserDetails].ConsoleAccess)
	assert.Contains(t, doc.Users[mqMaxUserDetails].DetailsError, "only the first 50 users")
	assert.LessOrEqual(t, s.maxPar, mqWorkers)
}

func TestGetMQBrokerDescriptionNotFound(t *testing.T) {
	s := &mqStub{}
	raw, err := GetMQBrokerDescription(s.config(t), "b-x")
	assert.ErrorContains(t, err, "NotFoundException")
	assert.Equal(t, "", raw)
	assert.Empty(t, s.paths("/v1/brokers/b-x/users"))
}
