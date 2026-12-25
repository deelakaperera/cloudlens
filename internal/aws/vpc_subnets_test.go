package aws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

const ec2NS = `xmlns="http://ec2.amazonaws.com/doc/2016-11-15/"`

// vpcStub answers DescribeVpcs and DescribeSubnets like EC2 does. Subnet
// pages are served in order: a page is either a subnetSet body or an error
// (status, code). It records the form of every DescribeSubnets request.
type vpcStub struct {
	vpcs string // items of the vpcSet
	// pages of DescribeSubnets, keyed by the NextToken of the request
	// ("" for the first page).
	pages map[string]stubPage

	mx       sync.Mutex
	requests []map[string]string
}

type stubPage struct {
	items, next string
	status      int
	code        string
}

func (s *vpcStub) config(t *testing.T) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/xml")
		switch r.PostForm.Get("Action") {
		case "DescribeVpcs":
			fmt.Fprintf(w, `<DescribeVpcsResponse %s><requestId>r</requestId><vpcSet>%s</vpcSet></DescribeVpcsResponse>`, ec2NS, s.vpcs)
		case "DescribeSubnets":
			form := map[string]string{}
			for k, v := range r.PostForm {
				form[k] = v[0]
			}
			s.mx.Lock()
			s.requests = append(s.requests, form)
			s.mx.Unlock()
			p, ok := s.pages[r.PostForm.Get("NextToken")]
			if !ok {
				http.Error(w, "unknown token", http.StatusBadRequest)
				return
			}
			if p.status != 0 {
				w.WriteHeader(p.status)
				fmt.Fprintf(w, `<Response><Errors><Error><Code>%s</Code><Message>denied by stub</Message></Error></Errors><RequestID>r</RequestID></Response>`, p.code)
				return
			}
			next := ""
			if p.next != "" {
				next = "<nextToken>" + p.next + "</nextToken>"
			}
			fmt.Fprintf(w, `<DescribeSubnetsResponse %s><requestId>r</requestId><subnetSet>%s</subnetSet>%s</DescribeSubnetsResponse>`, ec2NS, p.items, next)
		default:
			http.Error(w, "unexpected action", http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: aws.String(srv.URL),
	}
}

const stubVpcA = `<item><vpcId>vpc-a</vpcId><ownerId>000000000000</ownerId><cidrBlock>10.0.0.0/16</cidrBlock><state>available</state>
<tagSet><item><key>Name</key><value>core</value></item></tagSet></item>`

func stubSubnet(id, vpc, cidr string) string {
	b := fmt.Sprintf(`<item><subnetId>%s</subnetId><vpcId>%s</vpcId><availabilityZone>us-east-1a</availabilityZone><state>available</state><availableIpAddressCount>250</availableIpAddressCount>`, id, vpc)
	if cidr != "" {
		b += "<cidrBlock>" + cidr + "</cidrBlock>"
	}
	return b + "<tagSet><item><key>Name</key><value>" + id + "-name</value></item></tagSet></item>"
}

// vpcDoc decodes the describe JSON. AssociatedSubnets stays raw, so a test
// can tell [] from null.
type vpcDoc struct {
	VpcId                  string
	CidrBlock              string
	AssociatedSubnets      json.RawMessage
	AssociatedSubnetsError *string
}

func decodeVpc(t *testing.T, raw string) (vpcDoc, []string) {
	t.Helper()
	var d vpcDoc
	if err := json.Unmarshal([]byte(raw), &d); err != nil {
		t.Fatalf("describe JSON does not parse: %v\n%s", err, raw)
	}
	var subnets []struct{ SubnetId string }
	if err := json.Unmarshal(d.AssociatedSubnets, &subnets); err != nil {
		t.Fatalf("AssociatedSubnets does not parse: %v", err)
	}
	var ids []string
	for _, s := range subnets {
		ids = append(ids, s.SubnetId)
	}
	return d, ids
}

