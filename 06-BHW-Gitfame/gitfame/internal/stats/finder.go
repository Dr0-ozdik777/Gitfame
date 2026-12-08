package stats

func AggregateStats(allStats []map[string]*Author) *All {
	result := &All{Authors: make(map[string]*Author)}

	for _, fileStats := range allStats {
		for name, stats := range fileStats {
			author := result.Authors[name]
			if author == nil {
				author = &Author{
					Name:    stats.Name,
					Lines:   stats.Lines,
					Commits: make(map[string]bool),
					Files:   make(map[string]bool),
				}
				result.Authors[name] = author
			} else {
				author.Lines += stats.Lines
			}

			for commit := range stats.Commits {
				author.Commits[commit] = true
			}

			for file := range stats.Files {
				author.Files[file] = true
			}
		}
	}

	for _, author := range result.Authors {
		result.LinesAll += author.Lines
		result.CommitsAll += len(author.Commits)
	}

	result.FilesAll = countUniqueFiles(result.Authors)

	return result
}

func countUniqueFiles(authors map[string]*Author) int {
	uniqueFiles := make(map[string]bool)

	for _, author := range authors {
		for file := range author.Files {
			uniqueFiles[file] = true
		}
	}

	return len(uniqueFiles)
}

func (s *All) ConvertToResults() []Result {
	results := make([]Result, 0, len(s.Authors))
	for _, author := range s.Authors {
		results = append(results, Result{
			Name:     author.Name,
			Lines:    author.Lines,
			Commits:  len(author.Commits),
			FilesCnt: len(author.Files),
		})
	}

	return results
}
