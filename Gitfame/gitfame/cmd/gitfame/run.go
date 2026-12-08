package main

import (
	"os"
	"strings"

	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/formats"
	"gitlab.com/slon/shad-go/06-BHW-Gitfame/gitfame/internal/stats"
)

func run(repository, revision, orderBy string, useCommitter bool, format string,
	extensionsStr, languagesStr, excludeStr, restrictToStr string,
) error {
	files, err := stats.GetFiles(repository, revision)
	if err != nil {
		return err
	}

	if extensionsStr != "" {
		extensions := parseCommaSeparated(extensionsStr)
		files = stats.FilterByExtensions(files, extensions)
	}

	if languagesStr != "" {
		languages := parseCommaSeparated(languagesStr)

		configPaths := []string{
			"configs/language_extensions.json",
			"../configs/language_extensions.json",
			"../../configs/language_extensions.json",
			"../../../configs/language_extensions.json",
			"gitfame/configs/language_extensions.json",
		}

		var langMap map[string][]string

		for _, configPath := range configPaths {
			langMap, err = stats.LoadLanguageExtensions(configPath)
			if err == nil {
				break
			}
		}

		if err != nil {
			files = []stats.FileStats{}
		} else {
			files = stats.FilterByLanguages(files, languages, langMap)
		}
	}

	if excludeStr != "" {
		patterns := parseCommaSeparated(excludeStr)

		files = stats.FilterByGlobPatterns(files, patterns, true)

		if err != nil {
			return err
		}
	}

	if restrictToStr != "" {
		patterns := parseCommaSeparated(restrictToStr)

		files = stats.FilterByGlobPatterns(files, patterns, false)

		if err != nil {
			return err
		}
	}

	allStats := make([]map[string]*stats.Author, 0, len(files))
	for _, file := range files {
		authorStats, err := stats.ProcessBlame(repository, revision, file.Path, useCommitter)
		if err != nil {
			continue
		}

		allStats = append(allStats, authorStats)
	}

	aggregated := stats.AggregateStats(allStats)
	results := aggregated.ConvertToResults()

	stats.SortResults(results, orderBy)

	formatter := formats.GetFormatter(format)
	if err := formatter.Write(os.Stdout, results); err != nil {
		return err
	}

	return nil
}

func parseCommaSeparated(s string) []string {
	if s == "" {
		return nil
	}

	parts := strings.Split(s, ",")

	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return result
}
