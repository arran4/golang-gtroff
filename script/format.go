package script

import (
	"bytes"
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/arran4/golang-gtroff/edit"
	"github.com/d5/tengo/v2"
)

// formatReadableString formats text for human readers without outer quotes or
// escaping normal newlines/tabs/quotes; only control bytes, CR, and invalid
// UTF-8 bytes are escaped unambiguously.
func formatReadableString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, `\x%02x`, s[i])
			i++
			continue
		}
		switch {
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r == '\r':
			b.WriteString(`\r`)
		case r < 32 || r == 127 || (unicode.IsControl(r) && !unicode.IsSpace(r)):
			if r < 256 {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				fmt.Fprintf(&b, `\u%04x`, r)
			}
		default:
			b.WriteRune(r)
		}
		i += size
	}
	return b.String()
}

func formatBytesReadable(data []byte) string {
	return formatReadableString(string(data))
}

// formatPrintArgs formats arguments for print()/doc.println() safely within maxBytes.
func formatPrintArgs(args []tengo.Object, trailingNewline bool, maxBytes int) (string, error) {
	var out strings.Builder
	for i, arg := range args {
		if i > 0 {
			if out.Len()+1 > maxBytes {
				return "", ErrLimit
			}
			out.WriteByte(' ')
		}
		s, err := formatValue(arg, false, maxBytes-out.Len())
		if err != nil {
			return "", err
		}
		out.WriteString(s)
	}
	if trailingNewline {
		if out.Len()+1 > maxBytes {
			return "", ErrLimit
		}
		out.WriteByte('\n')
	}
	return out.String(), nil
}

// formatDisplayValue formats an interactive REPL expression result cleanly:
// section arrays print one heading per line, definition arrays print an
// aligned TERM  Description table, and ordinary strings print unquoted.
func formatDisplayValue(val tengo.Object, maxBytes int) (string, error) {
	if val == nil || val == tengo.UndefinedValue {
		return "", nil
	}
	if formatted, ok, err := formatElementOrCollection(val, maxBytes); err != nil {
		return "", err
	} else if ok {
		return formatted, nil
	}
	s, err := formatValue(val, true, maxBytes)
	if err != nil {
		return "", err
	}
	if s != "" && !strings.HasSuffix(s, "\n") {
		if len(s)+1 > maxBytes {
			return "", ErrLimit
		}
		s += "\n"
	}
	return s, nil
}

func elementMapFields(v tengo.Object) (map[string]tengo.Object, bool) {
	switch m := v.(type) {
	case *tengo.ImmutableMap:
		if _, hasKind := m.Value["kind"]; hasKind {
			if _, hasData := m.Value["data"]; hasData {
				return m.Value, true
			}
		}
	case *tengo.Map:
		if _, hasKind := m.Value["kind"]; hasKind {
			if _, hasData := m.Value["data"]; hasData {
				return m.Value, true
			}
		}
	}
	return nil, false
}

func mapString(fields map[string]tengo.Object, key string) string {
	s, ok := fields[key].(*tengo.String)
	if !ok {
		return ""
	}
	return s.Value
}

func mapInt(fields map[string]tengo.Object, key string) int64 {
	i, ok := fields[key].(*tengo.Int)
	if !ok {
		return 0
	}
	return i.Value
}

