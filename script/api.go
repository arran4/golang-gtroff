package script

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/arran4/golang-gtroff/edit"
	"github.com/arran4/golang-gtroff/extract"
	"github.com/arran4/golang-gtroff/man"
	"github.com/arran4/golang-gtroff/query"
	"github.com/d5/tengo/v2"
)

type editOptions struct {
	rewrite     bool
	restrict    edit.Restriction
	hasRestrict bool
}

func parseEditOptions(v tengo.Object) (editOptions, error) {
	fields, err := objectFields(v)
	if err != nil {
		return editOptions{}, err
	}
	var out editOptions
	for _, key := range sortedFields(fields) {
		val := fields[key]
		switch key {
		case "rewrite":
			out.rewrite, err = boolArgument(val)
			if err != nil {
				return editOptions{}, err
			}
		case "all":
			b, err := boolArgument(val)
			if err != nil {
				return editOptions{}, err
			}
			out.restrict.All = b
			out.hasRestrict = true
		case "nth", "from", "to", "firstN":
			n, ok := val.(*tengo.Int)
			if !ok || n.Value < 1 || uint64(n.Value) > uint64(^uint(0)>>1) {
				return editOptions{}, fmt.Errorf("%w: restriction indices must be positive integers", ErrOptions)
			}
			switch key {
			case "nth":
				out.restrict.Nth = int(n.Value)
			case "from":
				out.restrict.From = int(n.Value)
			case "to":
				out.restrict.To = int(n.Value)
			case "firstN":
				out.restrict.FirstN = int(n.Value)
			}
			out.hasRestrict = true
		case "restrict":
			out.restrict, err = restriction(val)
			if err != nil {
				return editOptions{}, err
			}
			out.hasRestrict = true
		default:
			return editOptions{}, fmt.Errorf("%w: unknown edit option %q", ErrOptions, key)
		}
	}
	return out, nil
}

func normalizeRoffFragment(s string) string {
	// Trim a single leading newline commonly written inside multi-line raw string literals.
	if strings.HasPrefix(s, "\r\n") {
		s = s[2:]
	} else if strings.HasPrefix(s, "\n") {
		s = s[1:]
	}
	return s
}

func (r *runtime) applyCommand(cmd edit.Command) (tengo.Object, error) {
	if cmd.Restrict == (edit.Restriction{}) {
		matches, err := r.working.Query(r.ctx, cmd.Select, query.Options{View: cmd.View})
		if err != nil {
			return nil, err
		}
		if len(matches.Matches) != 1 {
			return nil, fmt.Errorf("%w: expected one target, got %d; select a unique element or use an explicit collection restriction", edit.ErrSelection, len(matches.Matches))
		}
	}
	return r.applyPlanCommand(cmd)
}

func (r *runtime) applyPlanCommand(cmd edit.Command) (tengo.Object, error) {
	plan, err := r.working.Plan(r.ctx, cmd)
	if err != nil {
		return nil, err
	}
	r.diagnostics = append(r.diagnostics, plan.Diagnostics()...)
	if err := r.working.Apply(plan); err != nil {
		return nil, err
	}
	if len(plan.Patches()) > 0 {
		switch cmd.Operation {
		case edit.Delete, edit.ReplaceSource, edit.FindReplaceSource:
			// Semantic names alone cannot prove identity after removal or raw
			// replacement: a same-named element may be a different object.
			r.handleEpoch++
		}
	}
	return &tengo.Int{Value: int64(len(plan.Patches()))}, nil
}

func (r *runtime) docTitle(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, tengo.ErrWrongNumArguments
	}
	m, err := r.currentMetadata()
	if err != nil {
		return nil, err
	}
	return &tengo.String{Value: m.Title}, nil
}

func (r *runtime) docMetadata(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, tengo.ErrWrongNumArguments
	}
	m, err := r.currentMetadata()
	if err != nil {
		return nil, err
	}
	return &tengo.ImmutableMap{Value: map[string]tengo.Object{
		"title":   &tengo.String{Value: m.Title},
		"section": &tengo.String{Value: m.Section},
		"date":    &tengo.String{Value: m.Date},
		"source":  &tengo.String{Value: m.Source},
		"manual":  &tengo.String{Value: m.Manual},
	}}, nil
}

func (r *runtime) currentMetadata() (man.Metadata, error) {
	f := r.working.Sources().File(1)
	if f == nil || f.AST() == nil {
		return man.Metadata{}, ErrDocument
	}
	model, err := man.Build(f.AST(), man.Options{})
	if err != nil {
		return man.Metadata{}, err
	}
	return model.Metadata, nil
}

