package findduplicatenum

func findDuplicate(nums []int) int {
	var m = map[int]int{}

	for i, num := range nums {
		if _, exists := m[num]; exists {
			return num
		}

		m[num] = i
	}

	return 0
}
