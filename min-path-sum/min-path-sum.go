package minpathsum

import "math"

func minPathSum(grid [][]int) int {
	m := len(grid)
	n := len(grid[0])

	memo := make(map[[2]int]int)
	var dfs func(int, int) int

	dfs = func(r, c int) int {
		isOut := r >= m || c >= n
		if isOut {
			return math.MaxInt
		}
		key := [2]int{r, c}
		if val, exists := memo[key]; exists {
			return val
		}

		if (r == m-1) && (c == n-1) {
			return grid[r][c]
		}

		res := min(dfs(r+1, c), dfs(r, c+1)) + grid[r][c]

		memo[key] = res
		return res
	}

	return dfs(0, 0)
}