// The describe JSON keeps the VPC fields at the top level and adds every
// subnet of the VPC, from all pages, ordered by IPv4 CIDR.
func TestGetSingleVPCAssociatedSubnets(t *testing.T) {
	stub := &vpcStub{vpcs: stubVpcA, pages: map[string]stubPage{
		// 10.0.10.0/24 sorts after 10.0.2.0/24 (by address, not by text);
		// the IPv6-only subnet (no IPv4 CIDR) comes last.
		"":   {items: stubSubnet("subnet-c", "vpc-a", "10.0.10.0/24") + stubSubnet("subnet-v6", "vpc-a", ""), next: "p2"},
		"p2": {items: stubSubnet("subnet-b", "vpc-a", "10.0.2.0/24") + stubSubnet("subnet-a", "vpc-a", "10.0.0.0/20")},
	}}

	raw := GetSingleVPC(stub.config(t), "vpc-a")

	d, ids := decodeVpc(t, raw)
	if d.VpcId != "vpc-a" || d.CidrBlock != "10.0.0.0/16" {
		t.Errorf("VPC fields = %q %q, want vpc-a 10.0.0.0/16 at the top level", d.VpcId, d.CidrBlock)
	}
	if got, want := strings.Join(ids, ","), "subnet-a,subnet-b,subnet-c,subnet-v6"; got != want {
		t.Errorf("AssociatedSubnets = %s, want %s", got, want)
	}
	if d.AssociatedSubnetsError != nil {
		t.Errorf("AssociatedSubnetsError = %q, want absent", *d.AssociatedSubnetsError)
	}
	if len(stub.requests) != 2 {
		t.Fatalf("DescribeSubnets requests = %d, want 2 (both pages)", len(stub.requests))
	}
	for _, r := range stub.requests {
		if r["Filter.1.Name"] != "vpc-id" || r["Filter.1.Value.1"] != "vpc-a" {
			t.Errorf("DescribeSubnets request %v, want filter vpc-id=vpc-a", r)
		}
	}
	if !strings.Contains(raw, `"AvailableIpAddressCount": 250`) || !strings.Contains(raw, `"Value": "subnet-a-name"`) {
		t.Errorf("subnets are not the full ec2 Subnet objects:\n%s", raw)
	}
}

func TestGetSingleVPCNoSubnets(t *testing.T) {
	stub := &vpcStub{vpcs: stubVpcA, pages: map[string]stubPage{"": {}}}

	raw := GetSingleVPC(stub.config(t), "vpc-a")

	d, ids := decodeVpc(t, raw)
	if string(d.AssociatedSubnets) != "[]" || len(ids) != 0 {
		t.Errorf("AssociatedSubnets = %s, want []", d.AssociatedSubnets)
	}
	if d.AssociatedSubnetsError != nil {
		t.Errorf("AssociatedSubnetsError = %q, want absent", *d.AssociatedSubnetsError)
	}
}

// A failure to list the subnets does not fail the VPC describe.
func TestGetSingleVPCSubnetsFail(t *testing.T) {
	uu := map[string]struct {
		pages       map[string]stubPage
		wantSubnets string
		wantIDs     string
	}{
		"first page denied": {
			pages:       map[string]stubPage{"": {status: http.StatusForbidden, code: "UnauthorizedOperation"}},
			wantSubnets: "null",
		},
		"second page denied keeps the first": {
			pages: map[string]stubPage{
				"":   {items: stubSubnet("subnet-a", "vpc-a", "10.0.0.0/24"), next: "p2"},
				"p2": {status: http.StatusForbidden, code: "UnauthorizedOperation"},
			},
			wantIDs: "subnet-a",
		},
	}
	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			stub := &vpcStub{vpcs: stubVpcA, pages: u.pages}

			raw := GetSingleVPC(stub.config(t), "vpc-a")

			d, ids := decodeVpc(t, raw)
			if d.VpcId != "vpc-a" {
				t.Errorf("VpcId = %q, want vpc-a", d.VpcId)
			}
			if d.AssociatedSubnetsError == nil || !strings.Contains(*d.AssociatedSubnetsError, "UnauthorizedOperation") {
				t.Errorf("AssociatedSubnetsError = %v, want the UnauthorizedOperation error", d.AssociatedSubnetsError)
			}
			if u.wantSubnets != "" && string(d.AssociatedSubnets) != u.wantSubnets {
				t.Errorf("AssociatedSubnets = %s, want %s", d.AssociatedSubnets, u.wantSubnets)
			}
			if got := strings.Join(ids, ","); got != u.wantIDs {
				t.Errorf("AssociatedSubnets ids = %q, want %q", got, u.wantIDs)
			}
		})
	}
}

