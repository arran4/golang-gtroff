package script

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/arran4/golang-gtroff/edit"
	"github.com/arran4/golang-gtroff/extract"
	"github.com/arran4/golang-gtroff/query"
	"github.com/d5/tengo/v2"
)

type elementHandle struct {
	version       uint64
	epoch         uint64
	kind          string
	view          query.View
	sourceName    string
	index         int
	name          string
	term          string
	parentSection string
	text          string
	raw           []byte
	line          int
	column        int
	offset        int
	end           int
}

func physicalMatchSelector(m query.Match) query.Selector {
	return query.Select(m.Kind).
		Where(query.SourceID, query.Equal, strconv.FormatUint(uint64(m.Source.ID), 10)).
		Where(query.StartOffset, query.Equal, strconv.Itoa(m.Span.Start.Offset)).
		Where(query.EndOffset, query.Equal, strconv.Itoa(m.Span.End.Offset))
}

func (r *runtime) makeElement(m query.Match, parentSection string, view query.View) *tengo.ImmutableMap {
	h := elementHandle{
		version:       r.working.Version(),
		epoch:         r.handleEpoch,
		kind:          string(m.Kind),
		view:          view,
		sourceName:    m.Source.Name,
		index:         m.Index,
		name:          m.Name,
		term:          m.Term,
		parentSection: parentSection,
		text:          m.Text,
		raw:           append([]byte(nil), []byte(m.Raw)...),
		line:          m.Span.Start.Line,
		column:        m.Span.Start.Column,
		offset:        m.Span.Start.Offset,
		end:           m.Span.End.Offset,
	}
	fields := map[string]tengo.Object{
		"kind":               &tengo.String{Value: h.kind},
		"name":               &tengo.String{Value: h.name},
		"term":               &tengo.String{Value: h.term},
		"source":             &tengo.String{Value: h.sourceName},
		"line":               &tengo.Int{Value: int64(h.line)},
		"column":             &tengo.Int{Value: int64(h.column)},
		"offset":             &tengo.Int{Value: int64(h.offset)},
		"end":                &tengo.Int{Value: int64(h.end)},
		"raw":                &tengo.Bytes{Value: append([]byte(nil), h.raw...)},
		"text":               r.function("element.text", h.textMethod(r)),
		"data":               r.function("element.data", h.dataMethod()),
		"remove":             r.function("element.remove", h.removeMethod(r)),
		"insert_roff_before": r.function("element.insert_roff_before", h.insertRoffMethod(r, edit.InsertBefore)),
		"insert_roff_after":  r.function("element.insert_roff_after", h.insertRoffMethod(r, edit.InsertAfter)),
		"replace_roff":       r.function("element.replace_roff", h.replaceRoffMethod(r)),
		"move_before":        r.function("element.move_before", h.moveMethod(r, edit.MoveBefore)),
		"move_after":         r.function("element.move_after", h.moveMethod(r, edit.MoveAfter)),
	}
	// The resolver captures the real handle, rather than trusting public snapshot
	// fields supplied back by a program. It is also retained by native map copies.
	fields["__gtroff_target"] = &tengo.UserFunction{Name: "element target", Value: func(args ...tengo.Object) (tengo.Object, error) {
		_, _, target, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		selector := fmt.Sprintf("%s[source-id=%d][offset=%d][end-offset=%d]", target.Kind, target.Source.ID, target.Span.Start.Offset, target.Span.End.Offset)
		return &tengo.String{Value: selector}, nil
	}}
	if h.kind == string(query.Section) || h.kind == string(query.Subsection) {
		fields["definitions"] = r.function("section.definitions", h.sectionDefinitionsMethod(r))
		fields["definition"] = r.function("section.definition", h.sectionDefinitionMethod(r))
		fields["paragraphs"] = r.function("section.paragraphs", h.sectionParagraphsMethod(r))
		fields["add_paragraph"] = r.function("section.add_paragraph", h.sectionAddParagraphMethod(r))
		fields["add_definition"] = r.function("section.add_definition", h.sectionAddDefinitionMethod(r))
		fields["append_roff"] = r.function("section.append_roff", h.sectionAppendRoffMethod(r))
	}
	if h.kind == string(query.Definition) {
		fields["description"] = r.function("definition.description", h.definitionDescriptionMethod(r))
		fields["set_description"] = r.function("definition.set_description", h.definitionSetDescriptionMethod(r))
	}
	return &tengo.ImmutableMap{Value: fields}
}

