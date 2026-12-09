package download

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"encoding/json"

	"mymule/internal/ed2k"
	"mymule/internal/fsutil"
)

// ErrBadHTTPURL is returned when an HTTP/HTTPS direct download URL is invalid.
var ErrBadHTTPURL = errors.New("invalid http/https URL")

// IsHTTPURL reports whether s looks like an HTTP or HTTPS URL.
func IsHTTPURL(s string) bool {
	s = strings.TrimSpace(s)
	lower := strings.ToLower(s)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// HTTPHash derives a deterministic 16-byte identifier for an HTTP/HTTPS URL
// so it can share the manager's hash-addressed control and REST APIs.
func HTTPHash(rawURL string) ed2k.Hash {
	sum := sha256.Sum256([]byte("http:" + strings.TrimSpace(rawURL)))
	var h ed2k.Hash
	copy(h[:], sum[:16])
	return h
}

type httpMeta struct {
	Hash     string    `json:"hash"`
	URL      string    `json:"url"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Done     int64     `json:"done"`
	Priority int       `json:"priority"`
	Paused   bool      `json:"paused"`
	Error    string    `json:"error,omitempty"`
	Added    time.Time `json:"added"`
}

type httpDownload struct {
	hash     ed2k.Hash
	url      string
	name     string
	size     int64 // -1 if unknown
	done     int64
	tempPath string
	metaPath string
	path     string
	priority int
	paused   bool
	finished bool
	active   bool
	errMsg   string
	added    time.Time

	cancel context.CancelFunc

	bytes      atomic.Int64
	speedBytes int64
	speedTime  time.Time
	speed      float64
}

func filenameFromURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "download"
	}
	base := path.Base(u.Path)
	if unescaped, err := url.PathUnescape(base); err == nil && unescaped != "" {
		base = unescaped
	}
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == "/" {
		host := u.Hostname()
		if host != "" {
			return SanitizeName(host + "_download")
		}
		return "download"
	}
	return SanitizeName(base)
}

func filenameFromHeader(cd string) string {
	if cd == "" {
		return ""
	}
	_, params, err := mime.ParseMediaType(cd)
	if err != nil {
		return ""
	}
	if fn := strings.TrimSpace(params["filename"]); fn != "" {
		return SanitizeName(filepath.Base(fn))
	}
	return ""
}

func (h *httpDownload) saveMeta() error {
	if h.metaPath == "" {
		return nil
	}
	meta := httpMeta{
		Hash:     h.hash.String(),
		URL:      h.url,
		Name:     h.name,
		Size:     h.size,
		Done:     h.done,
		Priority: h.priority,
		Paused:   h.paused,
		Error:    h.errMsg,
		Added:    h.added,
	}
	data, err := json.MarshalIndent(meta, "", " ")
	if err != nil {
		return err
	}
	return fsutil.WriteFile(h.metaPath, data, 0o644)
}

// AddHTTP registers and starts a direct HTTP/HTTPS download.
func (m *Manager) AddHTTP(rawURL string) (ed2k.Hash, string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if !IsHTTPURL(rawURL) {
		return ed2k.Hash{}, "", ErrBadHTTPURL
	}
	if m.cfg.TempDir == "" {
		return ed2k.Hash{}, "", ErrNoTempDir
	}
	if err := os.MkdirAll(m.cfg.TempDir, 0o755); err != nil {
		return ed2k.Hash{}, "", err
	}
	hash := HTTPHash(rawURL)
	name := filenameFromURL(rawURL)

	m.mu.Lock()
	if _, exists := m.httpFiles[hash]; exists {
		m.mu.Unlock()
		return hash, name, ErrExists
	}
	if _, exists := m.files[hash]; exists {
		m.mu.Unlock()
		return hash, name, ErrExists
	}
	hd := &httpDownload{
		hash:      hash,
		url:       rawURL,
		name:      name,
		size:      -1,
		tempPath:  filepath.Join(m.cfg.TempDir, hash.String()+".http.part"),
		metaPath:  filepath.Join(m.cfg.TempDir, hash.String()+".http.json"),
		priority:  Normal,
		added:     time.Now(),
		speedTime: time.Now(),
	}
	if info, err := os.Stat(hd.tempPath); err == nil && info.Mode().IsRegular() {
		hd.done = info.Size()
	}
	if err := hd.saveMeta(); err != nil {
		m.mu.Unlock()
		return ed2k.Hash{}, "", err
	}
	m.httpFiles[hash] = hd
	canStart := m.ctx != nil && m.ctx.Err() == nil && !m.closing
	if canStart {
		m.startHTTPLocked(hd)
	}
	m.mu.Unlock()

	m.cfg.Log("added http download %s (%s)", name, rawURL)
	return hash, name, nil
}

// loadHTTPFromDir loads unfinished HTTP downloads saved in TempDir.
func (m *Manager) loadHTTPFromDir() {
	if m.cfg.TempDir == "" {
		return
	}
	entries, err := os.ReadDir(m.cfg.TempDir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".http.json") {
			continue
		}
		metaPath := filepath.Join(m.cfg.TempDir, e.Name())
		data, err := os.ReadFile(metaPath)
		if err != nil {
			continue
		}
		var meta httpMeta
		if err := json.Unmarshal(data, &meta); err != nil || !IsHTTPURL(meta.URL) {
			continue
		}
		hash, err := ed2k.ParseHash(meta.Hash)
		if err != nil {
			hash = HTTPHash(meta.URL)
		}
		tempPath := filepath.Join(m.cfg.TempDir, hash.String()+".http.part")
		var done int64
		if info, err := os.Stat(tempPath); err == nil && info.Mode().IsRegular() {
			done = info.Size()
		}
		name := meta.Name
		if name == "" {
			name = filenameFromURL(meta.URL)
		}
		m.mu.Lock()
		if _, ok := m.httpFiles[hash]; !ok {
			m.httpFiles[hash] = &httpDownload{
				hash:      hash,
				url:       meta.URL,
				name:      name,
				size:      meta.Size,
				done:      done,
				tempPath:  tempPath,
				metaPath:  metaPath,
				priority:  meta.Priority,
				paused:    meta.Paused,
				errMsg:    meta.Error,
				added:     meta.Added,
				speedTime: time.Now(),
			}
		}
		m.mu.Unlock()
	}
}

func (m *Manager) startPendingHTTP() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ctx == nil || m.ctx.Err() != nil || m.closing {
		return
	}
	for _, hd := range m.httpFiles {
		if !hd.finished && !hd.paused && !hd.active {
			m.startHTTPLocked(hd)
		}
	}
}

func (m *Manager) startHTTPLocked(hd *httpDownload) {
	if hd.active || hd.finished || hd.paused || m.ctx == nil || m.closing {
		return
	}
	ctx, cancel := context.WithCancel(m.ctx)
	hd.cancel = cancel
	hd.active = true
	hd.errMsg = ""
	hd.speedTime = time.Now()
	hd.speedBytes = hd.bytes.Load()
	hd.speed = 0
	m.wg.Add(1)
	go m.runHTTPDownload(ctx, hd)
}

func newHTTPClient() *http.Client {
	tr := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   15 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          20,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}
	return &http.Client{Transport: tr}
}

func (m *Manager) runHTTPDownload(ctx context.Context, hd *httpDownload) {
	defer m.wg.Done()
	defer func() {
		m.mu.Lock()
		hd.active = false
		hd.cancel = nil
		hd.speed = 0
		m.mu.Unlock()
	}()

	client := newHTTPClient()
	const maxRetries = 3
	backoffs := []time.Duration{time.Second, 3 * time.Second, 6 * time.Second}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if ctx.Err() != nil {
			return
		}
		if m.diskLow.Load() {
			m.mu.Lock()
			hd.paused = true
			hd.errMsg = "disk nearly full"
			_ = hd.saveMeta()
			m.mu.Unlock()
			return
		}
		if attempt > 0 {
			wait := backoffs[min(attempt-1, len(backoffs)-1)]
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
		}

		err := m.downloadHTTPOnce(ctx, client, hd)
		if err == nil {
			m.finishHTTPDownload(hd)
			return
		}
		if ctx.Err() != nil {
			// Paused, cancelled, or shutting down.
			m.mu.Lock()
			_ = hd.saveMeta()
			m.mu.Unlock()
			return
		}
		lastErr = err
		m.cfg.Debug("http download %s attempt %d failed: %v", hd.name, attempt+1, err)
	}

	m.mu.Lock()
	hd.paused = true
	if lastErr != nil {
		hd.errMsg = lastErr.Error()
	}
	_ = hd.saveMeta()
	name := hd.name
	m.mu.Unlock()
	if lastErr != nil {
		m.cfg.Log("http download %s failed: %v", name, lastErr)
		if m.cfg.OnError != nil {
			m.cfg.OnError(name, lastErr)
		}
	}
}

func parseContentRangeTotal(cr string) (int64, bool) {
	// Format: "bytes 0-99/100" or "bytes */100"
	slash := strings.LastIndexByte(cr, '/')
	if slash < 0 {
		return 0, false
	}
	totalStr := strings.TrimSpace(cr[slash+1:])
	if totalStr == "*" || totalStr == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(totalStr, 10, 64)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

func (m *Manager) downloadHTTPOnce(ctx context.Context, client *http.Client, hd *httpDownload) error {
	m.mu.Lock()
	rawURL := hd.url
	tempPath := hd.tempPath
	m.mu.Unlock()

	var offset int64
	if info, err := os.Stat(tempPath); err == nil && info.Mode().IsRegular() {
		offset = info.Size()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MyMule/1.0")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// If server rejected our Range (e.g. file already complete or changed), retry from 0 if needed.
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && offset > 0 {
		if total, ok := parseContentRangeTotal(resp.Header.Get("Content-Range")); ok && total == offset {
			m.mu.Lock()
			hd.size = total
			hd.done = offset
			m.mu.Unlock()
			return nil
		}
		_ = os.Remove(tempPath)
		return fmt.Errorf("range not satisfiable (retrying from start)")
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("HTTP %s", resp.Status)
	}

	appendMode := resp.StatusCode == http.StatusPartialContent && offset > 0
	var totalSize int64 = -1
	if appendMode {
		if total, ok := parseContentRangeTotal(resp.Header.Get("Content-Range")); ok {
			totalSize = total
		} else if resp.ContentLength >= 0 {
			totalSize = offset + resp.ContentLength
		}
	} else {
		offset = 0
		if resp.ContentLength >= 0 {
			totalSize = resp.ContentLength
		}
	}

	headerName := filenameFromHeader(resp.Header.Get("Content-Disposition"))
	if headerName == "" && resp.Request != nil && resp.Request.URL != nil {
		if finalName := filenameFromURL(resp.Request.URL.String()); finalName != "" && finalName != "download" {
			headerName = finalName
		}
	}

	m.mu.Lock()
	if headerName != "" {
		hd.name = headerName
	}
	if totalSize >= 0 {
		hd.size = totalSize
	}
	hd.done = offset
	_ = hd.saveMeta()
	m.mu.Unlock()

	flags := os.O_CREATE | os.O_WRONLY
	if appendMode {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(tempPath, flags, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 32*1024)
	for {
		if m.diskLow.Load() {
			return errors.New("disk nearly full")
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if m.dlLimit != nil {
				m.dlLimit.Wait(n)
			}
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			hd.bytes.Add(int64(n))
			m.received.Add(int64(n))
			m.mu.Lock()
			hd.done += int64(n)
			m.mu.Unlock()
		}
		if rerr != nil {
			if errors.Is(rerr, io.EOF) {
				break
			}
			return rerr
		}
	}
	if err := f.Sync(); err != nil {
		return err
	}
	m.mu.Lock()
	if hd.size < 0 {
		hd.size = hd.done
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) finishHTTPDownload(hd *httpDownload) {
	m.mu.Lock()
	name := hd.name
	tempPath := hd.tempPath
	metaPath := hd.metaPath
	hash := hd.hash
	m.mu.Unlock()

	dir := m.cfg.IncomingDir
	if dir == "" {
		dir = m.cfg.TempDir
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		m.mu.Lock()
		hd.paused = true
		hd.errMsg = err.Error()
		_ = hd.saveMeta()
		m.mu.Unlock()
		return
	}
	dst, err := ReserveName(filepath.Join(dir, SanitizeName(name)))
	if err != nil {
		m.mu.Lock()
		hd.paused = true
		hd.errMsg = err.Error()
		_ = hd.saveMeta()
		m.mu.Unlock()
		return
	}
	if err := os.Rename(tempPath, dst); err != nil {
		if cerr := copyFile(tempPath, dst); cerr != nil {
			_ = os.Remove(dst)
			m.mu.Lock()
			hd.paused = true
			hd.errMsg = cerr.Error()
			_ = hd.saveMeta()
			m.mu.Unlock()
			return
		}
		_ = os.Remove(tempPath)
	}
	_ = os.Remove(metaPath)

	m.mu.Lock()
	hd.finished = true
	hd.paused = false
	hd.errMsg = ""
	hd.path = dst
	if hd.size < 0 {
		hd.size = hd.done
	}
	m.mu.Unlock()

	m.cfg.Log("finished http download %s -> %s", name, dst)
	if m.cfg.OnComplete != nil {
		m.cfg.OnComplete(hash, name, dst)
	}
}