func (r *runtime) docText(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, tengo.ErrWrongNumArguments
	}
	sel := edit.Root()
	if len(args) == 1 {
		name, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel = query.Select(query.Source).Where(query.SourceName, query.Equal, name)
	}
	report, err := extract.Select(r.ctx, r.working.Sources(), sel, extract.Options{})
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := report.Write(r.ctx, &out, extract.Text, extract.WriteOptions{MaxBytes: r.o.MaxOutputBytes}); err != nil {
		return nil, err
	}
	return &tengo.String{Value: out.String()}, nil
}

func (r *runtime) docSections(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, tengo.ErrWrongNumArguments
	}
	res, err := r.working.Query(r.ctx, query.Select(query.Section), query.Options{})
	if err != nil {
		return nil, err
	}
	out := make([]tengo.Object, 0, len(res.Matches))
	for _, m := range res.Matches {
		out = append(out, r.makeElement(m, "", query.Semantic))
	}
	return &tengo.ImmutableArray{Value: out}, nil
}

func (r *runtime) docSection(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, tengo.ErrWrongNumArguments
	}
	heading, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	sel := query.Select(query.Section).Where(query.Name, query.Equal, heading)
	res, err := r.working.Query(r.ctx, sel, query.Options{})
	if err != nil {
		return nil, err
	}
	if len(res.Matches) != 1 {
		return nil, fmt.Errorf("%w: expected 1 section %q, got %d", edit.ErrSelection, heading, len(res.Matches))
	}
	return r.makeElement(res.Matches[0], "", query.Semantic), nil
}

func (r *runtime) docHasSection(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, tengo.ErrWrongNumArguments
	}
	heading, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	res, err := r.working.Query(r.ctx, query.Select(query.Section).Where(query.Name, query.Equal, heading), query.Options{})
	if err != nil {
		return nil, err
	}
	if len(res.Matches) > 0 {
		return tengo.TrueValue, nil
	}
	return tengo.FalseValue, nil
}

func (r *runtime) docDefinitions(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, tengo.ErrWrongNumArguments
	}
	section := ""
	sel := query.Select(query.Definition)
	if len(args) == 1 {
		var err error
		section, err = stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel = query.Select(query.Section).Where(query.Name, query.Equal, section).Descendant(sel)
	}
	res, err := r.working.Query(r.ctx, sel, query.Options{})
	if err != nil {
		return nil, err
	}
	out := make([]tengo.Object, 0, len(res.Matches))
	for _, m := range res.Matches {
		out = append(out, r.makeElement(m, section, query.Semantic))
	}
	return &tengo.ImmutableArray{Value: out}, nil
}

func (r *runtime) docDefinition(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	var section, term string
	var err error
	if len(args) == 1 {
		term, err = stringArgument(args[0])
	} else {
		section, err = stringArgument(args[0])
		if err == nil {
			term, err = stringArgument(args[1])
		}
	}
	if err != nil {
		return nil, err
	}
	sel := query.Select(query.Definition).Where(query.TermText, query.Equal, term)
	if section != "" {
		sel = query.Select(query.Section).Where(query.Name, query.Equal, section).Descendant(sel)
	}
	res, err := r.working.Query(r.ctx, sel, query.Options{})
	if err != nil {
		return nil, err
	}
	if len(res.Matches) != 1 {
		return nil, fmt.Errorf("%w: expected 1 definition %q, got %d", edit.ErrSelection, term, len(res.Matches))
	}
	return r.makeElement(res.Matches[0], section, query.Semantic), nil
}

func (r *runtime) docHasDefinition(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	var section, term string
	var err error
	if len(args) == 1 {
		term, err = stringArgument(args[0])
	} else {
		section, err = stringArgument(args[0])
		if err == nil {
			term, err = stringArgument(args[1])
		}
	}
	if err != nil {
		return nil, err
	}
	sel := query.Select(query.Definition).Where(query.TermText, query.Equal, term)
	if section != "" {
		sel = query.Select(query.Section).Where(query.Name, query.Equal, section).Descendant(sel)
	}
	res, err := r.working.Query(r.ctx, sel, query.Options{})
	if err != nil {
		return nil, err
	}
	if len(res.Matches) > 0 {
		return tengo.TrueValue, nil
	}
	return tengo.FalseValue, nil
}

func (r *runtime) docParagraphs(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) > 1 {
		return nil, tengo.ErrWrongNumArguments
	}
	section := ""
	sel := query.Select(query.Paragraph)
	if len(args) == 1 {
		var err error
		section, err = stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel = query.Select(query.Section).Where(query.Name, query.Equal, section).Descendant(sel)
	}
	res, err := r.working.Query(r.ctx, sel, query.Options{})
	if err != nil {
		return nil, err
	}
	out := make([]tengo.Object, 0, len(res.Matches))
	for _, m := range res.Matches {
		out = append(out, r.makeElement(m, section, query.Semantic))
	}
	return &tengo.ImmutableArray{Value: out}, nil
}

