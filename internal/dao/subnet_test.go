package dao

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
	"github.com/one2nc/cloudlens/internal/aws"
)

type stubSubnet struct {
	id, vpc, owner, cidr, az string
}

// The third subnet is IPv6-only: EC2 returns it without cidrBlock.
var stubSubnets = []stubSubnet{
	{id: "subnet-a1", vpc: "vpc-a", owner: "000000000000", cidr: "10.0.1.0/24", az: "us-east-1a"},
	{id: "subnet-a2", vpc: "vpc-a", owner: "000000000000", cidr: "10.0.2.0/24", az: "us-east-1b"},
	{id: "subnet-b1", vpc: "vpc-b", owner: "000000000000", az: "us-east-1a"},
}

// newEC2SubnetStub answers DescribeSubnets like EC2 does, applying a vpc-id
// filter when the request carries one. It records each request's filters.
func newEC2SubnetStub(t *testing.T, filters *[]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.PostForm.Get("Action") != "DescribeSubnets" {
			http.Error(w, "unexpected request", http.StatusBadRequest)
			return
		}
		var vpcIDs []string
		for k, v := range r.PostForm {
			if strings.HasPrefix(k, "Filter.") {
				*filters = append(*filters, k+"="+v[0])
			}
		}
		if r.PostForm.Get("Filter.1.Name") == "vpc-id" {
			vpcIDs = append(vpcIDs, r.PostForm.Get("Filter.1.Value.1"))
		}

		var b strings.Builder
		b.WriteString(`<DescribeSubnetsResponse xmlns="http://ec2.amazonaws.com/doc/2016-11-15/"><requestId>r</requestId><subnetSet>`)
		for _, s := range stubSubnets {
			if len(vpcIDs) > 0 && s.vpc != vpcIDs[0] {
				continue
			}
			fmt.Fprintf(&b, `<item><subnetId>%s</subnetId><vpcId>%s</vpcId><ownerId>%s</ownerId><availabilityZone>%s</availabilityZone><state>available</state>`,
				s.id, s.vpc, s.owner, s.az)
			if s.cidr != "" {
				fmt.Fprintf(&b, `<cidrBlock>%s</cidrBlock>`, s.cidr)
			}
			b.WriteString(`</item>`)
		}
		b.WriteString(`</subnetSet></DescribeSubnetsResponse>`)
		w.Header().Set("Content-Type", "text/xml")
		fmt.Fprint(w, b.String())
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSubnetList(t *testing.T) {
	uu := map[string]struct {
		vpcID       any
		wantIDs     []string
		wantFilters []string
	}{
		"no_vpc_in_context_lists_all": {
			wantIDs: []string{"subnet-a1", "subnet-a2", "subnet-b1"},
		},
		"empty_vpc_lists_all": {
			vpcID:   "",
			wantIDs: []string{"subnet-a1", "subnet-a2", "subnet-b1"},
		},
		"vpc_drill_down_lists_that_vpc": {
			vpcID:       "vpc-a",
			wantIDs:     []string{"subnet-a1", "subnet-a2"},
			wantFilters: []string{"Filter.1.Name=vpc-id", "Filter.1.Value.1=vpc-a"},
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			var filters []string
			srv := newEC2SubnetStub(t, &filters)
			cfg := awsV2.Config{
				Region:       "us-east-1",
				Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
				BaseEndpoint: awsV2.String(srv.URL),
			}
			ctx := context.WithValue(context.Background(), internal.KeySession, cfg)
			if u.vpcID != nil {
				ctx = context.WithValue(ctx, internal.VpcId, u.vpcID)
			}

			var sn Subnet
			sn.Init(ctx)
			oo, err := sn.List(ctx)
			if err != nil {
				t.Fatalf("List() unexpected error: %v", err)
			}

			var ids []string
			for _, o := range oo {
				s := o.(aws.SubnetResp)
				ids = append(ids, s.SubnetId)
				if s.SubnetId == "subnet-b1" && (s.CidrBlock != "" || s.VpcId != "vpc-b") {
					t.Errorf("subnet-b1 = %+v, want empty CidrBlock and VpcId vpc-b", s)
				}
			}
			if strings.Join(ids, ",") != strings.Join(u.wantIDs, ",") {
				t.Errorf("List() ids = %v, want %v", ids, u.wantIDs)
			}
			for _, f := range u.wantFilters {
				if !strings.Contains(strings.Join(filters, " "), f) {
					t.Errorf("request filters %v, want %q", filters, f)
				}
			}
			if u.wantFilters == nil && len(filters) != 0 {
				t.Errorf("request filters %v, want none", filters)
			}
		})
	}
}
