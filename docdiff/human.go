package docdiff

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/arran4/golang-gtroff/internal/textdiff"
	"github.com/arran4/golang-gtroff/man"
)

func (r *Report) writeHumanText(ctx context.Context, out io.Writer, maxBytes int) error {
	if r.View == Source {
		return r.writeSourceText(ctx, out, maxBytes, false)
	}
	return r.writeSemanticText(out)
}

func (r *Report) writeSourceText(ctx context.Context, out io.Writer, maxBytes int, unifiedOnly bool) error {
	if !unifiedOnly {
		if _, err := fmt.Fprintf(out, "Source comparison (%s -> %s): %s\n",
			textdiff.SafeHeaderName(r.Before.Name), textdiff.SafeHeaderName(r.After.Name), r.Status); err != nil {
			return err
		}
	}
	for _, change := range r.Changes {
		var beforeName, afterName string
		var beforeBytes, afterBytes []byte
		if change.Before != nil {
			beforeName = change.Before.Location.Source.Name
			beforeBytes = []byte(change.Before.Value)
		} else if change.After != nil {
			beforeName = "/dev/null"
		}
		if change.After != nil {
			afterName = change.After.Location.Source.Name
			afterBytes = []byte(change.After.Value)
		} else {
			afterName = "/dev/null"
		}
		if beforeName == "" {
			beforeName = r.Before.Name
		}
		if afterName == "" {
			afterName = r.After.Name
		}
		diffBytes, patchable, err := textdiff.Unified(ctx, beforeName, afterName, beforeBytes, afterBytes, textdiff.UnifiedOptions{
			MaxBytes: maxBytes,
		})
		if err != nil {
			if err == textdiff.ErrLimit {
				return ErrLimit
			}
			return err
		}
		if unifiedOnly && !patchable {
			return fmt.Errorf("%w: unified output requires text source; use text or JSON to review binary/control bytes", ErrOptions)
		}
		if len(diffBytes) > 0 {
			if _, err := out.Write(diffBytes); err != nil {
				return err
			}
		}
		if !unifiedOnly && !patchable {
			if _, err := fmt.Fprintf(out, "Notice: %s contains binary, control, or invalid UTF-8 bytes; escaped sequences are not patch-applicable.\n",
				textdiff.SafeHeaderName(afterName)); err != nil {
				return err
			}
		}
	}
	if unifiedOnly {
		return nil
	}
	if len(r.Changes) == 0 && r.Complete && r.Status == "equal" {
		if _, err := io.WriteString(out, "No source byte differences.\n"); err != nil {
			return err
		}
	}
	return r.writeNotices(out)
}