func (h elementHandle) selectorForTarget() (query.Selector, bool) {
	switch h.kind {
	case string(query.Section):
		if h.name != "" {
			return query.Select(query.Section).Where(query.Name, query.Equal, h.name), true
		}
	case string(query.Definition):
		if h.term != "" {
			defSel := query.Select(query.Definition).Where(query.TermText, query.Equal, h.term)
			if h.parentSection != "" {
				return query.Select(query.Section).Where(query.Name, query.Equal, h.parentSection).Descendant(defSel), true
			}
			return defSel, true
		}
	}
	return query.Select(query.Kind(h.kind)), false
}

func (h elementHandle) resolveTarget(r *runtime) (query.Selector, edit.Restriction, query.Match, error) {
	if err := r.requireDocument(); err != nil {
		return query.Selector{}, edit.Restriction{}, query.Match{}, err
	}
	if h.epoch != r.handleEpoch {
		return query.Selector{}, edit.Restriction{}, query.Match{}, fmt.Errorf("%w: destructive edit invalidated element handle; reselect", edit.ErrStale)
	}
	sel, stableIdentity := h.selectorForTarget()
	if !stableIdentity {
		if r.working.Version() != h.version {
			return query.Selector{}, edit.Restriction{}, query.Match{}, fmt.Errorf("%w: element handle invalidated by prior edit; reselect", edit.ErrStale)
		}
		res, err := r.working.Query(r.ctx, sel, query.Options{View: h.view})
		if err != nil {
			return query.Selector{}, edit.Restriction{}, query.Match{}, err
		}
		for i, m := range res.Matches {
			if m.Source.Name == h.sourceName && m.Span.Start.Offset == h.offset && m.Span.End.Offset == h.end {
				return sel, edit.Restriction{Nth: i + 1}, m, nil
			}
		}
		return query.Selector{}, edit.Restriction{}, query.Match{}, edit.ErrStale
	}
	res, err := r.working.Query(r.ctx, sel, query.Options{View: h.view})
	if err != nil {
		return query.Selector{}, edit.Restriction{}, query.Match{}, err
	}
	if len(res.Matches) == 0 {
		return query.Selector{}, edit.Restriction{}, query.Match{}, fmt.Errorf("%w: target %s no longer exists", edit.ErrSelection, h.kind)
	}
	if len(res.Matches) == 1 {
		return sel, edit.Restriction{}, res.Matches[0], nil
	}
	if r.working.Version() != h.version {
		return query.Selector{}, edit.Restriction{}, query.Match{}, fmt.Errorf("%w: multiple %s matches after prior edit; reselect", edit.ErrStale, h.kind)
	}
	for i, m := range res.Matches {
		if m.Source.Name == h.sourceName && m.Span.Start.Offset == h.offset && m.Span.End.Offset == h.end {
			return sel, edit.Restriction{Nth: i + 1}, m, nil
		}
	}
	return query.Selector{}, edit.Restriction{}, query.Match{}, edit.ErrStale
}

func (h elementHandle) dataMethod() tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		return &tengo.ImmutableMap{Value: map[string]tengo.Object{
			"kind":   &tengo.String{Value: h.kind},
			"name":   &tengo.String{Value: h.name},
			"term":   &tengo.String{Value: h.term},
			"text":   &tengo.String{Value: h.text},
			"source": &tengo.String{Value: h.sourceName},
			"line":   &tengo.Int{Value: int64(h.line)},
			"column": &tengo.Int{Value: int64(h.column)},
			"offset": &tengo.Int{Value: int64(h.offset)},
			"end":    &tengo.Int{Value: int64(h.end)},
		}}, nil
	}
}

func (h elementHandle) textMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		_, _, m, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return &tengo.String{Value: m.Text}, nil
	}
}

func (h elementHandle) removeMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: edit.Delete})
	}
}

func (h elementHandle) insertRoffMethod(r *runtime, op edit.Operation) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		roff, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: op, Text: normalizeRoffFragment(roff)})
	}
}

func (h elementHandle) replaceRoffMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		roff, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: edit.ReplaceSource, Text: normalizeRoffFragment(roff)})
	}
}

func (h elementHandle) moveMethod(r *runtime, op edit.Operation) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		destSel, err := selectorOrElement(args[0])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: op, Destination: destSel})
	}
}

func (h elementHandle) sectionDefinitionsMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		_, _, section, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		res, err := r.working.Query(r.ctx, physicalMatchSelector(section).Descendant(query.Select(query.Definition)), query.Options{})
		if err != nil {
			return nil, err
		}
		out := make([]tengo.Object, 0, len(res.Matches))
		for _, m := range res.Matches {
			out = append(out, r.makeElement(m, h.name, query.Semantic))
		}
		return &tengo.ImmutableArray{Value: out}, nil
	}
}