func formatElementOrCollection(val tengo.Object, maxBytes int) (string, bool, error) {
	if fields, ok := elementMapFields(val); ok {
		return formatSingleElement(fields, maxBytes)
	}
	var items []tengo.Object
	switch arr := val.(type) {
	case *tengo.ImmutableArray:
		items = arr.Value
	case *tengo.Array:
		items = arr.Value
	default:
		return "", false, nil
	}
	if len(items) == 0 {
		return "(empty)\n", true, nil
	}
	var elems []map[string]tengo.Object
	kind := ""
	for _, it := range items {
		fields, ok := elementMapFields(it)
		if !ok {
			return "", false, nil
		}
		k := mapString(fields, "kind")
		if kind == "" {
			kind = k
		} else if kind != k {
			kind = "mixed"
		}
		elems = append(elems, fields)
	}
	var out strings.Builder
	switch kind {
	case "section", "subsection":
		for _, el := range elems {
			name := formatReadableString(mapString(el, "name"))
			if name == "" {
				name = formatReadableString(firstLine(mapString(el, "text")))
			}
			if out.Len()+len(name)+1 > maxBytes {
				return "", true, ErrLimit
			}
			out.WriteString(name)
			out.WriteByte('\n')
		}
		return out.String(), true, nil
	case "definition":
		maxTerm := 0
		for _, el := range elems {
			t := formatReadableString(mapString(el, "term"))
			if len(t) > maxTerm && len(t) <= 32 {
				maxTerm = len(t)
			}
		}
		if maxTerm < 8 {
			maxTerm = 8
		}
		for _, el := range elems {
			term := formatReadableString(mapString(el, "term"))
			desc := compactElementDescription(el)
			line := term
			if desc != "" {
				pad := maxTerm - len(term) + 3
				if pad < 2 {
					pad = 2
				}
				line += strings.Repeat(" ", pad) + desc
			}
			if out.Len()+len(line)+1 > maxBytes {
				return "", true, ErrLimit
			}
			out.WriteString(line)
			out.WriteByte('\n')
		}
		return out.String(), true, nil
	default:
		for _, el := range elems {
			s, _, err := formatSingleElement(el, maxBytes-out.Len())
			if err != nil {
				return "", true, err
			}
			if out.Len()+len(s) > maxBytes {
				return "", true, ErrLimit
			}
			out.WriteString(s)
		}
		return out.String(), true, nil
	}
}

func compactElementDescription(fields map[string]tengo.Object) string {
	// Call description() when available so live/updated descriptions display accurately.
	if fn, ok := fields["description"].(*tengo.UserFunction); ok && fn.Value != nil {
		if res, err := fn.Value(); err == nil {
			if s, ok := res.(*tengo.String); ok {
				return strings.Join(strings.Fields(formatReadableString(s.Value)), " ")
			}
		}
	}
	return strings.Join(strings.Fields(formatReadableString(mapString(fields, "text"))), " ")
}

func formatSingleElement(fields map[string]tengo.Object, maxBytes int) (string, bool, error) {
	kind := mapString(fields, "kind")
	var line string
	switch kind {
	case "section", "subsection":
		name := formatReadableString(mapString(fields, "name"))
		line = fmt.Sprintf("[%s] %s (%s:%d)\n", kind, name, formatReadableString(mapString(fields, "source")), mapInt(fields, "line"))
	case "definition":
		term := formatReadableString(mapString(fields, "term"))
		desc := compactElementDescription(fields)
		if desc != "" {
			line = fmt.Sprintf("%s   %s\n", term, desc)
		} else {
			line = fmt.Sprintf("%s\n", term)
		}
	default:
		text := strings.Join(strings.Fields(formatReadableString(mapString(fields, "text"))), " ")
		if text == "" {
			text = firstLine(formatReadableString(string(rawBytesField(fields))))
		}
		line = fmt.Sprintf("[%s] %s (%s:%d)\n", kind, text, formatReadableString(mapString(fields, "source")), mapInt(fields, "line"))
	}
	if len(line) > maxBytes {
		return "", true, ErrLimit
	}
	return line, true, nil
}

func rawBytesField(fields map[string]tengo.Object) []byte {
	b, ok := fields["raw"].(*tengo.Bytes)
	if !ok {
		return nil
	}
	return b.Value
}

func firstLine(s string) string {
	if idx := strings.IndexByte(s, '\n'); idx >= 0 {
		return s[:idx]
	}
	return s
}

