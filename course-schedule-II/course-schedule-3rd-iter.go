package coursescheduleii

import (
	"fmt"
	"slices"
)

func findOrderIII(numCourses int, prerequisites [][]int) []int {
	al := make(map[int][]int, 0)

	state := make([]int, numCourses)
	// 0 is white, not explored
	//1 is gray, visiting
	// 2 is black, finished
	res := make([]int, 0)

	for _, pr := range prerequisites {
		prereq := pr[1]
		class := pr[0]
		al[prereq] = append(al[prereq], class)
	}

	var hasCycle func(int) bool

	hasCycle = func(n int) bool {
		if state[n] == 1 {
			return true
		}

		if state[n] == 2 {
			return false
		}

		state[n] = 1

		for _, neigh := range al[n] {
			if hasCycle(neigh) {
				return true
			}
		}
		state[n] = 2
		res = append(res, n)
		return false
	}

	for n := range numCourses {
		if hasCycle(n) {
			return []int{}
		}
	}

	slices.Reverse(res)
	return res
}

func sup() {
	prerequisites := [][]int{
		{1, 0},
		{2, 0},
		{3, 1},
		{3, 2},
	}

	numCourses := 4
	fmt.Println(findOrderIII(numCourses, prerequisites))
}
