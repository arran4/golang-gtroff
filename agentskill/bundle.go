// Package agentskill exposes bundled, portable agent instructions for supported
// roff/man workflows. It never chooses an agent configuration path, opens a
// network connection or executes a bundled command.
package agentskill

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"reflect"
	"sort"
	"strings"
)

var (
	// ErrNotFound identifies a name outside the embedded bundle registry.
	ErrNotFound = errors.New("unknown bundled agent skill")
	// ErrPath identifies an invalid artifact-relative path.
	ErrPath = errors.New("invalid skill artifact path")
	// ErrConflict identifies an existing export destination.
	ErrConflict = errors.New("skill destination already exists")
)

// Name identifies the original bundled query/extraction recipe.
const Name = "gtroff-query-extract"

// Version is the default content/contract version of the bundled recipes.
const Version = "1.1.0"

//go:embed builtin
var bundled embed.FS

//go:embed LICENSE
var projectLicense []byte

// Contracts names capability/schema requirements rather than claiming that a
// particular executable build implements every optional feature.
type Contracts struct {
	InventorySchema int      `json:"inventorySchema"`
	QuerySchema     int      `json:"querySchema,omitempty"`
	ExtractSchema   int      `json:"extractSchema,omitempty"`
	EditSchema      int      `json:"editSchema,omitempty"`
	AnalyzeSchema   int      `json:"analyzeSchema,omitempty"`
	LintSchema      int      `json:"lintSchema,omitempty"`
	Capabilities    []string `json:"capabilities"`
}

// Metadata describes a skill registered in an embedded filesystem.
type Metadata struct {
	Name        string    `json:"name"`
	Version     string    `json:"version"`
	Description string    `json:"description"`
	Entrypoint  string    `json:"entrypoint"`
	Contracts   Contracts `json:"contracts"`
}

type registryFile struct {
	SchemaVersion int        `json:"schemaVersion"`
	Skills        []Metadata `json:"skills"`
}

// Entry identifies the exact bytes of one exported artifact.
type Entry struct {
	Path   string `json:"path"`
	Bytes  int    `json:"bytes"`
	SHA256 string `json:"sha256"`
}

// Manifest describes portable content and the CLI contracts it requires.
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

// Info is a discovery summary whose digest covers the complete manifest.
type Info struct {
	Name           string `json:"name"`
	Version        string `json:"version"`
	Description    string `json:"description"`
	ManifestSHA256 string `json:"manifestSha256"`
}

// File contains a copy of one exported artifact, including the deterministic
// manifest.json. Manifest.Files covers authored assets, excluding itself.
type File struct {
	Path string
	Data []byte
}

// Bundle is immutable. Obtain it through Lookup or LoadFS; byte/slice accessors copy data.
type Bundle struct {
	manifest Manifest
	files    []File
	encoded  []byte
}

func loadRegistry() ([]Metadata, error) {
	data, err := bundled.ReadFile("builtin/registry.json")
	if err != nil {
		return nil, err
	}
	var reg registryFile
	if err := json.Unmarshal(data, &reg); err != nil {
		return nil, err
	}
	if reg.SchemaVersion != 1 {
		return nil, fmt.Errorf("unsupported skill registry schema %d", reg.SchemaVersion)
	}
	sort.Slice(reg.Skills, func(i, j int) bool { return reg.Skills[i].Name < reg.Skills[j].Name })
	return reg.Skills, nil
}

// List returns summaries of all bundled recipes in deterministic name order.
func List() ([]Info, error) {
	entries, err := loadRegistry()
	if err != nil {
		return nil, err
	}
	infos := make([]Info, 0, len(entries))
	for _, meta := range entries {
		bundle, err := LoadProjectFS(bundled, "builtin/"+meta.Name, meta)
		if err != nil {
			return nil, err
		}
		infos = append(infos, bundle.Info())
	}
	return infos, nil
}

// Lookup loads a known embedded recipe without opening host files.
func Lookup(name string) (*Bundle, error) {
	if !validName(name) {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
	}
	entries, err := loadRegistry()
	if err != nil {
		return nil, err
	}
	for _, meta := range entries {
		if meta.Name == name {
			return LoadProjectFS(bundled, "builtin/"+meta.Name, meta)
		}
	}
	return nil, fmt.Errorf("%w: %q", ErrNotFound, name)
}

// LoadFS constructs a deterministic portable Bundle from dir inside fsys.
func LoadFS(fsys fs.FS, dir string, meta Metadata) (*Bundle, error) {
	return loadFS(fsys, dir, meta, nil)
}

