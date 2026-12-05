package api

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mymule/internal/download"
	"mymule/internal/share"
)

// The shared files are listed: where each is, and a download not
// finished with the parts it shares.
func TestShared(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Example.Song.mp3"), []byte("some music, not much of it"), 0o644)
	lib := share.NewLibrary([]string{dir}, "", nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go lib.Run(ctx, time.Hour)
	deadline := time.Now().Add(5 * time.Second)
	for lib.Status().Files != 1 || lib.Status().ToHash != 0 {
		if time.Now().After(deadline) {
			t.Fatal("not hashed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	m := download.NewManager(download.Config{TempDir: t.TempDir(), Library: lib})
	srv := httptest.NewServer(NewREST(m, restKey, "test"))
	defer srv.Close()
	if code := call(t, srv, "POST", "/api/v1/downloads", "application/json", `{"links":["`+linkA+`"]}`, nil); code != 200 {
		t.Fatalf("add: %d", code)
	}
	t.Cleanup(func() { m.Cancel(mustHash(t, "0123456789ABCDEF0123456789ABCDEF")) })
	var got struct{ Files []RShared }
	call(t, srv, "GET", "/api/v1/shared", "", "", &got)
	if len(got.Files) != 2 {
		t.Fatalf("%+v", got)
	}
	var song, part RShared
	for _, f := range got.Files {
		if f.Partial {
			part = f
		} else {
			song = f
		}
	}
	if song.Name != "Example.Song.mp3" || song.Folder != dir || song.Size != 26 || song.Link == "" {
		t.Fatalf("song %+v", song)
	}
	if part.Name != "example-a.iso" || part.Folder != "" || part.Parts != 3 || part.Have != 0 {
		t.Fatalf("partial %+v", part)
	}

	// Sharing off: none.
	srv2 := httptest.NewServer(NewREST(download.NewManager(download.Config{TempDir: t.TempDir()}), restKey, "test"))
	defer srv2.Close()
	got.Files = nil
	call(t, srv2, "GET", "/api/v1/shared", "", "", &got)
	if got.Files == nil || len(got.Files) != 0 {
		t.Fatalf("off: %+v", got)
	}
}
