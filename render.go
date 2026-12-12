package main

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
)

func RenderTable(w io.Writer, results []Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSTATUS\tCODE\tLATENCY\tERROR")
	for _, result := range results {
		status := "ok"
		if !result.OK {
			status = "fail"
		}
		code := "-"
		if result.Status > 0 {
			code = fmt.Sprintf("%d", result.Status)
		}
		latency := fmt.Sprintf("%dms", result.LatencyMS)
		message := result.Error
		if message == "" {
			message = "-"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", result.Name, status, code, latency, message)
	}
	return tw.Flush()
}

func RenderJSON(w io.Writer, results []Result) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}
