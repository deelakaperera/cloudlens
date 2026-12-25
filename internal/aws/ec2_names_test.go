package aws

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// newEC2Stub answers each EC2 Query action with the canned XML body in
// responses, the way EC2 (and LocalStack) do.
func newEC2Stub(t *testing.T, responses map[string]string) aws.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		body, ok := responses[r.PostForm.Get("Action")]
		if !ok {
			http.Error(w, "unexpected action", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return aws.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: aws.String(srv.URL),
	}
}

func TestGetVPCsName(t *testing.T) {
	cfg := newEC2Stub(t, map[string]string{"DescribeVpcs": `<DescribeVpcsResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/"><requestId>r</requestId><vpcSet>
<item><vpcId>vpc-named</vpcId><ownerId>000000000000</ownerId><cidrBlock>10.0.0.0/16</cidrBlock><instanceTenancy>default</instanceTenancy><state>available</state>
<tagSet><item><key>env</key><value>prod</value></item><item><key>Name</key><value>main-vpc</value></item></tagSet></item>
<item><vpcId>vpc-untagged</vpcId><state>pending</state></item>
</vpcSet></DescribeVpcsResponse>`})

	got := GetVPCs(cfg)

	want := []VpcResp{
		{VpcId: "vpc-named", Name: "main-vpc", OwnerId: "000000000000", CidrBlock: "10.0.0.0/16", InstanceTenancy: "default", State: "available"},
		{VpcId: "vpc-untagged", State: "pending"},
	}
	if len(got) != len(want) {
		t.Fatalf("GetVPCs() = %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("GetVPCs()[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestGetSubnetsName(t *testing.T) {
	cfg := newEC2Stub(t, map[string]string{"DescribeSubnets": `<DescribeSubnetsResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/"><requestId>r</requestId><subnetSet>
<item><subnetId>subnet-named</subnetId><vpcId>vpc-a</vpcId><state>available</state><tagSet><item><key>Name</key><value>public-1a</value></item></tagSet></item>
<item><subnetId>subnet-untagged</subnetId><vpcId>vpc-a</vpcId><state>available</state></item>
</subnetSet></DescribeSubnetsResponse>`})

	got := GetSubnets(cfg, "")

	want := map[string]string{"subnet-named": "public-1a", "subnet-untagged": ""}
	if len(got) != len(want) {
		t.Fatalf("GetSubnets() = %+v, want %d subnets", got, len(want))
	}
	for _, s := range got {
		if name, ok := want[s.SubnetId]; !ok || s.Name != name {
			t.Errorf("subnet %s Name = %q, want %q", s.SubnetId, s.Name, name)
		}
	}
}
