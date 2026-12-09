package download

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"mymule/internal/ed2k"
	"mymule/internal/server"
)

func TestIsHTTPURL(t *testing.T) {
	valid := []string{
		"http://example.com/file.zip",
		"https://cdn.example.org/path/to/video.mp4?token=abc",
		"  HTTPS://example.com/a.iso  ",
	}
	for _, u := range valid {
		if !IsHTTPURL(u) {
			t.Errorf("IsHTTPURL(%q) = false, want true", u)
		}
	}
	invalid := []string{
		"",
		"ed2k://|file|test.bin|123|0123456789abcdef0123456789abcdef|/",
		"ftp://example.com/a.zip",
		"http://",
		"not-a-url",
	}
	for _, u := range invalid {
		if IsHTTPURL(u) {
			t.Errorf("IsHTTPURL(%q) = true, want false", u)
		}
	}
}

func TestHTTPDownloadCompleteAndContentDisposition(t *testing.T) {
	payload := bytes.Repeat([]byte("hello-http-download-"), 2048)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="custom_name.bin"`)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	}))
	defer srv.Close()

	tmp := t.TempDir()
	inc := t.TempDir()

	doneCh := make(chan string, 1)
	m := NewManager(Config{
		TempDir:     tmp,
		IncomingDir: inc,
		StayAlive:   true,
		Connect: func(ctx context.Context, cfg server.Config) (*server.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
		OnComplete: func(hash ed2k.Hash, name, path string) {
			doneCh <- path
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- m.Run(ctx) }()

	// Wait briefly for Run to set m.ctx.
	time.Sleep(50 * time.Millisecond)

	h, _, err := m.AddHTTP(srv.URL + "/download?id=42")
	if err != nil {
		t.Fatalf("AddHTTP: %v", err)
	}
	if _, _, err := m.AddHTTP(srv.URL + "/download?id=42"); err != ErrExists {
		t.Fatalf("duplicate AddHTTP err = %v, want ErrExists", err)
	}

	var finalPath string
	select {
	case finalPath = <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for HTTP download to complete")
	}

	if filepath.Base(finalPath) != "custom_name.bin" {
		t.Errorf("final filename = %q, want custom_name.bin", filepath.Base(finalPath))
	}
	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatalf("read final file: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("downloaded bytes mismatch: got %d want %d", len(got), len(payload))
	}

	_, files := m.Status()
	if len(files) != 1 {
		t.Fatalf("status files = %d, want 1", len(files))
	}
	if files[0].Hash != h || !files[0].Finished || files[0].Protocol != "http" || files[0].Size != int64(len(payload)) {
		t.Errorf("unexpected status: %+v", files[0])
	}

	pb, err := m.Playback(h)
	if err != nil || pb.Path != finalPath {
		t.Errorf("Playback: %+v, %v", pb, err)
	}

	if removed := m.ClearFinished(); removed != 1 {
		t.Errorf("ClearFinished = %d, want 1", removed)
	}

	cancel()
	<-runDone
}

func TestHTTPDownloadResumeRange(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789abcdef"), 4096) // 64 KiB
	var sawRange atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rng := r.Header.Get("Range"); strings.HasPrefix(rng, "bytes=") {
			sawRange.Store(true)
			var start int64
			fmt.Sscanf(rng, "bytes=%d-", &start)
			if start < 0 || start >= int64(len(payload)) {
				w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
				return
			}
			w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(payload)-1, len(payload)))
			w.Header().Set("Content-Length", fmt.Sprintf("%d", int64(len(payload))-start))
			w.WriteHeader(http.StatusPartialContent)
			w.Write(payload[start:])
			return
		}
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(payload)))
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	}))
	defer srv.Close()

	tmp := t.TempDir()
	inc := t.TempDir()
	url := srv.URL + "/resume.bin"
	h := HTTPHash(url)

	// Pre-populate half of the file in .http.part to test Range resume.
	partPath := filepath.Join(tmp, h.String()+".http.part")
	if err := os.WriteFile(partPath, payload[:len(payload)/2], 0o644); err != nil {
		t.Fatal(err)
	}

	doneCh := make(chan string, 1)
	m := NewManager(Config{
		TempDir:     tmp,
		IncomingDir: inc,
		StayAlive:   true,
		Connect: func(ctx context.Context, cfg server.Config) (*server.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
		OnComplete: func(hash ed2k.Hash, name, path string) {
			doneCh <- path
		},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runDone := make(chan error, 1)
	go func() { runDone <- m.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)

	if _, _, err := m.AddHTTP(url); err != nil {
		t.Fatalf("AddHTTP: %v", err)
	}

	var finalPath string
	select {
	case finalPath = <-doneCh:
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for resumed HTTP download")
	}
	if !sawRange.Load() {
		t.Error("expected server to receive Range header")
	}
	got, err := os.ReadFile(finalPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("resumed file content mismatch")
	}
	cancel()
	<-runDone
}
