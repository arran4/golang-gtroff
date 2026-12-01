package groff_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	groff "github.com/arran4/golang-gtroff"
	"github.com/arran4/golang-gtroff/extract"
	"github.com/arran4/golang-gtroff/query"
	"github.com/arran4/golang-gtroff/source"
	"golang.org/x/tools/txtar"
)

type unknownMacroHandler struct{}

func (unknownMacroHandler) CanHandle(cmd, _ string) bool { return cmd == ".UNKNOWN_MACRO" }
func (unknownMacroHandler) Parse(_, args, _ string) (groff.Token, error) {
	return groff.TokenText(args), nil
}

func TestGoTutorialFixtures(t *testing.T) {
	t.Run("env-extract-with-includes", func(t *testing.T) {
		ar, err := txtar.ParseFile("testdata/tutorials/go-env-extract.txtar")
		if err != nil {
			t.Fatal(err)
		}
		files := fstest.MapFS{}
		var want string
		for _, f := range ar.Files {
			if f.Name == "expected.txt" {
				want = strings.TrimSpace(string(f.Data))
				continue
			}
			files[f.Name] = &fstest.MapFile{Data: f.Data}
		}
		set, err := source.Load(context.Background(), files, "tool.1", source.Options{})
		if err != nil {
			t.Fatal(err)
		}
		sel, err := query.ParseSelector(`section[name="ENVIRONMENT"] definition`)
		if err != nil {
			t.Fatal(err)
		}
		report, err := extract.Select(context.Background(), set, sel, extract.Options{})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, rec := range report.Records {
			got = append(got, fmt.Sprintf("%s|%s:%d|%s", rec.Term, rec.Source.Name, rec.Span.Start.Line, strings.TrimSpace(rec.Description)))
		}
		if strings.Join(got, "\n") != want {
			t.Fatalf("got:\n%s\nwant:\n%s", strings.Join(got, "\n"), want)
		}
	})

	t.Run("malformed-and-missing-include-strict", func(t *testing.T) {
		ar, err := txtar.ParseFile("testdata/tutorials/go-malformed-include.txtar")
		if err != nil {
			t.Fatal(err)
		}
		files := fstest.MapFS{}
		for _, f := range ar.Files {
			if strings.HasSuffix(f.Name, ".1") {
				files[f.Name] = &fstest.MapFile{Data: f.Data}
			}
		}
		if _, err := source.Load(context.Background(), files, "broken.1", source.Options{Strict: true}); !errors.Is(err, source.ErrStrict) {
			t.Fatalf("expected source.ErrStrict, got %v", err)
		}
		// Permissive load retains diagnostics with file/line provenance.
		set, err := source.Load(context.Background(), files, "broken.1", source.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if len(set.Diagnostics()) == 0 {
			t.Fatal("expected retained diagnostics for unknown macro and missing include")
		}
		// Custom handlers let callers interpret domain macros cleanly.
		reg := groff.NewRegistry()
		reg.RegisterCustom(unknownMacroHandler{})
		doc, err := groff.ParseDocument(strings.NewReader(".UNKNOWN_MACRO hello\n"), groff.WithRegistry(reg), groff.WithStrict(true))
		if err != nil || len(doc.Tokens) != 1 || doc.Tokens[0].Token.String() != "hello" {
			t.Fatalf("custom handler failed: tokens=%d err=%v", len(doc.Tokens), err)
		}
	})
}
