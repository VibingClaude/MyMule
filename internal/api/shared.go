package api

import (
	"net/http"

	"mymule/internal/ed2k"
)

// RShared is a shared file, as GET /api/v1/shared lists it.
type RShared struct {
	Hash     string `json:"hash"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Folder   string `json:"folder,omitempty"` // where it is; absent for a download not finished
	Partial  bool   `json:"partial"`          // a download not finished: its verified parts are shared
	Parts    int    `json:"parts,omitempty"`  // partial: parts of the file
	Have     int    `json:"have,omitempty"`   // partial: parts verified, the ones shared
	Uploaded int64  `json:"uploaded"`         // bytes sent since MyMule started
	Link     string `json:"link"`
}

// listShared: every shared file, by name ({"files": []} with sharing off).
func (r *REST) listShared(w http.ResponseWriter, req *http.Request) {
	files := r.m.SharedFiles()
	out := make([]RShared, 0, len(files))
	for _, f := range files {
		out = append(out, RShared{Hash: f.Hash.String(), Name: f.Name, Size: f.Size, Folder: f.Folder,
			Partial: f.Partial, Parts: f.Parts, Have: f.Have, Uploaded: f.Uploaded,
			Link: ed2k.Link{Name: f.Name, Size: f.Size, Hash: f.Hash}.String()})
	}
	reply(w, map[string]any{"files": out})
}
