package stats

// f4640df4 (Fedor Korotkiy 2020-02-26 20:28:52 +0000 1) # utf8*

type All struct {
	Authors    map[string]*Author
	LinesAll   int
	CommitsAll int
	FilesAll   int
}

type Author struct {
	Name    string
	Lines   int
	Commits map[string]bool
	Files   map[string]bool
}

type Result struct {
	Name     string `json:"name"`
	Lines    int    `json:"lines"`
	Commits  int    `json:"commits"`
	FilesCnt int    `json:"files"`
}

type FileStats struct {
	Name string
	Path string
}
