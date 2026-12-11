package solution

func MinDifference(n int, nums []int) []int {
	res := make([]int, 2)
	res[0], res[1] = nums[0], nums[1]

	min := abs(nums[0], nums[1])

	for i, j := 0, 1; j < n; j++ {
		eq := abs(nums[i], nums[j])

		if eq < min {
			res[0], res[1] = nums[i], nums[j]
			break
		}

		i++
	}

	return res
}

func abs(i, j int) int {
	if i >= j {
		return i - j
	} else {
		return j - i
	}
}