func (r *runtime) docSelect(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	text, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	sel, err := query.ParseSelector(text)
	if err != nil {
		return nil, err
	}
	var opts query.Options
	if len(args) == 2 {
		v, err := stringArgument(args[1])
		if err != nil {
			return nil, err
		}
		opts.View = query.View(v)
	}
	res, err := r.working.Query(r.ctx, sel, opts)
	if err != nil {
		return nil, err
	}
	out := make([]tengo.Object, 0, len(res.Matches))
	for _, m := range res.Matches {
		out = append(out, r.makeElement(m, "", opts.View))
	}
	return &tengo.ImmutableArray{Value: out}, nil
}

func (r *runtime) docSelectOne(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	text, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	sel, err := query.ParseSelector(text)
	if err != nil {
		return nil, err
	}
	var opts query.Options
	if len(args) == 2 {
		v, err := stringArgument(args[1])
		if err != nil {
			return nil, err
		}
		opts.View = query.View(v)
	}
	res, err := r.working.Query(r.ctx, sel, opts)
	if err != nil {
		return nil, err
	}
	if len(res.Matches) != 1 {
		return nil, fmt.Errorf("%w: selector %q matched %d elements (expected 1)", edit.ErrSelection, text, len(res.Matches))
	}
	return r.makeElement(res.Matches[0], "", opts.View), nil
}

func (r *runtime) docAddSection(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	heading, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	text := ""
	if len(args) == 2 {
		text, err = stringArgument(args[1])
		if err != nil {
			return nil, err
		}
	}
	if _, err := r.applyCommand(edit.Command{
		Select:    edit.Root(),
		Operation: edit.AppendSection,
		Heading:   heading,
		Text:      text,
	}); err != nil {
		return nil, err
	}
	res, err := r.working.Query(r.ctx, query.Select(query.Section).Where(query.Name, query.Equal, heading), query.Options{})
	if err == nil && len(res.Matches) > 0 {
		return r.makeElement(res.Matches[len(res.Matches)-1], "", query.Semantic), nil
	}
	return tengo.UndefinedValue, nil
}

func (r *runtime) docAddParagraph(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	sel := edit.Root()
	var text string
	var err error
	if len(args) == 1 {
		text, err = stringArgument(args[0])
	} else {
		var heading string
		heading, err = stringArgument(args[0])
		if err == nil {
			text, err = stringArgument(args[1])
		}
		sel = query.Select(query.Section).Where(query.Name, query.Equal, heading)
	}
	if err != nil {
		return nil, err
	}
	return r.applyCommand(edit.Command{Select: sel, Operation: edit.AppendParagraph, Text: text})
}

func (r *runtime) docAddDefinition(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 3 {
		return nil, tengo.ErrWrongNumArguments
	}
	section, err := stringArgument(args[0])
	if err != nil {
		return nil, err
	}
	term, err := stringArgument(args[1])
	if err != nil {
		return nil, err
	}
	desc, err := stringArgument(args[2])
	if err != nil {
		return nil, err
	}
	secSel := query.Select(query.Section).Where(query.Name, query.Equal, section)
	if _, err := r.applyCommand(edit.Command{
		Select:    secSel,
		Operation: edit.AppendDefinition,
		Term:      term,
		Text:      desc,
	}); err != nil {
		return nil, err
	}
	defSel := secSel.Descendant(query.Select(query.Definition).Where(query.TermText, query.Equal, term))
	res, err := r.working.Query(r.ctx, defSel, query.Options{})
	if err == nil && len(res.Matches) > 0 {
		return r.makeElement(res.Matches[len(res.Matches)-1], section, query.Semantic), nil
	}
	return tengo.UndefinedValue, nil
}

func (r *runtime) docSetDescription(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 2 || len(args) > 4 {
		return nil, tengo.ErrWrongNumArguments
	}
	var section, term, text string
	var opts editOptions
	var err error
	// Supported signatures:
	// - set_description(term, text [, opts])
	// - set_description(section, term, text [, opts])
	if len(args) == 2 {
		term, err = stringArgument(args[0])
		if err == nil {
			text, err = stringArgument(args[1])
		}
	} else if len(args) == 3 {
		if _, isMap := args[2].(*tengo.Map); isMap {
			term, err = stringArgument(args[0])
			if err == nil {
				text, err = stringArgument(args[1])
			}
			if err == nil {
				opts, err = parseEditOptions(args[2])
			}
		} else if _, isIMap := args[2].(*tengo.ImmutableMap); isIMap {
			term, err = stringArgument(args[0])
			if err == nil {
				text, err = stringArgument(args[1])
			}
			if err == nil {
				opts, err = parseEditOptions(args[2])
			}
		} else {
			section, err = stringArgument(args[0])
			if err == nil {
				term, err = stringArgument(args[1])
			}
			if err == nil {
				text, err = stringArgument(args[2])
			}
		}
	} else {
		section, err = stringArgument(args[0])
		if err == nil {
			term, err = stringArgument(args[1])
		}
		if err == nil {
			text, err = stringArgument(args[2])
		}
		if err == nil {
			opts, err = parseEditOptions(args[3])
		}
	}
	if err != nil {
		return nil, err
	}
	sel := query.Select(query.Definition).Where(query.TermText, query.Equal, term)
	if section != "" {
		sel = query.Select(query.Section).Where(query.Name, query.Equal, section).Descendant(sel)
	}
	return r.applyCommand(edit.Command{
		Select:    sel,
		View:      query.Semantic,
		Restrict:  opts.restrict,
		Operation: edit.ReplaceDescription,
		Text:      text,
		Rewrite:   opts.rewrite,
	})
}