func (r *Report) writeSemanticText(out io.Writer) error {
	if len(r.Changes) == 0 && len(r.Ambiguities) == 0 && r.Complete && r.Status == "equal" {
		if _, err := fmt.Fprintf(out, "No semantic differences between %s and %s (projected man content matches; exact source bytes may still differ).\n",
			textdiff.SafeHeaderName(r.Before.Name), textdiff.SafeHeaderName(r.After.Name)); err != nil {
			return err
		}
		return r.writeNotices(out)
	}

	type group struct {
		title   string
		changes []Change
	}
	var groups []group
	byTitle := map[string]int{}
	for _, change := range r.Changes {
		title := changeGroupTitle(change)
		idx, ok := byTitle[title]
		if !ok {
			idx = len(groups)
			byTitle[title] = idx
			groups = append(groups, group{title: title})
		}
		groups[idx].changes = append(groups[idx].changes, change)
	}

	var addedCount, removedCount, modifiedCount, movedCount int
	for gi, g := range groups {
		if gi > 0 {
			if _, err := io.WriteString(out, "\n"); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintf(out, "%s\n", textdiff.FormatReadable(g.title)); err != nil {
			return err
		}
		for _, ch := range g.changes {
			switch {
			case ch.Kind == Added:
				addedCount++
			case ch.Kind == Removed:
				removedCount++
			case ch.Moved && !ch.ContentChanged:
				movedCount++
			default:
				modifiedCount++
			}
			if err := writeSemanticChange(out, ch); err != nil {
				return err
			}
		}
	}

	if len(r.Changes) > 0 {
		if _, err := fmt.Fprintf(out, "\n%s\n", formatCountsLine(len(r.Changes), addedCount, removedCount, modifiedCount, movedCount)); err != nil {
			return err
		}
	}

	if len(r.Ambiguities) > 0 {
		if len(r.Changes) > 0 {
			if _, err := io.WriteString(out, "\n"); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, "Ambiguous identities (not paired by ordinal):\n"); err != nil {
			return err
		}
		for _, amb := range r.Ambiguities {
			if _, err := fmt.Fprintf(out, "  %s %s (%d before, %d after)\n",
				amb.Kind, textdiff.FormatReadable(amb.Identity), len(amb.Before), len(amb.After)); err != nil {
				return err
			}
			for _, obj := range amb.Before {
				if _, err := fmt.Fprintf(out, "    before: %s\n", formatLoc(obj.Location)); err != nil {
					return err
				}
			}
			for _, obj := range amb.After {
				if _, err := fmt.Fprintf(out, "    after:  %s\n", formatLoc(obj.Location)); err != nil {
					return err
				}
			}
		}
	}

	return r.writeNotices(out)
}

func (r *Report) writeSummary(out io.Writer) error {
	var addedCount, removedCount, modifiedCount, movedCount int
	for _, ch := range r.Changes {
		switch {
		case ch.Kind == Added:
			addedCount++
		case ch.Kind == Removed:
			removedCount++
		case ch.Moved && !ch.ContentChanged:
			movedCount++
		default:
			modifiedCount++
		}
	}
	if _, err := fmt.Fprintf(out, "Summary (%s): %s [%s, status=%s, complete=%t]\n",
		r.View, formatCountsLine(len(r.Changes), addedCount, removedCount, modifiedCount, movedCount),
		r.Assessment, r.Status, r.Complete); err != nil {
		return err
	}
	lastGroup := ""
	for _, ch := range r.Changes {
		title := changeGroupTitle(ch)
		if title != lastGroup {
			if _, err := fmt.Fprintf(out, "%s:\n", textdiff.FormatReadable(title)); err != nil {
				return err
			}
			lastGroup = title
		}
		obj := changeObject(ch)
		label := formatIdentity(*obj)
		switch {
		case ch.Kind == Added:
			val := compactOneLine(decodeObjectValue(*obj), 90)
			if val != "" {
				_, err := fmt.Fprintf(out, "  + %s %s: %s\n", obj.Kind, label, val)
				if err != nil {
					return err
				}
			} else if _, err := fmt.Fprintf(out, "  + %s %s\n", obj.Kind, label); err != nil {
				return err
			}
		case ch.Kind == Removed:
			if _, err := fmt.Fprintf(out, "  - %s %s\n", obj.Kind, label); err != nil {
				return err
			}
		case ch.Moved && !ch.ContentChanged:
			if _, err := fmt.Fprintf(out, "  -> %s %s: %s -> %s\n", obj.Kind, label,
				humanScope(ch.Before), humanScope(ch.After)); err != nil {
				return err
			}
		default:
			bVal := compactOneLine(decodeObjectValue(*ch.Before), 60)
			aVal := compactOneLine(decodeObjectValue(*ch.After), 60)
			if ch.Moved {
				if _, err := fmt.Fprintf(out, "  ~> %s %s (%s -> %s): %s -> %s\n",
					obj.Kind, label, humanScope(ch.Before), humanScope(ch.After), bVal, aVal); err != nil {
					return err
				}
			} else if _, err := fmt.Fprintf(out, "  ~ %s %s: %s -> %s\n", obj.Kind, label, bVal, aVal); err != nil {
				return err
			}
		}
	}
	for _, amb := range r.Ambiguities {
		if _, err := fmt.Fprintf(out, "  ? ambiguous %s %s (%d before, %d after)\n",
			amb.Kind, textdiff.FormatReadable(amb.Identity), len(amb.Before), len(amb.After)); err != nil {
			return err
		}
	}
	return r.writeNotices(out)
}

func writeSemanticChange(out io.Writer, ch Change) error {
	obj := changeObject(ch)
	label := formatIdentity(*obj)
	tag := ""
	if ch.Confidence == "uninterpreted-source" {
		tag = " [uninterpreted source]"
	}
	switch {
	case ch.Kind == Added:
		if _, err := fmt.Fprintf(out, "\n  Added %s: %s (%s)%s\n", obj.Kind, label, formatLoc(obj.Location), tag); err != nil {
			return err
		}
		if body := decodeObjectValue(*obj); body != "" {
			if err := writeIndented(out, "    ", body); err != nil {
				return err
			}
		}
	case ch.Kind == Removed:
		if _, err := fmt.Fprintf(out, "\n  Removed %s: %s (%s)%s\n", obj.Kind, label, formatLoc(obj.Location), tag); err != nil {
			return err
		}
		if body := decodeObjectValue(*obj); body != "" {
			if err := writeIndented(out, "    ", body); err != nil {
				return err
			}
		}
	case ch.Moved && !ch.ContentChanged:
		if _, err := fmt.Fprintf(out, "\n  Moved %s: %s%s\n", obj.Kind, label, tag); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "    From: %s (%s)\n    To:   %s (%s)\n",
			humanScope(ch.Before), formatLoc(ch.Before.Location),
			humanScope(ch.After), formatLoc(ch.After.Location)); err != nil {
			return err
		}
	default:
		verb := "Changed"
		if ch.Moved {
			verb = "Moved and changed"
		}
		if _, err := fmt.Fprintf(out, "\n  %s %s: %s (%s -> %s)%s\n",
			verb, obj.Kind, label, formatLoc(ch.Before.Location), formatLoc(ch.After.Location), tag); err != nil {
			return err
		}
		if ch.Moved {
			if _, err := fmt.Fprintf(out, "    From: %s\n    To:   %s\n",
				humanScope(ch.Before), humanScope(ch.After)); err != nil {
				return err
			}
		}
		bText := decodeObjectValue(*ch.Before)
		aText := decodeObjectValue(*ch.After)
		if bSnip, aSnip, ok := textdiff.LocalizedChange(bText, aText, 96); ok {
			bText, aText = bSnip, aSnip
		}
		if err := writeLabeledValue(out, "Before:", bText); err != nil {
			return err
		}
		if err := writeLabeledValue(out, "After: ", aText); err != nil {
			return err
		}
	}
	return nil
}

