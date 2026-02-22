package twosum

func twoSum(nums []int, target int) []int {
	for i, n1 := range nums {
		for j, n2 := range nums {
			if i == j {
				continue
			}

			if n1+n2 == target {
				return []int{i, j}
			}
		}
	}

	return []int{0, 1}
}
