package stats

import "sort"

func SortResults(results []Result, orderBy string) {
	sort.Slice(results, func(i, j int) bool { // less
		ri, rj := results[i], results[j]

		var fields1, fields2 [3]int

		switch orderBy {
		case "commits":
			fields1 = [3]int{ri.Commits, ri.Lines, ri.FilesCnt}
			fields2 = [3]int{rj.Commits, rj.Lines, rj.FilesCnt}
		case "files":
			fields1 = [3]int{ri.FilesCnt, ri.Lines, ri.Commits}
			fields2 = [3]int{rj.FilesCnt, rj.Lines, rj.Commits}
		default:
			fields1 = [3]int{ri.Lines, ri.Commits, ri.FilesCnt}
			fields2 = [3]int{rj.Lines, rj.Commits, rj.FilesCnt}
		}

		for k := range 3 {
			if fields1[k] != fields2[k] {
				return fields1[k] > fields2[k]
			}
		}

		return ri.Name < rj.Name
	})
}
