package main

import "fmt"

func checkIfPrerequisite(numCourses int, prerequisites [][]int, queries [][]int) []bool {
	al := make(map[int][]int)

	visited := make([]int, 0)

	for _, pr := range prerequisites {
		prereq := pr[0]
		class := pr[1]
		al[prereq] = append(al[prereq], class)
	}

	var dfs func(int)

	dfs = func(n int) {
		for _, neigh := range al[n] {
			dfs(neigh)
		}

		visited = append(visited, n)
	}

	for n := range numCourses {
		dfs(n) // just topo sort
	}

	fmt.Println(visited)
	return []bool{true}
}

func main() {
	nc := 6
	pr := [][]int{
		{4, 5},
		{3, 4},
		{2, 3},
		{1, 2},
		{0, 1},
	}

	q := [][]int{
		{0, 5},
	}

	fmt.Println(checkIfPrerequisite(nc, pr, q))
}

// do your approach you figured out first
//res: it doesn't work because of the indirect rule, you can be indirectly a prereq.

// func checkIfPrerequisite(numCourses int, prerequisites [][2]int, queries [][2]int) []bool {
// 	//create al first

// 	al := make(map[int]map[int]struct{})

// 	for _, pr := range prerequisites {
// 		prereq := pr[0]
// 		class := pr[1]

// 		if al[prereq] == nil {
// 			al[prereq] = make(map[int]struct{})
// 		}

// 		al[prereq][class] = struct{}{}
// 	}

// 	res := make([]bool, 0)

// 	for _, q := range queries {
// 		class := q[0]
// 		target := q[1]

// 		if _, exists := al[class][target]; exists {
// 			res = append(res, true)
// 		} else {
// 			res = append(res, false)
// 		}
// 	}

// 	return res
// }
