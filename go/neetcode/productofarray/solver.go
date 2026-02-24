package productofarray

func productExceptSelf(nums []int) []int {
	var prod = nums[0]
	for i, num := range nums {
		if i == 0 {
			continue
		}

		prod *= num
	}

	return []int{}
}
