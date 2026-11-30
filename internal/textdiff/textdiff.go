// Package textdiff provides bounded, in-process line diffing and readable
// text formatting shared across documentation comparison and edit previews.
package textdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrLimit indicates that diff computation or formatting exceeded its budget.
var ErrLimit = errors.New("text diff resource limit exceeded")

// UnifiedOptions configures bounded in-process unified line diff output.
type UnifiedOptions struct {
	Context         int
	MaxWork         int
	MaxBytes        int
	BeforeHeaderExt string
	AfterHeaderExt  string
}

// FormatReadable formats s for human consumption without outer quotes or
// escaping normal text, newlines, or tabs. Only control bytes (including CR),
// DEL, and invalid UTF-8 sequences are escaped so invisible/invalid bytes stay
// unambiguous.
func FormatReadable(s string) string {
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

// SafeHeaderName formats a diff file label cleanly without unnecessary quotes,
// escaping control characters or newlines only if present.
func SafeHeaderName(name string) string {
	var b strings.Builder
	for i := 0; i < len(name); {
		r, size := utf8.DecodeRuneInString(name[i:])
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, `\x%02x`, name[i])
			i++
			continue
		}
		if r < 32 || r == 127 {
			fmt.Fprintf(&b, `\x%02x`, r)
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

// HasUnsafeBytes reports whether data contains invalid UTF-8 or non-whitespace
// control characters that make plain-text patching unsafe or ambiguous.
func HasUnsafeBytes(data []byte) bool {
	if !utf8.Valid(data) {
		return true
	}
	for i := 0; i < len(data); {
		r, size := utf8.DecodeRune(data[i:])
		if r < 32 && r != '\t' && r != '\n' && r != '\r' || r == 127 {
			return true
		}
		i += size
	}
	return false
}

// SplitLines splits data at LF boundaries while retaining CR on each line and
// recording whether data ended with LF.
func SplitLines(data []byte) (lines []string, trailingNewline bool) {
	if len(data) == 0 {
		return nil, true
	}
	trailingNewline = data[len(data)-1] == '\n'
	s := string(data)
	parts := strings.Split(s, "\n")
	if trailingNewline {
		parts = parts[:len(parts)-1]
	}
	return parts, trailingNewline
}

type diffOpKind uint8

const (
	opEqual diffOpKind = iota
	opDelete
	opInsert
)

type diffOp struct {
	kind    diffOpKind
	beforeI int // 0-based index in before (for equal/delete)
	afterI  int // 0-based index in after (for equal/insert)
}

// Unified formats a bounded conventional unified diff between before and after.
// patchable is false when either input contains invalid UTF-8 or control bytes.
func Unified(ctx context.Context, beforeName, afterName string, before, after []byte, opts UnifiedOptions) (out []byte, patchable bool, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, false, err
	}
	if opts.Context <= 0 {
		opts.Context = 3
	}
	if opts.MaxWork <= 0 {
		opts.MaxWork = 8 << 20
	}
	if opts.MaxBytes <= 0 {
		opts.MaxBytes = 32 << 20
	}
	patchable = !HasUnsafeBytes(before) && !HasUnsafeBytes(after)
	lineText := func(s string) string {
		if patchable {
			return s
		}
		return FormatReadable(s)
	}

	if bytes.Equal(before, after) {
		return nil, patchable, nil
	}
	aLines, aNL := SplitLines(before)
	bLines, bNL := SplitLines(after)

	// Compare complete physical lines, including their LF terminator. Otherwise
	// an unterminated last line can match a terminated line in the other source,
	// losing the newline change when other edits occur elsewhere in the file.
	physicalLines := func(data []byte) []string {
		if len(data) == 0 {
			return nil
		}
		lines := strings.SplitAfter(string(data), "\n")
		if lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		return lines
	}
	ops, err := computeLineOps(ctx, physicalLines(before), physicalLines(after), opts.MaxWork)
	if err != nil {
		return nil, patchable, err
	}
	hunks := buildHunks(ops, len(aLines), len(bLines), aNL, bNL, opts.Context)
	if len(hunks) == 0 {
		return nil, patchable, nil
	}

	var buf bytes.Buffer
	writeLine := func(s string) error {
		if buf.Len()+len(s)+1 > opts.MaxBytes {
			return ErrLimit
		}
		buf.WriteString(s)
		buf.WriteByte('\n')
		return nil
	}

	hBefore := "--- " + SafeHeaderName(beforeName)
	if opts.BeforeHeaderExt != "" {
		hBefore += "\t" + opts.BeforeHeaderExt
	}
	hAfter := "+++ " + SafeHeaderName(afterName)
	if opts.AfterHeaderExt != "" {
		hAfter += "\t" + opts.AfterHeaderExt
	}
	if err := writeLine(hBefore); err != nil {
		return nil, patchable, err
	}
	if err := writeLine(hAfter); err != nil {
		return nil, patchable, err
	}

	for _, h := range hunks {
		if err := ctx.Err(); err != nil {
			return nil, patchable, err
		}
		header := fmt.Sprintf("@@ -%s +%s @@", formatHunkRange(h.aStart, h.aCount), formatHunkRange(h.bStart, h.bCount))
		if err := writeLine(header); err != nil {
			return nil, patchable, err
		}
		for _, item := range h.ops {
			switch item.kind {
			case opEqual:
				if err := writeLine(" " + lineText(aLines[item.beforeI])); err != nil {
					return nil, patchable, err
				}
				if !aNL && item.beforeI == len(aLines)-1 && !bNL && item.afterI == len(bLines)-1 {
					if err := writeLine(`\ No newline at end of file`); err != nil {
						return nil, patchable, err
					}
				}
			case opDelete:
				if err := writeLine("-" + lineText(aLines[item.beforeI])); err != nil {
					return nil, patchable, err
				}
				if !aNL && item.beforeI == len(aLines)-1 {
					if err := writeLine(`\ No newline at end of file`); err != nil {
						return nil, patchable, err
					}
				}
			case opInsert:
				if err := writeLine("+" + lineText(bLines[item.afterI])); err != nil {
					return nil, patchable, err
				}
				if !bNL && item.afterI == len(bLines)-1 {
					if err := writeLine(`\ No newline at end of file`); err != nil {
						return nil, patchable, err
					}
				}
			}
		}
	}
	return buf.Bytes(), patchable, nil
}

func formatHunkRange(start1Based, count int) string {
	if count == 0 {
		return fmt.Sprintf("%d,0", start1Based-1)
	}
	return fmt.Sprintf("%d,%d", start1Based, count)
}

type hunk struct {
	aStart, aCount int
	bStart, bCount int
	ops            []diffOp
}

func buildHunks(ops []diffOp, aLen, bLen int, aNL, bNL bool, ctxLines int) []hunk {
	// Identify indices in ops that are actual changes (or trailing-newline mismatches on the last line).
	var changed []int
	for i, op := range ops {
		if op.kind != opEqual || (aNL != bNL && op.beforeI == aLen-1 && op.afterI == bLen-1) {
			changed = append(changed, i)
		}
	}
	if len(changed) == 0 && aNL != bNL {
		// Only final newline changed: anchor on the last equal line if present.
		if len(ops) > 0 {
			changed = append(changed, len(ops)-1)
		}
	}
	if len(changed) == 0 {
		return nil
	}

	// Group changed indices within 2*ctxLines into single hunks.
	type span struct{ lo, hi int }
	var groups []span
	cur := span{max(0, changed[0]-ctxLines), min(len(ops), changed[0]+ctxLines+1)}
	for _, idx := range changed[1:] {
		lo := max(0, idx-ctxLines)
		hi := min(len(ops), idx+ctxLines+1)
		if lo <= cur.hi {
			cur.hi = max(cur.hi, hi)
		} else {
			groups = append(groups, cur)
			cur = span{lo, hi}
		}
	}
	groups = append(groups, cur)

	// If only final newline changed, split the final equal line into delete + insert so
	// "\ No newline at end of file" appears on the exact side lacking the newline.
	var out []hunk
	for _, g := range groups {
		hOps := make([]diffOp, 0, g.hi-g.lo+1)
		aStart, bStart := -1, -1
		aCount, bCount := 0, 0
		for _, op := range ops[g.lo:g.hi] {
			if op.kind == opEqual && aNL != bNL && op.beforeI == aLen-1 && op.afterI == bLen-1 {
				if aStart < 0 {
					aStart, bStart = op.beforeI+1, op.afterI+1
				}
				hOps = append(hOps, diffOp{kind: opDelete, beforeI: op.beforeI})
				hOps = append(hOps, diffOp{kind: opInsert, afterI: op.afterI})
				aCount++
				bCount++
				continue
			}
			switch op.kind {
			case opEqual:
				if aStart < 0 {
					aStart, bStart = op.beforeI+1, op.afterI+1
				}
				aCount++
				bCount++
			case opDelete:
				if aStart < 0 {
					aStart = op.beforeI + 1
					bStart = op.afterI + 1
				}
				aCount++
			case opInsert:
				if aStart < 0 {
					aStart = op.beforeI + 1
					bStart = op.afterI + 1
				}
				bCount++
			}
			hOps = append(hOps, op)
		}
		if aStart < 0 {
			aStart, bStart = 1, 1
		}
		out = append(out, hunk{aStart: aStart, aCount: aCount, bStart: bStart, bCount: bCount, ops: hOps})
	}
	return out
}

// computeLineOps runs a bounded Myers O((N+M)*D) diff with prefix/suffix trimming.
// If edit distance exceeds the budget, it falls back to a bounded block replacement.
func computeLineOps(ctx context.Context, a, b []string, maxWork int) ([]diffOp, error) {
	prefix := 0
	for prefix < len(a) && prefix < len(b) && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(a)-prefix && suffix < len(b)-prefix && a[len(a)-1-suffix] == b[len(b)-1-suffix] {
		suffix++
	}

	var ops []diffOp
	for i := 0; i < prefix; i++ {
		ops = append(ops, diffOp{kind: opEqual, beforeI: i, afterI: i})
	}

	aMid := a[prefix : len(a)-suffix]
	bMid := b[prefix : len(b)-suffix]
	midOps, ok, err := myers(ctx, aMid, bMid, prefix, maxWork)
	if err != nil {
		return nil, err
	}
	if ok {
		ops = append(ops, midOps...)
	} else {
		// Bounded fallback: emit changed middle block cleanly without exceeding memory/time.
		for i := range aMid {
			ops = append(ops, diffOp{kind: opDelete, beforeI: prefix + i, afterI: prefix})
		}
		for j := range bMid {
			ops = append(ops, diffOp{kind: opInsert, beforeI: prefix + len(aMid), afterI: prefix + j})
		}
	}

	for s := 0; s < suffix; s++ {
		ops = append(ops, diffOp{
			kind:    opEqual,
			beforeI: len(a) - suffix + s,
			afterI:  len(b) - suffix + s,
		})
	}
	return ops, nil
}

func myers(ctx context.Context, a, b []string, offset int, maxWork int) ([]diffOp, bool, error) {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil, true, nil
	}
	if n == 0 {
		ops := make([]diffOp, m)
		for j := 0; j < m; j++ {
			ops[j] = diffOp{kind: opInsert, beforeI: offset, afterI: offset + j}
		}
		return ops, true, nil
	}
	if m == 0 {
		ops := make([]diffOp, n)
		for i := 0; i < n; i++ {
			ops[i] = diffOp{kind: opDelete, beforeI: offset + i, afterI: offset}
		}
		return ops, true, nil
	}
	maxD := min(n+m, 2048)
	vSize := 2*maxD + 1
	v := make([]int, vSize)
	trace := make([][]int, 0, min(maxD+1, 256))
	work := 0

	for d := 0; d <= maxD; d++ {
		if d%32 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, false, err
			}
		}
		work += 2*d + 1
		if work > maxWork {
			return nil, false, nil
		}
		snap := make([]int, vSize)
		copy(snap, v)
		trace = append(trace, snap)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[maxD+k-1] < v[maxD+k+1]) {
				x = v[maxD+k+1]
			} else {
				x = v[maxD+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
				work++
				if work > maxWork {
					return nil, false, nil
				}
			}
			v[maxD+k] = x
			if x >= n && y >= m {
				return backtrack(trace, n, m, maxD, offset), true, nil
			}
		}
	}
	return nil, false, nil
}

