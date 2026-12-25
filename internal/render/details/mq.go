package details

import (
	"fmt"
	"strings"
)

// mqPasswordNote says where the password of a broker user comes from:
// Amazon MQ never returns passwords.
const mqPasswordNote = "Passwords are set when a user is created or updated; Amazon MQ cannot return them."

// mqBroker renders the Amazon MQ broker describe document
// (aws.MQBrokerDescription): the DescribeBroker output, with Users holding
// aws.MQUser entries. A plain DescribeBroker output renders too.
func mqBroker(p *page, doc any) bool {
	b := obj(doc)
	if b == nil || strAt(b, "BrokerId") == "" {
		return false
	}
	engine := mqEngineName(strAt(b, "EngineType"))
	rabbit := strings.EqualFold(strAt(b, "EngineType"), "RABBITMQ")

	instances := arr(at(b, "BrokerInstances"))
	var urls []string
	for _, in := range instances {
		if u := strAt(in, "ConsoleURL"); u != "" {
			urls = append(urls, u)
		}
	}
	signIn := "a broker user with console access (see USERS)"
	if rabbit {
		signIn = "the RabbitMQ admin user set when the broker was created"
	}
	var ff []field
	switch len(urls) {
	case 0:
	case 1:
		ff = append(ff, field{"URL", urls[0]})
	default:
		for i, u := range urls {
			ff = append(ff, field{fmt.Sprintf("URL (instance %d)", i+1), u})
		}
	}
	ff = append(ff,
		field{"Sign in", signIn},
		field{"Password", "set at creation or on update; not retrievable from AWS"},
	)
	p.heading(0, "WEB CONSOLE")
	if len(urls) == 0 {
		p.line(0, "(no console URL yet: the broker is "+firstNonEmpty(strAt(b, "BrokerState"), "not running")+")")
	}
	p.fields(0, ff)
	if len(urls) > 1 {
		p.line(0, "Only the active instance serves the console: if one URL does not load, use the other.")
	}

	p.heading(0, "BROKER")
	p.fields(0, []field{
		{"Broker ID", strAt(b, "BrokerId")},
		{"Name", strAt(b, "BrokerName")},
		{"State", strAt(b, "BrokerState")},
		{"Engine", pending(strings.TrimSpace(engine+" "+strAt(b, "EngineVersion")), strAt(b, "PendingEngineVersion"))},
		{"Deployment mode", strAt(b, "DeploymentMode")},
		{"Instance type", pending(strAt(b, "HostInstanceType"), strAt(b, "PendingHostInstanceType"))},
		{"Storage", strAt(b, "StorageType")},
		{"Authentication", pending(strAt(b, "AuthenticationStrategy"), strAt(b, "PendingAuthenticationStrategy"))},
		{"Auto minor upgrade", strAt(b, "AutoMinorVersionUpgrade")},
		{"Maintenance window", strings.TrimSpace(strings.Join([]string{
			strAt(b, "MaintenanceWindowStartTime", "DayOfWeek"),
			strAt(b, "MaintenanceWindowStartTime", "TimeOfDay"),
			strAt(b, "MaintenanceWindowStartTime", "TimeZone"),
		}, " "))},
		{"Created", strAt(b, "Created")},
		{"Encryption", mqEncryption(at(b, "EncryptionOptions"))},
		{"Configuration", mqConfiguration(at(b, "Configurations", "Current"))},
		{"Logs", mqLogs(at(b, "Logs"))},
		{"Data replication", strAt(b, "DataReplicationMode")},
		{"ARN", strAt(b, "BrokerArn")},
	})

	if actions := arr(at(b, "ActionsRequired")); len(actions) > 0 {
		var rows [][]string
		for _, a := range actions {
			rows = append(rows, []string{strAt(a, "ActionRequiredCode"), strAt(a, "ActionRequiredInfo")})
		}
		p.heading(0, fmt.Sprintf("ACTIONS REQUIRED (%d)", len(rows)))
		p.table(0, []string{"Code", "Info"}, rows)
	}

	section(p, "NETWORK", []field{
		{"Publicly accessible", strAt(b, "PubliclyAccessible")},
		{"Subnets", strings.Join(strs(at(b, "SubnetIds")), "\n")},
		{"Security groups", pending(strings.Join(strs(at(b, "SecurityGroups")), ", "), strings.Join(strs(at(b, "PendingSecurityGroups")), ", "))},
	})

	p.heading(0, fmt.Sprintf("BROKER INSTANCES (%d)", len(instances)))
	if len(instances) == 0 {
		p.line(0, "(none)")
	}
	for i, in := range instances {
		if i > 0 {
			p.gap()
		}
		p.line(0, fmt.Sprintf("Instance %d", i+1))
		p.fields(2, []field{
			{"Console URL", strAt(in, "ConsoleURL")},
			{"IP address", strAt(in, "IpAddress")},
			{"Endpoints", strings.Join(strs(at(in, "Endpoints")), "\n")},
		})
	}

	writeMQUsers(p, at(b, "Users"), rabbit)
	writeMapTags(p, at(b, "Tags"))
	return true
}

