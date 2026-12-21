package isbipartite

func isBipartite(graph [][]int) bool {

	colors := make([]int, len(graph))

	var isB func(int, int) bool
	isB = func(n int, color int) bool {
		// we found an incorrect bipartite color, so it is not a bipartite graph
		if colors[n] != color && colors[n] != 0 {
			return false
		}

		// used for quick break, the color matches what its supposed to be
		if colors[n] == color {
			return true
		}

		colors[n] = color

		for _, neigh := range graph[n] {
			if !isB(neigh, -color) {
				return false
			}
		}

		return true
	}

	for n := range len(graph) {
		if colors[n] == 0 && !isB(n, 1) {
			return false
		}
	}

	return true
}
