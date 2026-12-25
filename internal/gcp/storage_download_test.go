package gcp

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDownloadObjectWritesObjectBytes serves one object through the storage
// emulator hook and checks the file holds the object's bytes.
func TestDownloadObjectWritesObjectBytes(t *testing.T) {
	body := []byte("gcs object body\n")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.URL.Path, "my-bucket") || !strings.HasSuffix(r.URL.Path, "logs/app.log") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	t.Setenv("STORAGE_EMULATOR_HOST", strings.TrimPrefix(srv.URL, "http://"))
	dir := filepath.Join(t.TempDir(), "new")

	path, size, err := DownloadObject(context.Background(), "my-bucket", "logs/", "app.log", dir)
	if err != nil {
		t.Fatalf("DownloadObject: %v", err)
	}
	if want := filepath.Join(dir, "app.log"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if size != int64(len(body)) {
		t.Errorf("size = %d, want %d", size, len(body))
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if !bytes.Equal(got, body) {
		t.Errorf("file content = %q, want %q", got, body)
	}
}
