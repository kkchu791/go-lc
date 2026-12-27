func numIslands(grid [][]byte) int {
	// dfs in 4-dir
	// turn it into zeros for visited
	// check for out of bounds
	//cound when you finish a dfs

	var dfs func(int, int)

	dfs = func(r, c int) {
		//
		isOut := r < 0 || r >= len(grid) || c < 0 || c >= len(grid[0])
		if isOut {
			return
		}

		if grid[r][c] == '0' {
			return
		}

		grid[r][c] = '0' //assigment to 0 so can't revisit

		dfs(r-1, c)
		dfs(r, c+1)
		dfs(r+1, c)
		dfs(r, c-1)
	}

	count := 0
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[0]); c++ {
			if grid[r][c] == '1' {
				dfs(r, c)
				count++
			}
		}
	}

	return count
}