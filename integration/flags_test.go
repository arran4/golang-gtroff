//go:build integration && !js

package integration

import "flag"

// Only the executable suite knows these paths. The shell supplies the exact
// files; tests neither discover nor build them.
var (
	gtroffBinary      = flag.String("gtroff", "", "absolute path to the built gtroff")
	noscriptingBinary = flag.String("noscripting", "", "absolute path to the built -tags noscripting CLI")
	viewerBinary      = flag.String("viewer", "", "absolute path to the built desktop viewer")
	generatorBinary   = flag.String("generator", "", "absolute path to the built generator")
)