func formatValue(val tengo.Object, topLevel bool, maxBytes int) (string, error) {
	const maxDepth = 32
	active := map[tengo.Object]bool{}
	budget := maxBytes
	spend := func(n int) error {
		if n > budget {
			return ErrLimit
		}
		budget -= n
		return nil
	}
	var render func(v tengo.Object, depth int, quoteStrings bool) (string, error)
	render = func(v tengo.Object, depth int, quoteStrings bool) (string, error) {
		if depth > maxDepth {
			return "", fmt.Errorf("%w: formatted value exceeds nesting depth", ErrOptions)
		}
		if v == nil || v == tengo.UndefinedValue {
			if err := spend(9); err != nil {
				return "", err
			}
			return "undefined", nil
		}
		switch x := v.(type) {
		case *tengo.String:
			s := formatReadableString(x.Value)
			if quoteStrings {
				s = strconv.Quote(x.Value)
			}
			if err := spend(len(s)); err != nil {
				return "", err
			}
			return s, nil
		case *tengo.Bytes:
			s := formatBytesReadable(x.Value)
			if err := spend(len(s)); err != nil {
				return "", err
			}
			return s, nil
		case *tengo.Int:
			s := strconv.FormatInt(x.Value, 10)
			return s, spend(len(s))
		case *tengo.Float:
			s := strconv.FormatFloat(x.Value, 'g', -1, 64)
			return s, spend(len(s))
		case *tengo.Bool:
			s := "false"
			if !x.IsFalsy() {
				s = "true"
			}
			return s, spend(len(s))
		case *tengo.Char:
			s := string(x.Value)
			return s, spend(len(s))
		case *tengo.Time:
			s := x.Value.String()
			return s, spend(len(s))
		case *tengo.UserFunction:
			s := "<fn " + x.Name + ">"
			return s, spend(len(s))
		case *tengo.BuiltinFunction:
			s := "<builtin " + x.Name + ">"
			return s, spend(len(s))
		case *tengo.CompiledFunction:
			return "<func>", spend(6)
		case *tengo.Error:
			inner, err := render(x.Value, depth+1, true)
			if err != nil {
				return "", err
			}
			s := "error(" + inner + ")"
			return s, spend(7)
		}

		if active[v] {
			return "<cycle>", spend(7)
		}
		active[v] = true
		defer delete(active, v)

		if fields, ok := elementMapFields(v); ok {
			s, _, err := formatSingleElement(fields, budget)
			if err != nil {
				return "", err
			}
			s = strings.TrimRight(s, "\n")
			return s, spend(len(s))
		}

		var arr []tengo.Object
		var obj map[string]tengo.Object
		switch c := v.(type) {
		case *tengo.Array:
			arr = c.Value
		case *tengo.ImmutableArray:
			arr = c.Value
		case *tengo.Map:
			obj = c.Value
		case *tengo.ImmutableMap:
			obj = c.Value
		default:
			return "<value>", spend(7)
		}
		if arr != nil {
			var b strings.Builder
			if err := spend(2); err != nil {
				return "", err
			}
			b.WriteByte('[')
			for i, item := range arr {
				if i > 0 {
					if err := spend(2); err != nil {
						return "", err
					}
					b.WriteString(", ")
				}
				part, err := render(item, depth+1, true)
				if err != nil {
					return "", err
				}
				b.WriteString(part)
			}
			b.WriteByte(']')
			return b.String(), nil
		}
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var b strings.Builder
		if err := spend(2); err != nil {
			return "", err
		}
		b.WriteByte('{')
		for i, k := range keys {
			if i > 0 {
				if err := spend(2); err != nil {
					return "", err
				}
				b.WriteString(", ")
			}
			if err := spend(len(k) + 2); err != nil {
				return "", err
			}
			b.WriteString(formatReadableString(k))
			b.WriteString(": ")
			part, err := render(obj[k], depth+1, true)
			if err != nil {
				return "", err
			}
			b.WriteString(part)
		}
		b.WriteByte('}')
		return b.String(), nil
	}
	_ = topLevel
	return render(val, 0, false)
}

// formatWorkingPreviewDiff renders a bounded conventional unified line diff of
// all changed files in working compared to its original captured baseline.
func formatWorkingPreviewDiff(ctx context.Context, w *edit.Working, maxBytes int) ([]byte, error) {
	if w == nil {
		return nil, ErrDocument
	}
	if maxBytes <= 0 {
		maxBytes = 16 << 20
	}
	changes := w.Changes()
	if len(changes) == 0 {
		return nil, nil
	}
	var out bytes.Buffer
	for _, ch := range changes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		hunk, err := unifiedLineDiff(ctx, ch.Source, ch.Before, ch.After, maxBytes-out.Len())
		if err != nil {
			return nil, err
		}
		out.Write(hunk)
	}
	return out.Bytes(), nil
}

func splitDiffLines(data []byte) ([]string, bool) {
	if len(data) == 0 {
		return nil, true
	}
	trailing := data[len(data)-1] == '\n'
	parts := strings.Split(string(data), "\n")
	if trailing {
		parts = parts[:len(parts)-1]
	}
	return parts, trailing
}

