//go:build noscripting

package main

import "github.com/arran4/golang-gtroff/internal/cli"

func configureProcessEnvironment(env cli.Environment) (cli.Environment, error) {
	return env, nil
}
