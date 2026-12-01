//go:build noscripting

package main

import "github.com/arran4/golang-roff/internal/cli"

func configureProcessEnvironment(env cli.Environment) (cli.Environment, error) {
	return env, nil
}