func unifiedLineDiff(ctx context.Context, name string, before, after []byte, maxBytes int) ([]byte, error) {
	if bytes.Equal(before, after) {
		return nil, nil
	}
	aLines, aNL := splitDiffLines(before)
	bLines, bNL := splitDiffLines(after)

	prefix := 0
	for prefix < len(aLines) && prefix < len(bLines) && aLines[prefix] == bLines[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(aLines)-prefix && suffix < len(bLines)-prefix && aLines[len(aLines)-1-suffix] == bLines[len(bLines)-1-suffix] {
		suffix++
	}

	const ctxLines = 3
	ctxStart := max(0, prefix-ctxLines)
	aMidEnd := len(aLines) - suffix
	bMidEnd := len(bLines) - suffix
	ctxEndCount := min(suffix, ctxLines)

	aCount := (prefix - ctxStart) + (aMidEnd - prefix) + ctxEndCount
	bCount := (prefix - ctxStart) + (bMidEnd - prefix) + ctxEndCount
	aStart := ctxStart + 1
	bStart := ctxStart + 1
	if aMidEnd == prefix && bMidEnd == prefix && aNL != bNL && len(aLines) > 0 {
		// Final-newline-only difference anchored on last line.
		ctxStart = max(0, len(aLines)-1-ctxLines)
		aStart = ctxStart + 1
		bStart = ctxStart + 1
		aCount = len(aLines) - ctxStart
		bCount = len(bLines) - ctxStart
	}

	var buf bytes.Buffer
	writeLine := func(s string) error {
		if buf.Len()+len(s)+1 > maxBytes {
			return ErrLimit
		}
		buf.WriteString(s)
		buf.WriteByte('\n')
		return nil
	}
	safeName := strings.ReplaceAll(formatReadableString(name), "\n", `\n`)
	if err := writeLine("--- " + safeName); err != nil {
		return nil, err
	}
	if err := writeLine("+++ " + safeName); err != nil {
		return nil, err
	}
	if err := writeLine(fmt.Sprintf("@@ -%d,%d +%d,%d @@", aStart, aCount, bStart, bCount)); err != nil {
		return nil, err
	}
	if aMidEnd == prefix && bMidEnd == prefix && aNL != bNL && len(aLines) > 0 {
		for i := ctxStart; i < len(aLines)-1; i++ {
			if err := writeLine(" " + formatReadableString(aLines[i])); err != nil {
				return nil, err
			}
		}
		last := len(aLines) - 1
		if err := writeLine("-" + formatReadableString(aLines[last])); err != nil {
			return nil, err
		}
		if !aNL {
			if err := writeLine(`\ No newline at end of file`); err != nil {
				return nil, err
			}
		}
		if err := writeLine("+" + formatReadableString(bLines[last])); err != nil {
			return nil, err
		}
		if !bNL {
			if err := writeLine(`\ No newline at end of file`); err != nil {
				return nil, err
			}
		}
		return buf.Bytes(), nil
	}
	for i := ctxStart; i < prefix; i++ {
		if err := writeLine(" " + formatReadableString(aLines[i])); err != nil {
			return nil, err
		}
	}
	for i := prefix; i < aMidEnd; i++ {
		if err := writeLine("-" + formatReadableString(aLines[i])); err != nil {
			return nil, err
		}
		if !aNL && i == len(aLines)-1 {
			if err := writeLine(`\ No newline at end of file`); err != nil {
				return nil, err
			}
		}
	}
	for i := prefix; i < bMidEnd; i++ {
		if err := writeLine("+" + formatReadableString(bLines[i])); err != nil {
			return nil, err
		}
		if !bNL && i == len(bLines)-1 {
			if err := writeLine(`\ No newline at end of file`); err != nil {
				return nil, err
			}
		}
	}
	for i := 0; i < ctxEndCount; i++ {
		if err := writeLine(" " + formatReadableString(aLines[aMidEnd+i])); err != nil {
			return nil, err
		}
		if !aNL && aMidEnd+i == len(aLines)-1 && !bNL {
			if err := writeLine(`\ No newline at end of file`); err != nil {
				return nil, err
			}
		}
	}
	return buf.Bytes(), nil
}
