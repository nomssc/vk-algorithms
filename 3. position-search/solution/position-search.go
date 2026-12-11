package solution

func PositionSearch(n int, nums []int, target int) int {
	left := 0
	right := n - 1

	for left <= right {
		middle := left + (right-left)/2

		if nums[middle] == target {
			return middle
		}

		if nums[middle] < target {
			left = middle + 1
		} else {
			right = middle - 1
		}
	}

	return left
}
