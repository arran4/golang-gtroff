// Package skill provides the portable gtroff-diff agent recipe bundle.
package skill

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

const (
	Name        = "gtroff-diff"
	Version     = "1.0.0"
	description = "Compare roff/man revisions semantically or as unified source diffs with source provenance."
)

//go:embed builtin/gtroff-diff/* builtin/gtroff-diff/references/*
var bundled embed.FS

type Contracts struct {
	InventorySchema int      `json:"inventorySchema"`
	DiffSchema      int      `json:"diffSchema"`
	Capabilities    []string `json:"capabilities"`
}

type Entry struct {
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	SchemaVersion int       `json:"schemaVersion"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Description   string    `json:"description"`
	Format        string    `json:"format"`
	Entrypoint    string    `json:"entrypoint"`
	Repository    string    `json:"repository"`
	Contracts     Contracts `json:"contracts"`
	Files         []Entry   `json:"files"`
}

type File struct {
	Path string
	Data []byte
}

type Bundle struct {
	manifest Manifest
	files    []File
	encoded  []byte
}

func Load() (*Bundle, error) {
	b := &Bundle{manifest: Manifest{
		SchemaVersion: 1,
		Name:          Name,
		Version:       Version,
		Description:   description,
		Format:        "portable-skill-v1",
		Entrypoint:    "SKILL.md",
		Repository:    "https://github.com/arran4/golang-gtroff",
		Contracts: Contracts{
			InventorySchema: 1,
			DiffSchema:      1,
			Capabilities:    []string{"semantic-diff", "source-diff", "source-provenance", "bounded-includes", "json-output", "jsonl-output"},
		},
	}}
	prefix := "builtin/" + Name + "/"
	err := fs.WalkDir(bundled, "builtin/"+Name, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel := strings.TrimPrefix(path, prefix)
		data, err := bundled.ReadFile(path)
		if err != nil {
			return err
		}
		b.files = append(b.files, File{rel, data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(b.files, func(i, j int) bool { return b.files[i].Path < b.files[j].Path })
	for _, f := range b.files {
		sum := fmt.Sprintf("%x", sha256.Sum256(f.Data))
		b.manifest.Files = append(b.manifest.Files, Entry{f.Path, len(f.Data), sum})
	}
	b.encoded, err = json.MarshalIndent(b.manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	b.encoded = append(b.encoded, '\n')
	return b, nil
}

func (b *Bundle) Manifest() Manifest { return b.manifest }

func (b *Bundle) ReadFile(path string) ([]byte, error) {
	if path == "manifest.json" {
		return append([]byte(nil), b.encoded...), nil
	}
	for _, f := range b.files {
		if f.Path == path {
			return append([]byte(nil), f.Data...), nil
		}
	}
	return nil, fs.ErrNotExist
}
