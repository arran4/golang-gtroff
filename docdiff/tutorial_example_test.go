package docdiff_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/arran4/golang-gtroff/docdiff"
	"github.com/arran4/golang-gtroff/source"
)

func ExampleCompare_semanticVsSource() {
	ctx := context.Background()
	load := func(name, text string) docdiff.Input {
		set, err := source.Read(ctx, strings.NewReader(text), name, source.Options{})
		if err != nil {
			panic(err)
		}
		return docdiff.Input{Name: name, Sources: set}
	}
	before := load("v1.1", ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.B TOOL_HOME\nDirectory for\ntool data.\n")
	// Re-wrapped line and bold-italic font change: semantically equal!
	afterFormatting := load("v2.1", ".TH TOOL 1\n.SH ENVIRONMENT\n.TP\n.I TOOL_HOME\nDirectory for tool data.\n")

	semReport, err := docdiff.Compare(ctx, before, afterFormatting, docdiff.Options{View: docdiff.Semantic})
	if err != nil {
		panic(err)
	}
	var semOut bytes.Buffer
	_ = semReport.Write(ctx, &semOut, docdiff.Text, 0)
	fmt.Print(semOut.String())

	// Source view catches the exact line wrapping and macro spelling change.
	srcReport, err := docdiff.Compare(ctx, before, afterFormatting, docdiff.Options{View: docdiff.Source})
	if err != nil {
		panic(err)
	}
	var srcOut bytes.Buffer
	_ = srcReport.Write(ctx, &srcOut, docdiff.Unified, 0)
	fmt.Print(srcOut.String())
	// Output:
	// No semantic differences between v1.1 and v2.1 (projected man content matches; exact source bytes may still differ).
	// --- v1.1
	// +++ v2.1
	// @@ -1,6 +1,5 @@
	//  .TH TOOL 1
	//  .SH ENVIRONMENT
	//  .TP
	// -.B TOOL_HOME
	// -Directory for
	// -tool data.
	// +.I TOOL_HOME
	// +Directory for tool data.
}
