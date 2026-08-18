package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/akshitkrnagpal/namescout/scout"
)

// WriteTable prints a compact borderless table. The DETAIL column is omitted
// unless at least one check is unknown.
func WriteTable(w io.Writer, results []scout.Result) error {
	showDetail := false
	for _, result := range results {
		if result.Detail != "" {
			showDetail = true
			break
		}
	}

	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	if showDetail {
		if _, err := fmt.Fprintln(tw, "TARGET\tSTATUS\tDETAIL"); err != nil {
			return err
		}
		for _, result := range results {
			if result.Detail == "" {
				if _, err := fmt.Fprintf(tw, "%s\t%s\n", result.Target, result.Status); err != nil {
					return err
				}
				continue
			}
			if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", result.Target, result.Status, result.Detail); err != nil {
				return err
			}
		}
	} else {
		if _, err := fmt.Fprintln(tw, "TARGET\tSTATUS"); err != nil {
			return err
		}
		for _, result := range results {
			if _, err := fmt.Fprintf(tw, "%s\t%s\n", result.Target, result.Status); err != nil {
				return err
			}
		}
	}
	return tw.Flush()
}
