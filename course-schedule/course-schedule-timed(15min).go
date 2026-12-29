func canFinish(numCourses int, prerequisites [][]int) bool {
	al := make(map[int][]int)
	for _, pr := range prerequisites {
		al[pr[0]] = append(al[pr[0]], pr[1])
	}

	visiting := make(map[int]struct{})
	visited := make(map[int]struct{})
	var hasCycle func(int) bool

	hasCycle = func(n int) bool {
		if _, exists := visiting[n]; exists {
			return true
		}

		if _, exists := visited[n]; exists {
			return false
		}

		visiting[n] = struct{}{}

		for _, neigh := range al[n] {
			if hasCycle(neigh) {
				return true
			}
		}

		delete(visiting, n)
		visited[n] = struct{}{}

		return false
	}

	for n := range numCourses {
		if hasCycle(n) {
			return false
		}
	}

	return true
}