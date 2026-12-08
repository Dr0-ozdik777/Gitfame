package stats

import (
	"os/exec"
	"strings"
)

func GetFiles(path, revision string) ([]FileStats, error) {
	command := exec.Command("git", "ls-tree", "-r", "--name-only", revision)
	command.Dir = path

	res, err := command.Output()
	if err != nil {
		return nil, err
	}

	output := strings.TrimSpace(string(res))
	if output == "" {
		return []FileStats{}, nil
	}

	files := []FileStats{}

	for _, filePath := range strings.Split(output, "\n") {
		if filePath == "" {
			continue
		}

		files = append(files, FileStats{
			Path: filePath,
			Name: GetFileName(filePath),
		})
	}

	return files, nil
}

func GetFileName(path string) string {
	paths := strings.Split(path, "/")
	name := paths[len(paths)-1]

	return name
}

func getEmptyFileAuthor(
	repoPath, revision, filePath string,
	useCommitter bool,
) (map[string]*Author, error) {
	field := "%an"
	if useCommitter {
		field = "%cn"
	}

	cmd := exec.Command("git", "log", "-1", "--pretty=format:"+field, revision, "--", filePath)
	cmd.Dir = repoPath

	output, err := cmd.Output()
	if err != nil {
		return make(map[string]*Author), nil
	}

	name := strings.TrimSpace(string(output))
	if name == "" {
		return make(map[string]*Author), nil
	}

	cmdHash := exec.Command("git", "log", "-1", "--pretty=format:%H", revision, "--", filePath)
	cmdHash.Dir = repoPath
	hashOutput, _ := cmdHash.Output()
	hash := strings.TrimSpace(string(hashOutput))

	return map[string]*Author{
		name: {
			Name:    name,
			Lines:   0,
			Commits: map[string]bool{hash: true},
			Files:   map[string]bool{filePath: true},
		},
	}, nil
}
