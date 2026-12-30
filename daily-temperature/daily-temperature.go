package dailytemperature

func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))

	incrMStack := []int{0} // we're tracking the positions, which we could use to find the values

	for i := 1; i < len(temperatures); i++ {
		// we ask ourselves if currElement is greater than whats in our stack
		for len(incrMStack) > 0 && temperatures[i] > temperatures[incrMStack[len(incrMStack)-1]] {
			const prevElIndex = incrMStack[len(incrMStack)-1]
			incrMStack[:len(incrMStack)-1]
			res[prevElIndex] = i - prevElIndex
		}

		incrMStack = append(incrMStack, i)

	}

	return res

}
