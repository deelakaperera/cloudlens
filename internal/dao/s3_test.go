package dao

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/one2nc/cloudlens/internal"
)

const (
	encryptionXML = `<ServerSideEncryptionConfiguration><Rule><ApplyServerSideEncryptionByDefault>` +
		`<SSEAlgorithm>AES256</SSEAlgorithm></ApplyServerSideEncryptionByDefault></Rule></ServerSideEncryptionConfiguration>`
	lifecycleXML = `<LifecycleConfiguration><Rule><ID>expire-logs</ID><Status>Enabled</Status>` +
		`<Filter><Prefix>logs/</Prefix></Filter><Expiration><Days>30</Days></Expiration></Rule></LifecycleConfiguration>`
)

func s3Error(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<Error><Code>%s</Code><Message>%s</Message></Error>`, code, code)
}

func s3OK(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "application/xml")
	fmt.Fprint(w, body)
}

// newS3Stub serves GetBucketEncryption and GetBucketLifecycleConfiguration
// for a few fixed buckets, answering the way S3 does when a config is absent.
func newS3Stub(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bucket := strings.Trim(r.URL.Path, "/")
		q := r.URL.Query()
		region := "us-east-1"
		if bucket == "elsewhere" {
			region = "eu-west-1"
		}
		switch {
		case r.Method == http.MethodHead:
			// Bucket region lookup. A HeadBucket that S3 refuses carries no region.
			if bucket == "denied" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("X-Amz-Bucket-Region", region)
		case !strings.Contains(r.Header.Get("Authorization"), "/"+region+"/s3/"):
			// S3 refuses requests signed for a region other than the bucket's.
			s3Error(w, http.StatusMovedPermanently, "PermanentRedirect")
		case q.Has("encryption"):
			switch bucket {
			case "configured", "encrypted-only", "elsewhere", "lifecycle-denied":
				s3OK(w, encryptionXML)
			case "denied":
				s3Error(w, http.StatusForbidden, "AccessDenied")
			default:
				s3Error(w, http.StatusNotFound, "ServerSideEncryptionConfigurationNotFoundError")
			}
		case q.Has("lifecycle"):
			switch bucket {
			case "configured", "elsewhere":
				s3OK(w, lifecycleXML)
			case "denied", "lifecycle-denied":
				s3Error(w, http.StatusForbidden, "AccessDenied")
			default:
				s3Error(w, http.StatusNotFound, "NoSuchLifecycleConfiguration")
			}
		default:
			s3Error(w, http.StatusBadRequest, "UnexpectedRequest")
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newS3DAO(t *testing.T, endpoint string) *S3 {
	t.Helper()
	cfg := awsV2.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: awsV2.String(endpoint),
	}
	var s S3
	s.Init(context.WithValue(context.Background(), internal.KeySession, cfg))
	return &s
}

func TestS3DescribeBucket(t *testing.T) {
	srv := newS3Stub(t)
	uu := map[string]struct {
		bucket        string
		wantErr       string
		wantEncrypted bool
		wantRules     int
	}{
		"no_encryption_no_lifecycle": {bucket: "plain"},
		"encryption_without_lifecycle": {
			bucket: "encrypted-only", wantEncrypted: true,
		},
		"encryption_and_lifecycle": {
			bucket: "configured", wantEncrypted: true, wantRules: 1,
		},
		"bucket_in_other_region": {
			bucket: "elsewhere", wantEncrypted: true, wantRules: 1,
		},
		"encryption_access_denied": {
			bucket: "denied", wantErr: "AccessDenied",
		},
		"lifecycle_access_denied": {
			bucket: "lifecycle-denied", wantErr: "AccessDenied",
		},
	}

	for k := range uu {
		u := uu[k]
		t.Run(k, func(t *testing.T) {
			s := newS3DAO(t, srv.URL)

			out, err := s.Describe(u.bucket)

			if u.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), u.wantErr) {
					t.Fatalf("Describe(%q) error = %v, want it to mention %q", u.bucket, err, u.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Describe(%q) unexpected error: %v", u.bucket, err)
			}
			var got struct {
				EncryptionConfiguration *struct {
					Rules []json.RawMessage
				}
				LifeCycleRules []json.RawMessage
			}
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("Describe(%q) output is not JSON: %v\n%s", u.bucket, err, out)
			}
			if encrypted := got.EncryptionConfiguration != nil && len(got.EncryptionConfiguration.Rules) > 0; encrypted != u.wantEncrypted {
				t.Errorf("Describe(%q) encrypted = %v, want %v\n%s", u.bucket, encrypted, u.wantEncrypted, out)
			}
			if len(got.LifeCycleRules) != u.wantRules {
				t.Errorf("Describe(%q) lifecycle rules = %d, want %d\n%s", u.bucket, len(got.LifeCycleRules), u.wantRules, out)
			}
		})
	}
}
