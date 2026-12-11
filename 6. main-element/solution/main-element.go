package solution

func MainElement(elements []int, n int) int {
	if n == 0 {
		return -1
	}

	seen := make(map[int]int)

	for _, element := range elements {
		seen[element]++
	}

	for element, count := range seen {
		if count > n/2 {
			return element
		}
	}

	return -1
}
