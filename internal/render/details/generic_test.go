package details

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

// ebsVolume is a Volume as GetSingleVolume marshals it. EBS has no
// dedicated renderer.
const ebsVolume = `{
 "Attachments": [
  {"AttachTime": "2024-05-01T10:00:00Z", "DeleteOnTermination": true, "Device": "/dev/sda1", "InstanceId": "i-0abc", "State": "attached", "VolumeId": "vol-1"}
 ],
 "AvailabilityZone": "us-east-1a",
 "Encrypted": false,
 "Iops": null,
 "MultiAttachEnabled": false,
 "Size": 8,
 "State": "in-use",
 "Tags": [{"Key": "team", "Value": "core"}, {"Key": "Name", "Value": "root"}],
 "VolumeId": "vol-1",
 "VolumeType": "gp2",
 "StateInfo": {"Code": "ok", "Details": {"Checks": ["io", "fs"]}},
 "Operations": [{"Id": "op-1", "Steps": [{"Name": "a"}]}, {"Id": "op-2"}]
}`

func TestRenderGeneric(t *testing.T) {
	want := `AvailabilityZone     us-east-1a
Encrypted            false
MultiAttachEnabled   false
Size                 8
State                in-use
VolumeId             vol-1
VolumeType           gp2

Attachments (1)
───────────────
┌──────────────────────┬─────────────────────┬───────────┬────────────┬──────────┬──────────┐
│ AttachTime           │ DeleteOnTermination │ Device    │ InstanceId │ State    │ VolumeId │
├──────────────────────┼─────────────────────┼───────────┼────────────┼──────────┼──────────┤
│ 2024-05-01T10:00:00Z │ true                │ /dev/sda1 │ i-0abc     │ attached │ vol-1    │
└──────────────────────┴─────────────────────┴───────────┴────────────┴──────────┴──────────┘

Tags (2)
────────
┌──────┬───────┐
│ Key  │ Value │
├──────┼───────┤
│ Name │ root  │
│ team │ core  │
└──────┴───────┘

StateInfo
─────────
  Code   ok

  Details
  ───────
    Checks   io, fs

Operations[0]
─────────────
  Id   op-1

  Steps (1)
  ─────────
  ┌──────┐
  │ Name │
  ├──────┤
  │ a    │
  └──────┘

Operations[1]
─────────────
  Id   op-2
`
	assert.Equal(t, want, Render("ebs", ebsVolume))
}

func TestRenderGenericKeepsDocumentOrder(t *testing.T) {
	assert.Equal(t, "zeta    1\nalpha   2\n", Render("x", `{"zeta": 1, "alpha": 2}`))
}

func TestRenderGenericTables(t *testing.T) {
	// Missing keys give empty cells; scalar lists are joined.
	out := Render("x", `{"Rules": [{"Id": "a", "Ports": [80, 443]}, {"Id": "b", "Note": "x"}]}`)
	assert.Contains(t, out, "│ Id │ Ports   │ Note │")
	assert.Contains(t, out, "│ a  │ 80, 443 │      │")
	assert.Contains(t, out, "│ b  │         │ x    │")

	// Too many columns: one section per element.
	wide := `{"Rows": [{"a":1,"b":2,"c":3,"d":4,"e":5,"f":6,"g":7,"h":8,"i":9}]}`
	out = Render("x", wide)
	assert.Contains(t, out, "Rows[0]\n───────\n  a   1\n")
	assert.NotContains(t, out, "┌")
}

func TestRenderGenericValues(t *testing.T) {
	uu := map[string]struct {
		raw, want string
	}{
		"top-level array of scalars": {`[1, "two", true]`, "1\ntwo\ntrue\n"},
		"top-level scalar":           {`"just text"`, "just text\n"},
		"null":                       {`null`, "(no details)\n"},
		"empty object":               {`{}`, "(no details)\n"},
		"only empties":               {`{"a": null, "b": "", "c": [], "d": {}}`, "(no details)\n"},
		"multi-line value": {`{"Policy": "line1\nline2", "B": 1}`,
			"Policy   line1\n         line2\nB        1\n"},
		"control characters": {`{"A": "x\u001b[31my\tz"}`, "A   x [31my z\n"},
		"long scalar list": {`{"L": ["` + strings.Repeat("a", 60) + `", "` + strings.Repeat("b", 60) + `"]}`,
			"L   " + strings.Repeat("a", 60) + "\n    " + strings.Repeat("b", 60) + "\n"},
		"big number kept exact":   {`{"N": 12345678901234567890}`, "N   12345678901234567890\n"},
		"mixed array":             {`{"M": [1, {"a": 2}]}`, "M[0]   1\n\nM[1]\n────\n  a   2\n"},
		"tag list not quite tags": {`{"Tags": [{"Key": "a", "Value": "b", "Extra": 1}]}`, "Tags (1)\n────────\n┌─────┬───────┬───────┐\n"},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			assert.True(t, strings.HasPrefix(Render("x", u.raw), u.want), "got:\n%s", Render("x", u.raw))
		})
	}
}

