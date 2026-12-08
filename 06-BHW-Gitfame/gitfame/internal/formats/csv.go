package formats

import (
	"encoding/csv"
	"io"
	"strconv"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type CSVOutput struct{}

func (c *CSVOutput) Write(w io.Writer, results []stats.Result) error {
	csvWriter := csv.NewWriter(w)

	if err := csvWriter.Write([]string{"Name", "Lines", "Commits", "Files"}); err != nil {
		return err
	}

	for _, result := range results {
		row := []string{
			result.Name,
			strconv.Itoa(result.Lines),
			strconv.Itoa(result.Commits),
			strconv.Itoa(result.FilesCnt),
		}
		if err := csvWriter.Write(row); err != nil {
			return err
		}
	}

	csvWriter.Flush()

	if err := csvWriter.Error(); err != nil {
		return err
	}

	return nil
}
