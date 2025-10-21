package projects

import "fmt"

func TestRemoveDuplicates() {
	var tests = [][]int{
		{0, 1, 2, 3, 4, 5},
		{0, 1, 1, 1, 1, 1, 2, 2, 3, 4, 5},
		{0, 1, 1, 2, 3, 3, 3, 4, 5, 5},
		{0, 1, 1, 4, 5, 5},
	}

	for _, test := range tests {
		var buf = fmt.Sprintf("%v", test)
		var count = removeDuplicates(test)
		fmt.Printf("%s\n%d\n%v\n\n", buf, count, test[:count])
	}
}

func contains(list []int, item int) bool {
	for _, num := range list {
		if num == item {
			return true
		}
	}

	return false
}

func removeDuplicates(nums []int) int {
	var seen []int

	for _, num := range nums {
		if !contains(seen, num) {
			seen = append(seen, num)
			continue
		}
	}

	copy(nums, seen)

	return len(seen)
}

// func TestRemoveDuplicates() {
// 	var tests = [][]int{
// 		{0, 1, 2, 3, 4, 5},
// 		{0, 1, 1, 1, 1, 1, 2, 2, 3, 4, 5},
// 		{0, 1, 1, 2, 3, 3, 3, 4, 5, 5},
// 		{0, 1, 1, 4, 5, 5},
// 	}

// 	for _, test := range tests {
// 		var buf = fmt.Sprintf("%v", test)
// 		var count = removeDuplicates(test)
// 		fmt.Printf("%s\n%d\n%v\n\n", buf, count, test[:count])
// 	}
// }
// func contains(list []int, item int) bool {
// 	for _, num := range list {
// 		if num == item {
// 			return true
// 		}
// 	}

// 	return false
// }

// func removeDuplicates(nums []int) int {
// 	var dupRanges [][2]int
// 	var seen []int

// 	for i, num := range nums {
// 		if !contains(seen, num) {
// 			seen = append(seen, num)
// 			continue
// 		}

// 		if len(dupRanges) > 0 && nums[dupRanges[len(dupRanges)-1][0]] == num {
// 			dupRanges[len(dupRanges)-1][1] = i
// 		} else {
// 			dupRanges = append(dupRanges, [2]int{i, i})
// 		}
// 	}

// 	var removed = 0
// 	for _, pos := range dupRanges {
// 		nums = append(nums[0:pos[0]-removed], nums[pos[1]+1-removed:]...)
// 		removed += pos[1] - pos[0] + 1
// 	}

// 	return len(nums)
// }
