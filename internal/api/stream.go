package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"mymule/internal/download"
	"mymule/internal/ed2k"
)

// Watching a download, finished or not: GET /api/v1/downloads/{hash}/stream
// serves its file, or the data already downloaded and verified, with
// ranges, as a video player asks for it. Besides the API key and the web
// interface's session, the address can carry ?t=, a token for that one
// download (see streamToken), so a player such as VLC can open it. With
// ?download=1 the browser saves the file instead of playing it.

// mediaTypes are the types of files played; anything else is served as
// bytes (never as a page: it is a file from the network).
var mediaTypes = map[string]string{
	".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/quicktime",
	".webm": "video/webm", ".mkv": "video/x-matroska", ".avi": "video/x-msvideo",
	".mpg": "video/mpeg", ".mpeg": "video/mpeg", ".ts": "video/mp2t",
	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".ogg": "audio/ogg",
	".opus": "audio/ogg", ".flac": "audio/flac", ".wav": "audio/wav",
}

func mediaType(name string) string {
	if t, ok := mediaTypes[strings.ToLower(filepath.Ext(name))]; ok {
		return t
	}
	return "application/octet-stream"
}

// streamToken is the token of download h's stream address: it opens that
// download's stream only, and changes with the API key.
func (r *REST) streamToken(h ed2k.Hash) string {
	mac := hmac.New(sha256.New, []byte(r.key))
	mac.Write([]byte("stream:" + h.String()))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

// streamURL is download h's stream address, with its token.
func (r *REST) streamURL(h ed2k.Hash) string {
	return "/api/v1/downloads/" + h.String() + "/stream?t=" + r.streamToken(h)
}

// streamAllowed reports whether req is a stream request with its token.
func (r *REST) streamAllowed(req *http.Request) bool {
	if req.Method != http.MethodGet && req.Method != http.MethodHead || r.key == "" {
		return false
	}
	rest, ok := strings.CutPrefix(req.URL.Path, "/api/v1/downloads/")
	if !ok {
		return false
	}
	hash, ok := strings.CutSuffix(rest, "/stream")
	if !ok {
		return false
	}
	h, err := ed2k.ParseHash(hash)
	t := req.URL.Query().Get("t")
	return err == nil && t != "" && hmac.Equal([]byte(t), []byte(r.streamToken(h)))
}

func (r *REST) stream(w http.ResponseWriter, req *http.Request) {
	h, err := ed2k.ParseHash(req.PathValue("hash"))
	if err != nil {
		fail(w, http.StatusBadRequest, errors.New("hash must be the 32-character ed2k hash"))
		return
	}
	p, err := r.m.Playback(h)
	if err != nil {
		fail(w, errCode(err), err)
		return
	}
	// ?download=1: to save it (the browser asks where), not to play it.
	disposition := "inline"
	if req.URL.Query().Get("download") != "" {
		disposition = "attachment"
	}
	header := func() {
		hd := w.Header()
		hd.Set("Content-Type", mediaType(p.Name))
		cd := mime.FormatMediaType(disposition, map[string]string{"filename": p.Name})
		if cd == "" {
			cd = disposition
		}
		hd.Set("Content-Disposition", cd)
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Content-Security-Policy", "sandbox")
		hd.Set("Cache-Control", "no-store")
		hd.Set("Accept-Ranges", "bytes")
	}
	if p.Path != "" {
		f, err := os.Open(p.Path)
		if err != nil {
			fail(w, http.StatusNotFound, errors.New("the finished file is no longer there"))
			return
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || !st.Mode().IsRegular() {
			fail(w, http.StatusNotFound, errors.New("the finished file is no longer there"))
			return
		}
		header()
		http.ServeContent(w, req, "", st.ModTime(), f)
		return
	}
	start, end, ranged, ok := parseRange(req.Header.Get("Range"), p.Size)
	avail := int64(0)
	if ok {
		avail = p.Available(start)
	}
	if avail == 0 {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", p.Size))
		fail(w, http.StatusRequestedRangeNotSatisfiable, download.ErrNotPlayable)
		return
	}
	// Up to where it is downloaded: the player asks again for the rest.
	end = min(end, start+avail-1)
	n := end - start + 1
	header()
	w.Header().Set("Content-Length", strconv.FormatInt(n, 10))
	if ranged {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, p.Size))
		w.WriteHeader(http.StatusPartialContent)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	if req.Method == http.MethodHead {
		return
	}
	io.Copy(w, io.NewSectionReader(p, start, n))
}

// parseRange reads a Range header of one range (of several, the first)
// in a file of size bytes. Without one it is the whole file.
func parseRange(s string, size int64) (start, end int64, ranged, ok bool) {
	if s == "" {
		return 0, size - 1, false, size > 0
	}
	spec, found := strings.CutPrefix(s, "bytes=")
	if !found {
		return 0, 0, true, false
	}
	spec, _, _ = strings.Cut(spec, ",")
	a, b, found := strings.Cut(strings.TrimSpace(spec), "-")
	if !found {
		return 0, 0, true, false
	}
	if a == "" { // the last b bytes
		n, err := strconv.ParseInt(b, 10, 64)
		if err != nil || n <= 0 {
			return 0, 0, true, false
		}
		return max(0, size-n), size - 1, true, size > 0
	}
	start, err := strconv.ParseInt(a, 10, 64)
	if err != nil || start < 0 || start >= size {
		return 0, 0, true, false
	}
	end = size - 1
	if b != "" {
		e, err := strconv.ParseInt(b, 10, 64)
		if err != nil || e < start {
			return 0, 0, true, false
		}
		end = min(e, size-1)
	}
	return start, end, true, true
}
