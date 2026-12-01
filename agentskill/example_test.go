package agentskill_test

import (
	"context"
	"fmt"
	"os"

	"github.com/arran4/golang-roff/agentskill"
)

func ExampleLookup() {
	bundle, err := agentskill.Lookup("goroff-query-extract")
	if err != nil {
		panic(err)
	}
	info := bundle.Info()
	fmt.Println(info.Name, info.Version)
	manifest := bundle.Manifest()
	fmt.Println(manifest.Entrypoint, manifest.Contracts.QuerySchema, manifest.Contracts.ExtractSchema)
	// Output:
	// goroff-query-extract 1.2.0
	// SKILL.md 1 1
}
func ExampleExport() {
	parent, err := os.MkdirTemp("", "goroff-skills-example-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(parent)
	receipt, err := agentskill.Export(context.Background(), "goroff-query-extract", parent)
	if err != nil {
		panic(err)
	}
	fmt.Println(receipt.Info.Name, receipt.Info.Version, len(receipt.Files))
	// The caller explicitly chose this temporary parent; no agent config was used.
	// Output: goroff-query-extract 1.2.0 4
}
