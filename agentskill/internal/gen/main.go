// Command gen copies the repository's existing license verbatim into every
// registered portable skill bundle. It does not choose or change licensing terms.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/arran4/golang-gtroff/internal/atomicfile"
)

type registry struct {
	Skills []struct {
		Name string `json:"name"`
	} `json:"skills"`
}

func main() {
	licensePath := flag.String("license", "../LICENSE", "source license path")
	registryPath := flag.String("registry", "builtin/registry.json", "bundle registry path")
	bundlesPath := flag.String("bundles", "builtin", "registered bundle directory")
	flag.Parse()
	data, err := os.ReadFile(*licensePath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	regData, err := os.ReadFile(*registryPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var reg registry
	if err := json.Unmarshal(regData, &reg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var writes []atomicfile.File
	for _, skill := range reg.Skills {
		if skill.Name == "" {
			continue
		}
		target := filepath.Join(*bundlesPath, skill.Name, "LICENSE")
		old, err := os.ReadFile(target)
		if err == nil && bytes.Equal(old, data) {
			continue
		}
		writes = append(writes, atomicfile.File{Path: target, Data: data})
	}
	if len(writes) == 0 {
		return
	}
	if err = atomicfile.WriteGenerated(writes); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