func (r *Report) writeNotices(out io.Writer) error {
	if !r.Complete {
		if _, err := fmt.Fprintf(out, "Notice: comparison incomplete (status=%s).\n", r.Status); err != nil {
			return err
		}
	}
	for _, side := range []struct {
		name string
		info InputInfo
	}{{"before", r.Before}, {"after", r.After}} {
		for _, d := range side.info.Diagnostics {
			if _, err := fmt.Fprintf(out, "%s %s:%d:%d: input %s %s: %s\n",
				side.name, textdiff.SafeHeaderName(d.Position.Filename), d.Position.Line, d.Position.Column, d.Severity, d.Code, textdiff.FormatReadable(d.Message)); err != nil {
				return err
			}
		}
		if side.info.Error != "" {
			if _, err := fmt.Fprintf(out, "%s input error: %s\n", side.name, textdiff.FormatReadable(side.info.Error)); err != nil {
				return err
			}
		}
	}
	for _, d := range r.Diagnostics {
		if _, err := fmt.Fprintf(out, "%s %s:%d:%d: %s: %s\n",
			d.Side, textdiff.SafeHeaderName(d.Position.Filename), d.Position.Line, d.Position.Column, d.Code, textdiff.FormatReadable(d.Message)); err != nil {
			return err
		}
	}
	if r.Error != "" {
		if _, err := fmt.Fprintf(out, "diff error: %s\n", textdiff.FormatReadable(r.Error)); err != nil {
			return err
		}
	}
	return nil
}

func changeGroupTitle(ch Change) string {
	obj := changeObject(ch)
	switch obj.Kind {
	case Metadata:
		return "METADATA"
	case Preamble:
		return "PREAMBLE"
	case Section:
		if obj.Identity != "" {
			return obj.Identity
		}
		return "SECTION"
	case SourceFile:
		return obj.Location.Source.Name
	}
	s := humanScope(obj)
	if s != "" {
		return s
	}
	return "DOCUMENT"
}

func humanScope(obj *Object) string {
	if obj == nil {
		return ""
	}
	parts := decodeTuple(obj.Scope)
	var labels []string
	var sourceLabel string
	for i := 0; i < len(parts); i++ {
		if parts[i] == "$root" {
			continue
		}
		if i == 0 && strings.Contains(parts[i], ":") {
			sourceLabel = parts[i]
			continue
		}
		if (parts[i] == "section" || parts[i] == "subsection") && i+1 < len(parts) {
			labels = append(labels, parts[i+1])
			i++
			continue
		}
	}
	if len(labels) > 0 {
		out := strings.Join(labels, " / ")
		if sourceLabel != "" {
			out += " (" + sourceLabel + ")"
		}
		return out
	}
	if obj.Location.Source.Name != "" {
		return obj.Location.Source.Name
	}
	return "DOCUMENT"
}

