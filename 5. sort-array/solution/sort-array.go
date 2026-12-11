package solution

func QuickSort(low int, high int, nums []int) {
	if low >= high {
		return
	}

	pivot := nums[high]

	i, j := low, low

	for j < high {
		if nums[j] < pivot {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
		j++
	}

	nums[i], nums[j] = nums[j], nums[i]

	QuickSort(low, i-1, nums)
	QuickSort(i+1, high, nums)
}
