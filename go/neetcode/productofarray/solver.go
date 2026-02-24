package productofarray

func productExceptSelf(nums []int) []int {
	var result = make([]int, len(nums))

	for i := range nums {
		result[i] = 1

		for j, num := range nums {
			if j == i {
				continue
			}

			result[i] *= num
		}
	}

	return result
}
