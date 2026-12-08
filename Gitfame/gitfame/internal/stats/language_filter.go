package stats

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func FilterByExtensions(files []FileStats, extensions []string) []FileStats {
	if len(extensions) == 0 {
		return files
	}

	var filtered []FileStats

	for _, file := range files {
		fileExt := filepath.Ext(file.Path)
		if slices.Contains(extensions, fileExt) {
			filtered = append(filtered, file)
		}
	}

	return filtered
}

func LoadLanguageExtensions(configPath string) (map[string][]string, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var langMap map[string][]string
	if err := json.Unmarshal(data, &langMap); err == nil {
		return langMap, nil
	}

	var langConfigs []struct {
		Name       string   `json:"name"`
		Extensions []string `json:"extensions"`
	}
	if err := json.Unmarshal(data, &langConfigs); err != nil {
		return nil, err
	}

	langMap = make(map[string][]string)
	for _, config := range langConfigs {
		langMap[strings.ToLower(config.Name)] = config.Extensions
	}

	return langMap, nil
}

func FilterByLanguages(
	files []FileStats,
	languages []string,
	langMap map[string][]string,
) []FileStats {
	if len(languages) == 0 {
		return files
	}

	extmap := make(map[string]bool)

	for _, lang := range languages {
		if exts, ok := langMap[strings.ToLower(lang)]; ok {
			for _, ext := range exts {
				extmap[strings.ToLower(ext)] = true
			}
		}
	}

	if len(extmap) == 0 {
		return []FileStats{}
	}

	var filtered []FileStats

	for _, file := range files {
		if extmap[strings.ToLower(filepath.Ext(file.Path))] {
			filtered = append(filtered, file)
		}
	}

	return filtered
}

func FilterByGlobPatterns(files []FileStats, patterns []string, exclude bool) []FileStats {
	if len(patterns) == 0 {
		return files
	}

	var filtered []FileStats

	for _, file := range files {
		matched := AnyPattern(file.Path, patterns)

		if exclude != matched {
			filtered = append(filtered, file)
		}
	}

	return filtered
}

func AnyPattern(path string, patterns []string) bool {
	for _, pattern := range patterns {
		if match, err := filepath.Match(pattern, path); err == nil && match {
			return true
		}
	}

	return false
}
