package stats

import (
	"bufio"
	"os/exec"
	"strings"
)

const gitSHA1Length = 40 // https://gitlab.manytask.org/hse/go/public-2025-fall/-/blob/main/docs/gitfame_review_comments.md
func ProcessBlame(
	repoPath, revision, filePath string, useCommitter bool,
) (map[string]*Author, error) {
	cmd := exec.Command("git", "blame", "--porcelain", revision, "--", filePath)
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	authors := ParseBlame(string(output), filePath, useCommitter)

	if len(authors) == 0 {
		return getEmptyFileAuthor(repoPath, revision, filePath, useCommitter)
	}

	return authors, nil
}

func ParseBlame(output, filePath string, useCommitter bool) map[string]*Author {
	authors := make(map[string]*Author)
	scanner := bufio.NewScanner(strings.NewReader(output))

	commitInfo := make(map[string]struct {
		author    string
		committer string
	})

	var currentHash, currentAuthor, currentCommitter string

	for scanner.Scan() {
		line := scanner.Text()

		if line == "" {
			continue
		}

		if !strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, " ") {
			fields := strings.Fields(line)
			if len(fields) >= 3 && len(fields[0]) == gitSHA1Length && CheckHex(fields[0]) {
				currentHash = fields[0]

				if info, exists := commitInfo[currentHash]; exists {
					currentAuthor = info.author
					currentCommitter = info.committer
				} else {
					currentAuthor = ""
					currentCommitter = ""
				}

				continue
			}
		}

		switch {
		case strings.HasPrefix(line, "author "):
			currentAuthor = strings.TrimPrefix(line, "author ")
			info := commitInfo[currentHash]
			info.author = currentAuthor
			commitInfo[currentHash] = info

		case strings.HasPrefix(line, "committer "):
			currentCommitter = strings.TrimPrefix(line, "committer ")
			info := commitInfo[currentHash]
			info.committer = currentCommitter
			commitInfo[currentHash] = info

		case strings.HasPrefix(line, "\t"):
			authorName := currentAuthor
			if useCommitter {
				authorName = currentCommitter
			}

			if authorName != "" && currentHash != "" {
				if _, exists := authors[authorName]; !exists {
					authors[authorName] = &Author{
						Name:    authorName,
						Commits: make(map[string]bool),
						Files:   make(map[string]bool),
					}
				}

				author := authors[authorName]
				author.Lines++
				author.Commits[currentHash] = true
				author.Files[filePath] = true
			}
		}
	}

	return authors
}

func CheckHex(s string) bool {
	if len(s) != 40 {
		return false
	}

	for _, c := range s {
		if ('0' > c || c > '9') && ('a' > c || c > 'f') && ('A' > c || c > 'F') {
			return false
		}
	}

	return true
}
