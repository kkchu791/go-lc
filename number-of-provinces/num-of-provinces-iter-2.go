package numberofprovinces

import "fmt"

func findCircleNum2(isConnected [][3]int) int {

	al := make(map[int][]int)

	for r := 0; r < len(isConnected); r++ {
		for c := 0; c < len(isConnected[0]); c++ {

			cc := isConnected[r][c]
			fmt.Println(r, c)
			if cc == 1 && r != c {
				al[r] = append(al[r], c)
			}
		}
	}

	count := 0
	visited := make([]bool, len(isConnected))
	fmt.Println(visited, "visited")

	var dfs func(int)
	dfs = func(n int) {
		if visited[n] {
			return
		}

		visited[n] = true

		for _, neigh := range al[n] {
			dfs(neigh)
		}
	}

	for n := range isConnected {
		if !visited[n] {
			dfs(n)
			count++
		}

	}

	return count

}

func sup() {
	isConnected := [][3]int{
		{1, 1, 0},
		{1, 1, 0},
		{0, 0, 1},
	}

	fmt.Println(findCircleNum2(isConnected))
}