// A VPC that EC2 no longer returns gives an empty describe, not a panic.
func TestGetSingleVPCNotFound(t *testing.T) {
	stub := &vpcStub{pages: map[string]stubPage{"": {}}}

	if got := GetSingleVPC(stub.config(t), "vpc-gone"); got != "" {
		t.Errorf("GetSingleVPC() = %q, want empty", got)
	}
	if len(stub.requests) != 0 {
		t.Errorf("DescribeSubnets requests = %d, want none for a missing VPC", len(stub.requests))
	}
}

// The VPC list counts the subnets of every VPC with one region-wide
// DescribeSubnets listing, not one call per VPC.
func TestGetVPCsSubnetCounts(t *testing.T) {
	vpcs := stubVpcA + `<item><vpcId>vpc-b</vpcId><state>available</state></item><item><vpcId>vpc-empty</vpcId><state>available</state></item>`
	stub := &vpcStub{vpcs: vpcs, pages: map[string]stubPage{
		"":   {items: stubSubnet("subnet-a1", "vpc-a", "10.0.1.0/24") + stubSubnet("subnet-b1", "vpc-b", "10.1.1.0/24"), next: "p2"},
		"p2": {items: stubSubnet("subnet-a2", "vpc-a", "10.0.2.0/24")},
	}}

	got := GetVPCs(stub.config(t))

	want := map[string]string{"vpc-a": "2", "vpc-b": "1", "vpc-empty": "0"}
	if len(got) != len(want) {
		t.Fatalf("GetVPCs() = %+v, want %d VPCs", got, len(want))
	}
	for _, v := range got {
		if v.Subnets != want[v.VpcId] {
			t.Errorf("%s Subnets = %q, want %q", v.VpcId, v.Subnets, want[v.VpcId])
		}
	}
	if len(stub.requests) != 2 {
		t.Errorf("DescribeSubnets requests = %d, want 2 (one listing, two pages)", len(stub.requests))
	}
	for _, r := range stub.requests {
		if _, ok := r["Filter.1.Name"]; ok {
			t.Errorf("DescribeSubnets request %v, want no filter", r)
		}
	}
}

// When the subnets cannot be counted (also part way through), the count is
// unknown: empty, not 0 and not a partial number.
func TestGetVPCsSubnetCountsUnknown(t *testing.T) {
	stub := &vpcStub{vpcs: stubVpcA, pages: map[string]stubPage{
		"":   {items: stubSubnet("subnet-a1", "vpc-a", "10.0.1.0/24"), next: "p2"},
		"p2": {status: http.StatusForbidden, code: "UnauthorizedOperation"},
	}}

	got := GetVPCs(stub.config(t))

	if len(got) != 1 || got[0].VpcId != "vpc-a" || got[0].Subnets != "" {
		t.Errorf("GetVPCs() = %+v, want vpc-a with an empty Subnets count", got)
	}
}

// No VPCs: no subnet listing at all.
func TestGetVPCsNoVPCsNoSubnetCall(t *testing.T) {
	stub := &vpcStub{pages: map[string]stubPage{"": {}}}

	if got := GetVPCs(stub.config(t)); len(got) != 0 {
		t.Errorf("GetVPCs() = %+v, want none", got)
	}
	if len(stub.requests) != 0 {
		t.Errorf("DescribeSubnets requests = %d, want none", len(stub.requests))
	}
}
