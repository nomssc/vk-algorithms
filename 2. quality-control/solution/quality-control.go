package solution

func QualityControl(n int, nums []int) int {
	prev := -1

	for _, v := range nums {
		if v%2 == 0 {
			prev = v
		}
	}

	return prev
}
