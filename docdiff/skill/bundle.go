// Package skill provides the portable goroff-diff agent recipe bundle.
package skill

import "github.com/arran4/golang-roff/agentskill"

const Name = "goroff-diff"
const Version = "1.2.0"

type Bundle = agentskill.Bundle

// Load uses the shared registry, manifest and export contracts.
func Load() (*Bundle, error) { return agentskill.Lookup(Name) }