func backtrack(trace [][]int, x, y, maxD, offset int) []diffOp {
	var rev []diffOp
	for d := len(trace) - 1; d >= 0; d-- {
		v := trace[d]
		k := x - y
		var prevK int
		if k == -d || (k != d && v[maxD+k-1] < v[maxD+k+1]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := v[maxD+prevK]
		prevY := prevX - prevK
		for x > prevX && y > prevY {
			x--
			y--
			rev = append(rev, diffOp{kind: opEqual, beforeI: offset + x, afterI: offset + y})
		}
		if d > 0 {
			if x == prevX {
				y--
				rev = append(rev, diffOp{kind: opInsert, beforeI: offset + prevX, afterI: offset + y})
			} else {
				x--
				rev = append(rev, diffOp{kind: opDelete, beforeI: offset + x, afterI: offset + prevY})
			}
		}
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// LocalizedChange extracts focused before/after context snippets when two
// single-paragraph strings differ in a small internal span and exceed minLen.
func LocalizedChange(before, after string, minLen int) (beforeSnippet, afterSnippet string, localized bool) {
	if minLen <= 0 {
		minLen = 96
	}
	if len(before) < minLen && len(after) < minLen {
		return before, after, false
	}
	if strings.Contains(before, "\n") || strings.Contains(after, "\n") {
		return before, after, false
	}
	bw := strings.Fields(before)
	aw := strings.Fields(after)
	if len(bw) < 8 && len(aw) < 8 {
		return before, after, false
	}
	prefix := 0
	for prefix < len(bw) && prefix < len(aw) && bw[prefix] == aw[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(bw)-prefix && suffix < len(aw)-prefix && bw[len(bw)-1-suffix] == aw[len(aw)-1-suffix] {
		suffix++
	}
	if prefix == 0 && suffix == 0 {
		return before, after, false
	}
	const ctxWords = 4
	lo := max(0, prefix-ctxWords)
	bHi := min(len(bw), len(bw)-suffix+ctxWords)
	aHi := min(len(aw), len(aw)-suffix+ctxWords)
	if lo == 0 && bHi == len(bw) && aHi == len(aw) {
		return before, after, false
	}
	formatSlice := func(words []string, start, end int) string {
		var parts []string
		if start > 0 {
			parts = append(parts, "...")
		}
		parts = append(parts, words[start:end]...)
		if end < len(words) {
			parts = append(parts, "...")
		}
		return strings.Join(parts, " ")
	}
	return formatSlice(bw, lo, bHi), formatSlice(aw, lo, aHi), true
}
