package jumpgame

import (
	"fmt"
	"leetcode_submissions/utils"

	"github.com/TwiN/go-color"
)

func DoTest(test TestCase, index int) {
	defer utils.Duration(utils.Track(fmt.Sprintf("TestCase %d", index)))

	var result = canJump(test.Slice)
	fmt.Printf("%+v: %s\n", test.Slice, utils.If(result == test.Expect, color.InGreen(result), color.InRed(result)))
}

func canJump(nums []int) (valid bool) {
	var list = make([]int, len(nums))

	// Avoid having to check this in every loop by making the first item here
	list[len(nums)-1] = 0

	for i := len(nums) - 2; i >= 0; i-- {
		var dist = -1
		var val = nums[i]

		var bestDist = -1
		var reach = list[i+1 : min(i+val+1, len(nums))]
		for _, child := range reach {
			if child == -1 {
				continue
			}

			if bestDist == -1 || child < bestDist {
				bestDist = child
			}
		}

		if bestDist > -1 {
			dist = bestDist + 1
		}

		list[i] = dist
	}

	return list[0] > -1
}
