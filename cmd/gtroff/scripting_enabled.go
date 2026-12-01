//go:build !noscripting

package main

import (
	"context"

	"github.com/arran4/golang-gtroff/internal/cli"
	"github.com/arran4/golang-gtroff/script"
	scriptskill "github.com/arran4/golang-gtroff/script/skill"
	"github.com/arran4/golang-gtroff/scriptapi"
)

func configureProcessEnvironment(env cli.Environment) (cli.Environment, error) {
	env.Script = script.Run
	env.ScriptSession = func(ctx context.Context, r scriptapi.Request, o scriptapi.SessionOptions) (scriptapi.Session, error) {
		return script.NewSession(ctx, r, o)
	}
	return scriptskill.Configure(env)
}
