package videostitching

import (
	"cmp"
	"fmt"
	"slices"
)

func videoStitching(clips [][]int, time int) int {
	//let sort clips by start time

	slices.SortFunc(clips, func(a, b []int) int {
		aStart := a[0]
		bStart := b[0]
		return cmp.Compare(aStart, bStart)
	})

	fmt.Println(clips, "clips")

	prev := clips[0]
	res := [][]int{}
	res = append(res, prev)

	// if currTime's endTime is greater than prevTime endTime

	for i := 1; i < len(clips); i++ {
		clip := clips[i]
		currTotal := clip[1] - clip[0]
		prevTotal := prev[1] - prev[0]
		if (clip[1] > prev[1]) || currTotal > prevTotal {

			// replace prev
			prev = clip
			res = append(res, clip)
		}
	}

	// fmt.Println(res, "res")
	//ok the end time

	if res[len(res)-1][1] >= time {
		return len(res)
	} else {
		return -1
	}
}