func (r *runtime) docRemove(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	sel, err := selectorOrElement(args[0])
	if err != nil {
		return nil, err
	}
	var opts editOptions
	if len(args) == 2 {
		opts, err = parseEditOptions(args[1])
		if err != nil {
			return nil, err
		}
	}
	return r.applyCommand(edit.Command{Select: sel, Restrict: opts.restrict, Operation: edit.Delete})
}

func (r *runtime) docMove(op edit.Operation) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		if err := r.requireDocument(); err != nil {
			return nil, err
		}
		if len(args) != 2 {
			return nil, tengo.ErrWrongNumArguments
		}
		sel, err := selectorOrElement(args[0])
		if err != nil {
			return nil, err
		}
		dest, err := selectorOrElement(args[1])
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, Operation: op, Destination: dest})
	}
}

func (r *runtime) docAppendRoff(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 1 && len(args) != 2 {
		return nil, tengo.ErrWrongNumArguments
	}
	sel := edit.Root()
	var roff string
	var err error
	if len(args) == 1 {
		roff, err = stringArgument(args[0])
	} else {
		var heading string
		heading, err = stringArgument(args[0])
		if err == nil {
			roff, err = stringArgument(args[1])
		}
		sel = query.Select(query.Section).Where(query.Name, query.Equal, heading)
	}
	if err != nil {
		return nil, err
	}
	return r.applyCommand(edit.Command{Select: sel, Operation: edit.AppendRoff, Text: normalizeRoffFragment(roff)})
}

func (r *runtime) docInsertRoff(op edit.Operation) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		if err := r.requireDocument(); err != nil {
			return nil, err
		}
		if len(args) != 2 {
			return nil, tengo.ErrWrongNumArguments
		}
		sel, err := selectorOrElement(args[0])
		if err != nil {
			return nil, err
		}
		roff, err := stringArgument(args[1])
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, Operation: op, Text: normalizeRoffFragment(roff)})
	}
}

func (r *runtime) docFindReplaceRoff(args ...tengo.Object) (tengo.Object, error) {
	if !r.o.AllowEdits {
		return nil, ErrDenied
	}
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) < 3 || len(args) > 4 {
		return nil, tengo.ErrWrongNumArguments
	}
	sel, err := selectorOrElement(args[0])
	if err != nil {
		return nil, err
	}
	find, err := stringArgument(args[1])
	if err != nil {
		return nil, err
	}
	replace, err := stringArgument(args[2])
	if err != nil {
		return nil, err
	}
	var opts editOptions
	if len(args) == 4 {
		opts, err = parseEditOptions(args[3])
		if err != nil {
			return nil, err
		}
	}
	return r.applyCommand(edit.Command{
		Select:    sel,
		Restrict:  opts.restrict,
		Operation: edit.FindReplaceSource,
		Find:      find,
		Text:      replace,
	})
}

func (r *runtime) docPrint(newline bool) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		text, err := formatPrintArgs(args, newline, r.o.MaxOutputBytes-len(r.output))
		if err != nil {
			return nil, err
		}
		r.output = append(r.output, text...)
		return tengo.UndefinedValue, nil
	}
}

func (r *runtime) docChanges(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, tengo.ErrWrongNumArguments
	}
	return &tengo.Int{Value: int64(len(r.working.Changes()))}, nil
}

func (r *runtime) docChangedFiles(args ...tengo.Object) (tengo.Object, error) {
	if err := r.requireDocument(); err != nil {
		return nil, err
	}
	if len(args) != 0 {
		return nil, tengo.ErrWrongNumArguments
	}
	changes := r.working.Changes()
	out := make([]tengo.Object, 0, len(changes))
	for _, ch := range changes {
		out = append(out, &tengo.String{Value: ch.Source})
	}
	return &tengo.ImmutableArray{Value: out}, nil
}