// section writes a heading and its fields; nothing when every value is empty.
func section(p *page, title string, ff []field) {
	for _, f := range ff {
		if f.val != "" {
			p.heading(0, title)
			p.fields(0, ff)
			return
		}
	}
}

// writeMQUsers writes the USERS table. Users of the describe document carry
// the DescribeUser fields (ConsoleAccess, Groups, ReplicationUser); a plain
// DescribeBroker output has names and pending changes only.
func writeMQUsers(p *page, users any, rabbit bool) {
	list := arr(users)
	var rows [][]string
	var notes []string
	for _, u := range list {
		if obj(u) == nil {
			continue
		}
		name := strAt(u, "Username")
		console := yesNo(strAt(u, "ConsoleAccess"))
		if e := strAt(u, "DetailsError"); e != "" {
			console = "?"
			notes = append(notes, name+": "+e)
		}
		rows = append(rows, []string{
			name,
			console,
			strings.Join(strs(at(u, "Groups")), ", "),
			yesNo(strAt(u, "ReplicationUser")),
			strAt(u, "PendingChange"),
		})
	}
	p.heading(0, fmt.Sprintf("USERS (%d)", len(rows)))
	if len(rows) == 0 && rabbit {
		p.line(0, "(none: RabbitMQ users are managed in the RabbitMQ web console, not through the Amazon MQ API)")
	} else {
		p.table(0, []string{"Username", "Console access", "Groups", "Replication user", "Pending change"}, rows)
	}
	for _, n := range notes {
		p.line(0, "("+n+")")
	}
	p.line(0, mqPasswordNote)
}

// writeMapTags writes the TAGS table of a tag map ({"key": "value"}), the
// shape Amazon MQ uses.
func writeMapTags(p *page, tags any) {
	var rows [][]string
	if o := obj(tags); o != nil {
		for _, k := range o.keys {
			rows = append(rows, []string{k, str(o.get(k))})
		}
	}
	p.tags(0, fmt.Sprintf("TAGS (%d)", len(rows)), rows)
}

var mqEngines = map[string]string{
	"ACTIVEMQ": "ActiveMQ",
	"RABBITMQ": "RabbitMQ",
}

func mqEngineName(e string) string {
	if n, ok := mqEngines[strings.ToUpper(e)]; ok {
		return n
	}
	return e
}

func mqEncryption(enc any) string {
	if obj(enc) == nil {
		return ""
	}
	if k := strAt(enc, "KmsKeyId"); k != "" {
		return "KMS key " + k
	}
	switch strAt(enc, "UseAwsOwnedKey") {
	case "true":
		return "AWS owned key"
	case "false":
		return "AWS managed KMS key"
	}
	return ""
}

func mqConfiguration(cur any) string {
	id := strAt(cur, "Id")
	if id == "" {
		return ""
	}
	if r := strAt(cur, "Revision"); r != "" {
		return id + " (revision " + r + ")"
	}
	return id
}

func mqLogs(logs any) string {
	if obj(logs) == nil {
		return ""
	}
	var on []string
	if strAt(logs, "General") == "true" {
		on = append(on, "general")
	}
	if strAt(logs, "Audit") == "true" {
		on = append(on, "audit")
	}
	if len(on) == 0 {
		return "off"
	}
	return strings.Join(on, ", ")
}

// pending appends a pending value: "a (pending: b)".
func pending(cur, next string) string {
	if next == "" || next == cur {
		return cur
	}
	return strings.TrimSpace(cur + " (pending: " + next + ")")
}

// strs returns the scalar elements of an array as text.
func strs(v any) []string {
	var out []string
	for _, e := range arr(v) {
		if s := str(e); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func yesNo(b string) string {
	switch b {
	case "true":
		return "yes"
	case "false":
		return "no"
	}
	return b
}
