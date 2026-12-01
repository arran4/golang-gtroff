// Package skill supplies portable instructions for the optional Tengo backend.
package skill

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"

	"github.com/arran4/golang-gtroff/agentskill"
	"github.com/arran4/golang-gtroff/internal/cli"
)

const Name = "gtroff-script-repl"

//go:embed registry.json builtin
var bundled embed.FS

//go:generate go run github.com/arran4/golang-gtroff/agentskill/internal/gen -license ../../LICENSE -registry registry.json

// Load returns the deterministic bundle using the shared manifest contract.
func Load() (*agentskill.Bundle, error) {
	data, err := bundled.ReadFile("registry.json")
	if err != nil {
		return nil, err
	}
	var registry struct {
		Skills []agentskill.Metadata `json:"skills"`
	}
	if err := json.Unmarshal(data, &registry); err != nil {
		return nil, err
	}
	if len(registry.Skills) != 1 || registry.Skills[0].Name != Name {
		return nil, fmt.Errorf("invalid optional skill registry")
	}
	return agentskill.LoadFS(bundled, "builtin/"+Name, registry.Skills[0])
}

// Configure exposes the bundle only when both scripting capabilities are present.
// It supplies the same explicit, non-overwriting exporter as the core bundles.
func Configure(e cli.Environment) (cli.Environment, error) {
	if e.Script == nil || e.ScriptSession == nil {
		return e, fmt.Errorf("script skill requires the batch and session backends")
	}
	bundle, err := Load()
	if err != nil {
		return e, err
	}
	e.SkillBundles = append(e.SkillBundles, bundle)
	baseExport := e.ExportSkill
	if baseExport == nil {
		return e, nil
	}
	e.ExportSkill = func(ctx context.Context, name, parent string) (*agentskill.Receipt, error) {
		if name == Name {
			return agentskill.ExportBundle(ctx, bundle, parent)
		}
		return baseExport(ctx, name, parent)
	}
	return e, nil
}
