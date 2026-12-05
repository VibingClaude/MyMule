package download

import (
	"bytes"
	"testing"

	"mymule/internal/ed2k"
	"mymule/internal/peer"
)

// In order: the first and last parts, then the rest in order; what is
// verified from the start can be played, and nothing else is read.
func TestPlayback(t *testing.T) {
	data := testData(int(ed2k.PartSize)*4 + 5000) // five parts
	link, fh := linkFor(t, "Example.Film.mkv", data)
	pf, err := create(t.TempDir(), link, false)
	if err != nil {
		t.Fatal(err)
	}
	defer pf.Close()
	pf.SetHashSet(fh.Parts)
	pf.SetPreview(true)
	perPart := int((ed2k.PartSize + peer.BlockSize - 1) / peer.BlockSize)
	serve(t, pf, "peer:1", nil, data, 2*perPart+1) // parts 0, 4 and 1
	if got := pf.VerifiedParts(); !got[0] || !got[1] || got[2] || got[3] || !got[4] {
		t.Fatalf("verified %v", got)
	}
	if n := pf.Playable(0); n != 2*ed2k.PartSize {
		t.Fatalf("playable from 0: %d", n)
	}
	if n := pf.Playable(2 * ed2k.PartSize); n != 0 {
		t.Fatalf("playable from part 2: %d", n)
	}
	if n := pf.Playable(4*ed2k.PartSize + 10); n != 4990 {
		t.Fatalf("playable at the end: %d", n)
	}

	m := NewManager(Config{TempDir: t.TempDir()})
	m.Add(pf)
	p, err := m.Playback(link.Hash)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 1000)
	if _, err := p.ReadAt(b, ed2k.PartSize-500); err != nil || !bytes.Equal(b, data[ed2k.PartSize-500:ed2k.PartSize+500]) {
		t.Fatalf("read: %v", err)
	}
	if _, err := p.ReadAt(b, 2*ed2k.PartSize-500); err != ErrNotPlayable {
		t.Fatalf("read into a part not downloaded: %v", err)
	}
	_, files := m.Status()
	if files[0].Playable != 2*ed2k.PartSize {
		t.Fatalf("status: %d", files[0].Playable)
	}
	if _, err := m.Playback(ed2k.Hash{1}); err != ErrNotFound {
		t.Fatal(err)
	}
}