// Text that is not one JSON document is shown unchanged.
func TestRenderNotJSON(t *testing.T) {
	for _, raw := range []string{
		"",
		"   \n",
		"AccessDenied: not authorized to perform ec2:DescribeVpcs",
		"&{[] {map[] {}}}", // SQS describe prints a Go struct
		`{"a": 1} trailing`,
		`{"a": 1}{"b": 2}`,
		`{"a": `,
		`[1, 2`,
		`{1: 2}`,
		"\x00\xff",
	} {
		assert.Equal(t, raw, Render("x", raw), "%q", raw)
	}
}

func TestRenderDeepNesting(t *testing.T) {
	raw := strings.Repeat(`{"a":`, 500) + "1" + strings.Repeat("}", 500)
	out := Render("x", raw)
	assert.Less(t, len(out), 5000)
	assert.Contains(t, out, `{"a":{"a":`)

	raw = strings.Repeat("[", 500) + "1" + strings.Repeat("]", 500)
	out = Render("x", raw)
	assert.Less(t, len(out), 5000)
}

// The renderers must cope with any JSON: random documents, with the keys the
// AWS renderers look for, rendered without the panic guard of Render.
func TestRenderRandomJSON(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for i := 0; i < 3000; i++ {
		raw := randomJSON(r, 0)
		doc, err := parse(raw)
		if !assert.NoError(t, err, raw) {
			return
		}
		for _, res := range []string{"sg", "vpc", "subnet", "ec2", "ebs"} {
			out := renderDoc(res, doc)
			assertPlainText(t, out, raw)
		}
	}
}

func FuzzRender(f *testing.F) {
	for _, s := range []string{sgOutput, vpcJSON, ec2JSON, ebsVolume, `null`, `[]`, `{"Tags":[{"Key":1}]}`, "not json"} {
		f.Add("sg", s)
		f.Add("ec2", s)
	}
	f.Fuzz(func(t *testing.T, resource, raw string) {
		doc, err := parse(raw)
		if err != nil {
			assert.Equal(t, raw, Render(resource, raw))
			return
		}
		assertPlainText(t, renderDoc(resource, doc), raw)
	})
}

// assertPlainText checks a rendering holds valid text with no control
// characters but line breaks.
func assertPlainText(t *testing.T, out, raw string) {
	t.Helper()
	if !utf8.ValidString(raw) {
		return
	}
	assert.True(t, utf8.ValidString(out), raw)
	for _, c := range out {
		if c != '\n' && (c < 0x20 || c == 0x7f) {
			t.Fatalf("control character %q in rendering of %s", c, raw)
		}
	}
	assert.True(t, strings.HasSuffix(out, "\n"), raw)
}

var randomKeys = []string{
	"SecurityGroups", "IpPermissions", "IpPermissionsEgress", "IpRanges", "Ipv6Ranges", "PrefixListIds",
	"UserIdGroupPairs", "IpProtocol", "FromPort", "ToPort", "CidrIp", "GroupId", "UserId", "Tags", "Key",
	"Value", "Reservations", "Instances", "NetworkInterfaces", "Groups", "BlockDeviceMappings", "Ebs",
	"VpcId", "SubnetId", "CidrBlockAssociationSet", "Ipv6CidrBlockAssociationSet", "State", "Name", "x",
}

func randomJSON(r *rand.Rand, depth int) string {
	n := r.Intn(10)
	if depth > 5 {
		n = r.Intn(5)
	}
	switch n {
	case 0:
		return "null"
	case 1:
		return fmt.Sprint(r.Intn(70000) - 2)
	case 2:
		return []string{"true", "false"}[r.Intn(2)]
	case 3, 4:
		return jsonString([]string{"", "tcp", "-1", "icmp", "a\nb", "[red]x", "\x1b\t", "日本語", "sg-1"}[r.Intn(9)])
	case 5, 6, 7:
		var parts []string
		for i := r.Intn(4); i > 0; i-- {
			parts = append(parts, jsonString(randomKeys[r.Intn(len(randomKeys))])+":"+randomJSON(r, depth+1))
		}
		return "{" + strings.Join(parts, ",") + "}"
	default:
		var parts []string
		for i := r.Intn(4); i > 0; i-- {
			parts = append(parts, randomJSON(r, depth+1))
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
