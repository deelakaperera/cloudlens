package aws

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	awsV2 "github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
)

// newObjectStub serves GetObject for bucket "b": key "dir/report.csv" exists,
// every other key answers NoSuchKey.
func newObjectStub(t *testing.T, body []byte) awsV2.Config {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/b/dir/report.csv" {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `<Error><Code>NoSuchKey</Code><Message>missing</Message></Error>`)
			return
		}
		http.ServeContent(w, r, "report.csv", time.Unix(0, 0), bytes.NewReader(body))
	}))
	t.Cleanup(srv.Close)
	return awsV2.Config{
		Region:       "us-east-1",
		Credentials:  credentials.NewStaticCredentialsProvider("test", "test", ""),
		BaseEndpoint: awsV2.String(srv.URL),
	}
}

func TestDownloadObjectWritesIntoMissingFolder(t *testing.T) {
	body := []byte("id,name\n1,alpha\n")
	cfg := newObjectStub(t, body)
	dir := filepath.Join(t.TempDir(), "not", "yet", "there")

	path, size, err := DownloadObject(cfg, "b", "dir/report.csv", dir)
	if err != nil {
		t.Fatalf("DownloadObject: %v", err)
	}
	if want := filepath.Join(dir, "report.csv"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if size != 16 {
		t.Errorf("size = %d, want 16", size)
	}

	got, err := os.ReadFile(filepath.Join(dir, "report.csv"))
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("file content = %q, want %q", got, body)
	}
}

func TestDownloadObjectExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cfg := newObjectStub(t, []byte("x"))

	if _, _, err := DownloadObject(cfg, "b", "dir/report.csv", "~/dl"); err != nil {
		t.Fatalf("DownloadObject: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "dl", "report.csv")); err != nil {
		t.Errorf("expected file under $HOME/dl: %v", err)
	}
}

func TestDownloadObjectMissingKeyLeavesNoFile(t *testing.T) {
	cfg := newObjectStub(t, []byte("x"))
	dir := t.TempDir()

	path, _, err := DownloadObject(cfg, "b", "dir/gone.csv", dir)
	if err == nil {
		t.Fatalf("expected an error, got path %q", path)
	}
	if !strings.Contains(err.Error(), "gone.csv") || !strings.Contains(err.Error(), "NoSuchKey") {
		t.Errorf("error = %v, want object name and NoSuchKey", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "gone.csv")); !os.IsNotExist(statErr) {
		t.Errorf("partial file left behind: %v", statErr)
	}
}