// LoadProjectFS loads a project-owned skill and supplies the canonical project
// skill licence as its exported LICENSE. External bundles should use LoadFS
// with their own licence instead. An explicit bundle LICENSE is rejected.
func LoadProjectFS(fsys fs.FS, dir string, meta Metadata) (*Bundle, error) {
	return loadFS(fsys, dir, meta, projectLicense)
}

func loadFS(fsys fs.FS, dir string, meta Metadata, license []byte) (*Bundle, error) {
	if fsys == nil || !validName(meta.Name) {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, meta.Name)
	}
	if meta.Entrypoint == "" {
		meta.Entrypoint = "SKILL.md"
	}
	if !validPath(meta.Entrypoint) {
		return nil, ErrPath
	}
	caps := append([]string(nil), meta.Contracts.Capabilities...)
	contracts := meta.Contracts
	contracts.Capabilities = caps
	b := &Bundle{manifest: Manifest{
		SchemaVersion: 1,
		Name:          meta.Name,
		Version:       meta.Version,
		Description:   meta.Description,
		Format:        "portable-skill-v1",
		Entrypoint:    meta.Entrypoint,
		Repository:    "https://github.com/arran4/golang-gtroff",
		Contracts:     contracts,
	}}
	cleanDir := strings.TrimSuffix(dir, "/")
	prefix := cleanDir + "/"
	err := fs.WalkDir(fsys, cleanDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		relative := strings.TrimPrefix(path, prefix)
		if !validPath(relative) {
			return ErrPath
		}
		if license != nil && relative == "LICENSE" {
			return fmt.Errorf("project skill %s contains a duplicate LICENSE", meta.Name)
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		b.files = append(b.files, File{relative, data})
		return nil
	})
	if err != nil {
		return nil, err
	}
	if license != nil {
		b.files = append(b.files, File{"LICENSE", append([]byte(nil), license...)})
	}
	sort.Slice(b.files, func(i, j int) bool { return b.files[i].Path < b.files[j].Path })
	found := false
	for _, file := range b.files {
		if file.Path == b.manifest.Entrypoint {
			found = true
		}
		b.manifest.Files = append(b.manifest.Files, Entry{file.Path, len(file.Data), digest(file.Data)})
	}
	if !found {
		return nil, fmt.Errorf("missing bundled skill entrypoint %q for %s", b.manifest.Entrypoint, meta.Name)
	}
	b.encoded, err = json.MarshalIndent(b.manifest, "", "  ")
	if err != nil {
		return nil, err
	}
	b.encoded = append(b.encoded, '\n')
	return b, nil
}

// Info returns the recipe identity and deterministic manifest digest.
func (b *Bundle) Info() Info {
	return Info{b.manifest.Name, b.manifest.Version, b.manifest.Description, digest(b.encoded)}
}

// Manifest returns a copy of the content/contract manifest.
func (b *Bundle) Manifest() Manifest {
	m := b.manifest
	m.Files = append([]Entry(nil), m.Files...)
	m.Contracts.Capabilities = append([]string(nil), m.Contracts.Capabilities...)
	return m
}

// Files returns sorted copies of all artifacts, including manifest.json.
func (b *Bundle) Files() []File {
	out := make([]File, 0, len(b.files)+1)
	for _, file := range b.files {
		out = append(out, File{file.Path, append([]byte(nil), file.Data...)})
	}
	out = append(out, File{"manifest.json", append([]byte(nil), b.encoded...)})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// ReadFile returns a copy of one clean relative artifact path.
func (b *Bundle) ReadFile(path string) ([]byte, error) {
	if !validPath(path) {
		return nil, ErrPath
	}
	if path == "manifest.json" {
		return append([]byte(nil), b.encoded...), nil
	}
	for _, file := range b.files {
		if file.Path == path {
			return append([]byte(nil), file.Data...), nil
		}
	}
	return nil, fmt.Errorf("%w: %s", fs.ErrNotExist, path)
}

// WriteFile writes one explicitly named artifact to a caller-owned writer. It
// performs no file opens. A downstream writer may retain a prefix on I/O failure.
func (b *Bundle) WriteFile(ctx context.Context, w io.Writer, path string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	data, err := b.ReadFile(path)
	if err != nil {
		return err
	}
	if w == nil || nilWriter(w) {
		return fmt.Errorf("nil skill writer")
	}
	n, err := w.Write(data)
	if n < 0 || n > len(data) {
		return fmt.Errorf("invalid skill writer count")
	}
	if err != nil {
		return err
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	return ctx.Err()
}

func validName(name string) bool {
	return validPath(name) && !strings.Contains(name, "/")
}

func validPath(path string) bool {
	return fs.ValidPath(path) && path != "." && !strings.Contains(path, "\\")
}

func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func nilWriter(w io.Writer) bool {
	v := reflect.ValueOf(w)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}
