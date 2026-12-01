package docdiff

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
)

type Format string

const (
	Text    Format = "text"
	Summary Format = "summary"
	Unified Format = "unified"
	JSON    Format = "json"
	JSONL   Format = "jsonl"
)

func ValidateFormat(format Format) error {
	switch format {
	case Text, Summary, Unified, JSON, JSONL:
		return nil
	default:
		return fmt.Errorf("%w: format must be text, summary, unified, json or jsonl", ErrOptions)
	}
}

// Write exports the full JSON report, JSONL summary/change/ambiguity envelopes,
// or positioned text. Serialization has an actual-byte budget independent of
// comparison data. Writer errors can leave a prefix; JSON uses UTF-8 replacement.
func (r *Report) Write(ctx context.Context, writer io.Writer, format Format, maxBytes int) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if writer == nil || r == nil || nilWriter(writer) {
		return fmt.Errorf("%w: nil writer/report", ErrOptions)
	}
	if err := ValidateFormat(format); err != nil {
		return err
	}
	if format == Unified && r.View != Source {
		return fmt.Errorf("%w: unified format requires source view (semantic differences are not source-applicable patches)", ErrOptions)
	}
	if maxBytes <= 0 {
		maxBytes = 32 << 20
	}
	if maxBytes > 64<<20 {
		return fmt.Errorf("%w: output byte limit exceeds ceiling", ErrOptions)
	}
	out := &output{ctx, writer, maxBytes}
	if err := ctx.Err(); err != nil {
		return err
	}
	switch format {
	case JSON:
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(r)
	case JSONL:
		summary := *r
		summary.Changes = nil
		summary.Ambiguities = nil
		encoder := json.NewEncoder(out)
		if err := encoder.Encode(struct {
			SchemaVersion int    `json:"schemaVersion"`
			Type          string `json:"type"`
			Changes       int    `json:"changeCount"`
			Ambiguities   int    `json:"ambiguityCount"`
			Report        Report `json:"report"`
		}{1, "summary", len(r.Changes), len(r.Ambiguities), summary}); err != nil {
			return err
		}
		for _, change := range r.Changes {
			if err := encoder.Encode(struct {
				SchemaVersion int    `json:"schemaVersion"`
				Type          string `json:"type"`
				Change        Change `json:"change"`
			}{1, "change", change}); err != nil {
				return err
			}
		}
		for _, ambiguity := range r.Ambiguities {
			if err := encoder.Encode(struct {
				SchemaVersion int       `json:"schemaVersion"`
				Type          string    `json:"type"`
				Ambiguity     Ambiguity `json:"ambiguity"`
			}{1, "ambiguity", ambiguity}); err != nil {
				return err
			}
		}
		return nil
	case Text:
		return r.writeHumanText(ctx, out, maxBytes)
	case Summary:
		return r.writeSummary(out)
	case Unified:
		return r.writeSourceText(ctx, out, maxBytes, true)
	}
	return nil
}

type output struct {
	ctx       context.Context
	writer    io.Writer
	remaining int
}

func (w *output) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	if len(data) > w.remaining {
		return 0, ErrLimit
	}
	n, err := w.writer.Write(data)
	if n < 0 || n > len(data) {
		return 0, errors.Join(fmt.Errorf("invalid diff writer count %d", n), err)
	}
	w.remaining -= n
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	return n, err
}

func nilWriter(writer io.Writer) bool {
	value := reflect.ValueOf(writer)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	}
	return false
}
