package api

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mymule/internal/download"
	"mymule/internal/ed2k"
)

// A download not finished plays what is downloaded and checked, with
// ranges; its token opens it, and only it.
func TestStream(t *testing.T) {
	data := make([]byte, ed2k.PartSize*2+5000) // three parts
	for i := range data {
		data[i] = byte(i*7 + i>>11)
	}
	fh, err := ed2k.HashReader(bytes.NewReader(data), nil)
	if err != nil {
		t.Fatal(err)
	}
	link := ed2k.Link{Name: "Example.Film.mkv", Size: int64(len(data)), Hash: fh.Root}
	pf, err := download.Create(t.TempDir(), link)
	if err != nil {
		t.Fatal(err)
	}
	pf.SetHashSet(fh.Parts)
	// The first part only.
	for {
		bs := pf.Reserve("peer:1", []bool{true, false, false}, 1)
		if len(bs) == 0 {
			break
		}
		if _, err := pf.Write("peer:1", bs[0].Start, data[bs[0].Start:bs[0].End]); err != nil {
			t.Fatal(err)
		}
	}
	m := download.NewManager(download.Config{TempDir: t.TempDir()})
	m.Add(pf)
	t.Cleanup(func() { m.Cancel(link.Hash) })
	r := NewREST(m, restKey, "test")
	srv := httptest.NewServer(r)
	defer srv.Close()

	var d RDownload
	call(t, srv, "GET", "/api/v1/downloads/"+link.Hash.String(), "", "", &d)
	if d.Playable != ed2k.PartSize || !strings.Contains(d.Stream, "/stream?t=") {
		t.Fatalf("%+v", d)
	}
	get := func(url, rng string) (int, http.Header, []byte) {
		req, _ := http.NewRequest("GET", srv.URL+url, nil)
		if rng != "" {
			req.Header.Set("Range", rng)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, resp.Header, b
	}
	code, h, b := get(d.Stream, "bytes=100-199")
	if code != 206 || !bytes.Equal(b, data[100:200]) || h.Get("Content-Range") != "bytes 100-199/19461000" {
		t.Fatalf("range: %d %q", code, h.Get("Content-Range"))
	}
	if h.Get("Content-Type") != "video/x-matroska" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Content-Security-Policy") != "sandbox" {
		t.Fatalf("headers %v", h)
	}
	// Past what is downloaded: cut where it ends.
	code, h, b = get(d.Stream, "bytes=9727000-")
	if code != 206 || len(b) != 1000 || h.Get("Content-Range") != "bytes 9727000-9727999/19461000" {
		t.Fatalf("cut: %d %d %q", code, len(b), h.Get("Content-Range"))
	}
	if code, _, _ = get(d.Stream, "bytes=9728000-"); code != 416 {
		t.Fatalf("not downloaded: %d", code)
	}
	if code, _, b = get(d.Stream, ""); code != 200 || len(b) != int(ed2k.PartSize) {
		t.Fatalf("whole: %d %d", code, len(b))
	}
	if _, h, _ = get(d.Stream+"&download=1", "bytes=0-9"); h.Get("Content-Disposition") != `attachment; filename=Example.Film.mkv` {
		t.Fatalf("save: %q", h.Get("Content-Disposition"))
	}
	// Without the token, or another download's, or elsewhere: no.
	if code, _, _ = get("/api/v1/downloads/"+link.Hash.String()+"/stream", ""); code != 401 {
		t.Fatalf("no token: %d", code)
	}
	other := ed2k.Hash{1}
	if code, _, _ = get("/api/v1/downloads/"+other.String()+"/stream?t="+r.streamToken(link.Hash), ""); code != 401 {
		t.Fatalf("other's token: %d", code)
	}
	if code, _, _ = get("/api/v1/downloads?t="+r.streamToken(link.Hash), ""); code != 401 {
		t.Fatalf("token elsewhere: %d", code)
	}
}

func TestParseRange(t *testing.T) {
	for _, c := range []struct {
		in         string
		start, end int64
		ok         bool
	}{
		{"", 0, 99, true},
		{"bytes=0-", 0, 99, true},
		{"bytes=10-20", 10, 20, true},
		{"bytes=10-500", 10, 99, true},
		{"bytes=-30", 70, 99, true},
		{"bytes=-300", 0, 99, true},
		{"bytes=5-10,20-30", 5, 10, true},
		{"bytes=100-", 0, 0, false},
		{"bytes=20-10", 0, 0, false},
		{"bytes=x-", 0, 0, false},
		{"items=0-1", 0, 0, false},
		{"bytes=-0", 0, 0, false},
	} {
		s, e, _, ok := parseRange(c.in, 100)
		if ok != c.ok || ok && (s != c.start || e != c.end) {
			t.Errorf("%q: %d-%d %v", c.in, s, e, ok)
		}
	}
}
