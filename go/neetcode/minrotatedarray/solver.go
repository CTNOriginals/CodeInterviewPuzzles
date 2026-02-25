package minrotatedarray

import (
	"fmt"
)

func findMin(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}

	var lo = 0
	var hi = len(nums) - 1
	var best = nums[(lo+hi)/2]

	for lo < hi {
		var mid = (lo + hi) / 2
		fmt.Printf("%d : %d : %d = %d\n", lo, mid, hi, nums[mid])

		if nums[mid] < best {
			best = nums[mid]
		}

		if mid < len(nums)-1 && nums[mid+1] >= best {
			hi = mid
		} else {
			lo = mid
		}
	}

	return best
}
