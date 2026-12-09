package download

import (
	"errors"

	"mymule/internal/ed2k"
)

// Watching a download before it is complete. Only verified data is
// played: data that matched its part's hash, as served to other peers.

// ErrNotPlayable: the download has nothing verified to play there.
var ErrNotPlayable = errors.New("that part of the file is not downloaded yet")

// Playable returns how many bytes from off are verified, one after
// another (0: none).
func (pf *PartFile) Playable(off int64) int64 {
	pf.mu.Lock()
	defer pf.mu.Unlock()
	if off < 0 || off >= pf.Size {
		return 0
	}
	end := off
	for p := int(off / ed2k.PartSize); p < len(pf.verified) && pf.verified[p]; p++ {
		end = min(pf.Size, int64(p+1)*ed2k.PartSize)
	}
	return end - off
}

// Playback is a download to watch: a finished one is its file (Path), one
// not finished its verified data.
type Playback struct {
	Name string
	Size int64
	Path string // finished: the file
	pf   *PartFile
}

// Playback returns download h to watch.
func (m *Manager) Playback(h ed2k.Hash) (Playback, error) {
	m.mu.Lock()
	if hd := m.httpFiles[h]; hd != nil {
		p := Playback{Name: hd.name, Size: max(0, hd.size)}
		if hd.finished {
			p.Path = hd.path
		}
		m.mu.Unlock()
		if p.Path == "" {
			return Playback{}, ErrNotPlayable
		}
		return p, nil
	}
	f := m.files[h]
	var p Playback
	if f != nil {
		p = Playback{Name: f.pf.Name, Size: f.pf.Size}
		if f.finished {
			p.Path = f.path
		} else {
			p.pf = f.pf
		}
	}
	m.mu.Unlock()
	if f == nil {
		return Playback{}, ErrNotFound
	}
	return p, nil
}

// Available returns how many bytes from off can be played, one after
// another.
func (p Playback) Available(off int64) int64 {
	if p.pf == nil {
		return max(0, p.Size-off)
	}
	return p.pf.Playable(off)
}

// ReadAt reads verified data of a download not finished.
func (p Playback) ReadAt(b []byte, off int64) (int, error) {
	if p.pf == nil {
		return 0, ErrNotPlayable
	}
	n, err := p.pf.ReadVerified(b, off)
	if err != nil {
		return n, ErrNotPlayable
	}
	return n, nil
}