func (h elementHandle) sectionDefinitionMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		term, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		_, _, section, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		res, err := r.working.Query(r.ctx, physicalMatchSelector(section).Descendant(query.Select(query.Definition).Where(query.TermText, query.Equal, term)), query.Options{})
		if err != nil {
			return nil, err
		}
		if len(res.Matches) != 1 {
			return nil, fmt.Errorf("%w: expected 1 definition %q in section %q, got %d", edit.ErrSelection, term, h.name, len(res.Matches))
		}
		return r.makeElement(res.Matches[0], h.name, query.Semantic), nil
	}
}

func (h elementHandle) sectionParagraphsMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		_, _, section, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		res, err := r.working.Query(r.ctx, physicalMatchSelector(section).Descendant(query.Select(query.Paragraph)), query.Options{})
		if err != nil {
			return nil, err
		}
		out := make([]tengo.Object, 0, len(res.Matches))
		for _, m := range res.Matches {
			out = append(out, r.makeElement(m, h.name, query.Semantic))
		}
		return &tengo.ImmutableArray{Value: out}, nil
	}
}

func (h elementHandle) sectionAddParagraphMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		text, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: edit.AppendParagraph, Text: text})
	}
}

func (h elementHandle) sectionAddDefinitionMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 2 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		term, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		desc, err := stringArgument(args[1])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		if rest.Nth != 0 {
			return nil, fmt.Errorf("%w: adding a definition requires a uniquely named section", edit.ErrSelection)
		}
		if _, err := r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: edit.AppendDefinition, Term: term, Text: desc}); err != nil {
			return nil, err
		}
		defSel := sel.Descendant(query.Select(query.Definition).Where(query.TermText, query.Equal, term))
		res, err := r.working.Query(r.ctx, defSel, query.Options{})
		if err == nil && len(res.Matches) > 0 {
			return r.makeElement(res.Matches[len(res.Matches)-1], h.name, query.Semantic), nil
		}
		return tengo.UndefinedValue, nil
	}
}

func (h elementHandle) sectionAppendRoffMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 1 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		roff, err := stringArgument(args[0])
		if err != nil {
			return nil, err
		}
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		return r.applyCommand(edit.Command{Select: sel, View: h.view, Restrict: rest, Operation: edit.AppendRoff, Text: normalizeRoffFragment(roff)})
	}
}

func (h elementHandle) definitionDescriptionMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) != 0 {
			return nil, tengo.ErrWrongNumArguments
		}
		sel, _, m, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		report, err := extract.Select(r.ctx, r.working.Sources(), sel, extract.Options{Strict: r.o.Edit.Strict})
		if err != nil {
			return nil, err
		}
		for _, rec := range report.Records {
			if rec.Source.Name == m.Source.Name && rec.Span.Start.Offset == m.Span.Start.Offset {
				return &tengo.String{Value: strings.TrimRight(rec.Description, "\r\n")}, nil
			}
		}
		if len(report.Records) == 1 {
			return &tengo.String{Value: strings.TrimRight(report.Records[0].Description, "\r\n")}, nil
		}
		return &tengo.String{Value: strings.TrimRight(m.Text, "\r\n")}, nil
	}
}

func (h elementHandle) definitionSetDescriptionMethod(r *runtime) tengo.CallableFunc {
	return func(args ...tengo.Object) (tengo.Object, error) {
		if len(args) < 1 || len(args) > 2 {
			return nil, tengo.ErrWrongNumArguments
		}
		if !r.o.AllowEdits {
			return nil, ErrDenied
		}
		text, err := stringArgument(args[0])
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
		sel, rest, _, err := h.resolveTarget(r)
		if err != nil {
			return nil, err
		}
		if opts.hasRestrict {
			rest = opts.restrict
		}
		return r.applyCommand(edit.Command{
			Select:    sel,
			View:      query.Semantic,
			Restrict:  rest,
			Operation: edit.ReplaceDescription,
			Text:      text,
			Rewrite:   opts.rewrite,
		})
	}
}

func selectorOrElement(v tengo.Object) (query.Selector, error) {
	if s, ok := v.(*tengo.String); ok {
		return query.ParseSelector(s.Value)
	}
	if fields, ok := elementMapFields(v); ok {
		if resolver, ok := fields["__gtroff_target"].(*tengo.UserFunction); ok {
			target, err := resolver.Value()
			if err != nil {
				return query.Selector{}, err
			}
			return query.ParseSelector(target.(*tengo.String).Value)
		}
	}
	return query.Selector{}, fmt.Errorf("%w: expected selector string or element handle", ErrOptions)
}
