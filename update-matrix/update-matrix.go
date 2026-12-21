package updatematrix

func updateMatrix(mat [][]int) [][]int {

	dist := make([][]int, len(mat))
	for i := range dist {
		dist[i] = make([]int, len(mat[i]))
	}

	queue := make([][2]int, 0)
	seen := make(map[[2]int]struct{})

	for r := 0; r < len(mat); r++ {
		for c := 0; c < len(mat[0]); c++ {
			cc := mat[r][c]

			if cc == 0 {
				ccCoord := [2]int{r, c}
				queue = append(queue, ccCoord)
				seen[ccCoord] = struct{}{}
			}
		}
	}

	for len(queue) > 0 {
		cc := queue[0]
		queue = queue[1:]

		r := cc[0]
		c := cc[1]

		dir := [][2]int{
			{-1, 0},
			{0, 1},
			{1, 0},
			{0, -1},
		}

		for _, d := range dir {
			nr := r + d[0]
			nc := c + d[1]

			isOut := nr < 0 || nr >= len(mat) || nc < 0 || nc >= len(mat[0])
			if isOut {
				continue
			}

			nxtC := [2]int{nr, nc}
			if _, exists := seen[nxtC]; exists {
				continue
			}

			dist[nr][nc] = dist[r][c] + 1

			queue = append(queue, nxtC)
			seen[nxtC] = struct{}{}
		}
	}

	return dist
}
