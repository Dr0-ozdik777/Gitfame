package formats

import (
	"fmt"
	"io"
	"text/tabwriter"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type tabularOutput struct{}

func (t *tabularOutput) Write(w io.Writer, results []stats.Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 1, ' ', 0)

	if _, err := fmt.Fprintln(tw, "Name\tLines\tCommits\tFiles"); err != nil {
		return err
	}

	for _, result := range results {
		if _, err := fmt.Fprintf(tw, "%s\t%d\t%d\t%d\n",
			result.Name,
			result.Lines,
			result.Commits,
			result.FilesCnt); err != nil {
			return err
		}
	}

	tw.Flush()

	return nil
}
