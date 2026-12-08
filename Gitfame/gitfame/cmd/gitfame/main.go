//go:build !solution

package main

import (
	"flag" // но можно и через pflag
	"os"
)

func main() {
	repository := flag.String("repository", ".", "path to git repo")
	revision := flag.String("revision", "HEAD", "pointer to repo revision")
	orderBy := flag.String("order-by", "lines", "sort by key")
	useCommitter := flag.Bool("use-committer", false, "commmitter instead author")
	format := flag.String("format", "tabular", "output")
	extensionsStr := flag.String("extensions", "", "file exttensions")
	languagesStr := flag.String("languages", "", "languages")
	excludeStr := flag.String("exclude", "", "glob patterns")
	restrictToStr := flag.String("restrict-to", "", "glob patterns to restrict)")

	flag.Parse()

	validFormats := map[string]bool{"tabular": true, "csv": true, "json": true, "json-lines": true}
	if !validFormats[*format] {
		os.Exit(1)
	}

	validOrders := map[string]bool{"lines": true, "commits": true, "files": true}
	if !validOrders[*orderBy] {
		os.Exit(1)
	}

	if err := run(*repository, *revision, *orderBy, *useCommitter, *format,
		*extensionsStr, *languagesStr, *excludeStr, *restrictToStr); err != nil {
		os.Exit(1)
	}
}
