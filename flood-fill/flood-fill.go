package floodfill

func floodFill(image [][]int, sr int, sc int, color int) [][]int {
	start := image[sr][sc]
	var flood func(int, int)

	if start == color {
		return image
	}

	flood = func(r, c int) {
		isOut := r < 0 || r >= len(image) || c < 0 || c >= len(image[0])
		if isOut {
			return
		}

		if image[r][c] == start {
			image[r][c] = color

			flood(r-1, c) //top
			flood(r, c+1) //right
			flood(r+1, c) //bottom
			flood(r, c-1) //left
		}
	}

	flood(sr, sc)

	return image

}
