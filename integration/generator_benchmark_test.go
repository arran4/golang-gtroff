//go:build integration && !js

package integration

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"testing"
)

// BenchmarkGeneratorCheck measures the compiled generator's complete read-only
// CLI pipeline, including process startup, normalize/render/gofmt and disk reads.
// The executable is prepared externally. B/op and allocs/op describe the parent
// command scaffolding, NOT allocations in the generator child. In-process
// generator-argument grammar allocations are measured separately.
func BenchmarkGeneratorCheck(b *testing.B) {
	binary := *generatorBinary
	if binary == "" {
		b.Fatal("provide -generator with the prebuilt executable")
	}
	generatorEnv := append(os.Environ(), "GOMAXPROCS="+strconv.Itoa(runtime.GOMAXPROCS(0)))
	check := func() ([]byte, error) {
		command := exec.CommandContext(b.Context(), binary, "-check")
		command.Dir = ".."
		command.Env = generatorEnv
		return command.CombinedOutput()
	}
	// Check once before timing so setup/drift failures cannot masquerade as data.
	if output, e := check(); e != nil {
		b.Fatalf("generator fixture: %v\n%s", e, output)
	}
	b.ReportAllocs()
	for b.Loop() {
		if output, e := check(); e != nil {
			b.Fatalf("generator check: %v\n%s", e, output)
		}
	}
}
