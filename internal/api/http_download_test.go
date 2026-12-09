package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mymule/internal/download"
	"mymule/internal/server"
)

func TestRESTAddHTTPDownload(t *testing.T) {
	payload := []byte("direct-http-file-content-1234567890")
	fileSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write(payload)
	}))
	defer fileSrv.Close()

	m := download.NewManager(download.Config{
		TempDir:     t.TempDir(),
		IncomingDir: t.TempDir(),
		StayAlive:   true,
		Connect: func(ctx context.Context, cfg server.Config) (*server.Conn, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go m.Run(ctx)
	time.Sleep(50 * time.Millisecond)

	rest := NewREST(m, "test-api-key", "test")
	apiSrv := httptest.NewServer(rest)
	defer apiSrv.Close()

	dlURL := fileSrv.URL + "/sample.txt"
	body, _ := json.Marshal(map[string]any{"links": []string{dlURL}})
	req, _ := http.NewRequest("POST", apiSrv.URL+"/api/v1/downloads", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Api-Key", "test-api-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /api/v1/downloads: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var added AddResponse
	if err := json.NewDecoder(resp.Body).Decode(&added); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(added.Added) != 1 || added.Added[0] != "sample.txt" {
		t.Fatalf("unexpected added response: %+v", added)
	}

	// Poll until finished.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		req2, _ := http.NewRequest("GET", apiSrv.URL+"/api/v1/downloads", nil)
		req2.Header.Set("X-Api-Key", "test-api-key")
		r2, err := http.DefaultClient.Do(req2)
		if err != nil {
			t.Fatal(err)
		}
		var list struct {
			Downloads []RDownload `json:"downloads"`
		}
		json.NewDecoder(r2.Body).Decode(&list)
		r2.Body.Close()
		if len(list.Downloads) == 1 && list.Downloads[0].State == "finished" {
			d := list.Downloads[0]
			if d.Protocol != "http" || d.Link != dlURL {
				t.Errorf("unexpected download fields: %+v", d)
			}
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatal("timed out waiting for REST HTTP download to finish")
}
