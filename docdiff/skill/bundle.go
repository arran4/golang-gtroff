// Package skill provides the portable gtroff-diff agent recipe bundle.
package skill

import "github.com/arran4/golang-gtroff/agentskill"

const Name = "gtroff-diff"
const Version = "1.1.0"

type Bundle = agentskill.Bundle

// Load uses the shared registry, manifest and export contracts.
func Load() (*Bundle, error) { return agentskill.Lookup(Name) }