func decodeTuple(s string) []string {
	var parts []string
	for len(s) > 0 {
		colon := strings.IndexByte(s, ':')
		if colon <= 0 {
			return nil
		}
		n, err := strconv.Atoi(s[:colon])
		if err != nil || n < 0 || colon+1+n > len(s) {
			return nil
		}
		parts = append(parts, s[colon+1:colon+1+n])
		s = s[colon+1+n:]
	}
	return parts
}

func decodeObjectValue(obj Object) string {
	if obj.Value == "" {
		return ""
	}
	switch obj.Kind {
	case Metadata:
		var m man.Metadata
		if err := json.Unmarshal([]byte(obj.Value), &m); err == nil {
			var parts []string
			if m.Title != "" || m.Section != "" {
				parts = append(parts, strings.TrimSpace(m.Title+"("+m.Section+")"))
			}
			if m.Date != "" {
				parts = append(parts, "date="+m.Date)
			}
			if m.Source != "" {
				parts = append(parts, "source="+m.Source)
			}
			if m.Manual != "" {
				parts = append(parts, "manual="+m.Manual)
			}
			if len(parts) > 0 {
				return strings.Join(parts, " ")
			}
		}
	case Reference:
		var ref struct {
			Kind   string `json:"Kind"`
			Target string `json:"Target"`
		}
		if err := json.Unmarshal([]byte(obj.Value), &ref); err == nil && ref.Target != "" {
			return ref.Kind + ": " + ref.Target
		}
	case Opaque, SourceFile:
		return strings.TrimRight(textdiff.FormatReadable(obj.Value), "\n")
	}
	var segs []segment
	if err := json.Unmarshal([]byte(obj.Value), &segs); err == nil && len(segs) > 0 {
		var blocks []string
		for _, seg := range segs {
			text := strings.TrimRight(textdiff.FormatReadable(seg.Text), "\n")
			if text != "" {
				blocks = append(blocks, text)
			}
		}
		return strings.Join(blocks, "\n")
	}
	return strings.TrimRight(textdiff.FormatReadable(obj.Value), "\n")
}

func formatIdentity(obj Object) string {
	switch obj.Identity {
	case "$metadata":
		return "page header"
	case "$preamble":
		return "document preamble"
	}
	return textdiff.FormatReadable(obj.Identity)
}

func formatLoc(loc Location) string {
	return fmt.Sprintf("%s:%d", textdiff.SafeHeaderName(loc.Source.Name), loc.Span.Start.Line)
}

func writeLabeledValue(out io.Writer, label, value string) error {
	if value == "" {
		_, err := fmt.Fprintf(out, "    %s (empty)\n", label)
		return err
	}
	if !strings.Contains(value, "\n") {
		_, err := fmt.Fprintf(out, "    %s %s\n", label, value)
		return err
	}
	if _, err := fmt.Fprintf(out, "    %s\n", strings.TrimSpace(label)); err != nil {
		return err
	}
	return writeIndented(out, "      ", value)
}

func writeIndented(out io.Writer, prefix, value string) error {
	for _, line := range strings.Split(value, "\n") {
		if _, err := fmt.Fprintf(out, "%s%s\n", prefix, line); err != nil {
			return err
		}
	}
	return nil
}

func compactOneLine(s string, maxRunes int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes-3]) + "..."
}

func formatCountsLine(total, added, removed, modified, moved int) string {
	if total == 0 {
		return "0 changes"
	}
	var parts []string
	if added > 0 {
		parts = append(parts, fmt.Sprintf("%d added", added))
	}
	if removed > 0 {
		parts = append(parts, fmt.Sprintf("%d removed", removed))
	}
	if modified > 0 {
		parts = append(parts, fmt.Sprintf("%d modified", modified))
	}
	if moved > 0 {
		parts = append(parts, fmt.Sprintf("%d moved", moved))
	}
	word := "changes"
	if total == 1 {
		word = "change"
	}
	return fmt.Sprintf("%d %s: %s.", total, word, strings.Join(parts, ", "))
}
