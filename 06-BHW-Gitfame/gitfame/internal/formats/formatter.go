package formats

import (
	"io"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

type Formatter interface {
	Write(w io.Writer, results []stats.Result) error
}

func GetFormatter(format string) Formatter {
	switch format {
	case "csv":
		return &CSVOutput{}
	case "json":
		return &jsonOutput{}
	case "json-lines":
		return &jsonInline{}
	default:
		return &tabularOutput{}
	}
}
