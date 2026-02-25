package minrotatedarray

import "fmt"

func search(nums []int, target int) int {
	var lo = 0
	var hi = len(nums)

	for lo < hi {
		var mid = (lo + hi) / 2
		fmt.Printf("%d : %d : %d = %d\n", lo, mid, hi, nums[mid])

		if nums[mid] == target {
			return mid
		}

		if nums[mid] > target {
			hi = mid
		} else {
			lo = mid + 1
		}
	}

	return -1
}
