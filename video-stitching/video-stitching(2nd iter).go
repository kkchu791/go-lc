package videostitching

import (
	"cmp"
	"fmt"
	"slices"
)

func videoStitching2(clips [][]int, time int) int {
	//let sort clips by start time

	slices.SortFunc(clips, func(a, b []int) int {
		aStart := a[0]
		bStart := b[0]
		return cmp.Compare(aStart, bStart)
	})

	fmt.Println(clips, "clips")

	count := 0
	end := 0
	far := 0

	for end < time {
		for _, clip := range clips {
			if clip[0] > end {
				break
			}
			far = max(far, clip[1])
		}
		if end == far {
			return -1
		}
		end = far
		count++
	}

}
