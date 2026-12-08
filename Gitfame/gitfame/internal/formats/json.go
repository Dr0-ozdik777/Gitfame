package formats

import (
	"encoding/json"
	"io"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type jsonOutput struct{}

func (j *jsonOutput) Write(w io.Writer, results []stats.Result) error {
	return json.NewEncoder(w).Encode(results)
}

type jsonInline struct{}

func (j *jsonInline) Write(w io.Writer, results []stats.Result) error {
	for _, result := range results {
		jsonData, err := json.Marshal(result)
		if err != nil {
			return err
		}

		if _, err := w.Write(jsonData); err != nil {
			return err
		}

		if _, err := w.Write([]byte("\n")); err != nil {
			return err
		}
	}

	return nil
}
