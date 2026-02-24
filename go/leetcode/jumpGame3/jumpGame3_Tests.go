package jumpgame3

/* 1306. Jump Game III
Given an array of non-negative integers arr, you are initially positioned at start index of the array.
When you are at index i, you can jump to i + arr[i] or i - arr[i], check if you can reach any index with value 0.

Notice that you can not jump outside of the array at any time.

Example 1:

Input: arr = [4,2,3,0,3,1,2], start = 5
Output: true
Explanation:
All possible ways to reach at index 3 with value 0 are:
index 5 -> index 4 -> index 1 -> index 3
index 5 -> index 6 -> index 4 -> index 1 -> index 3
Example 2:

Input: arr = [4,2,3,0,3,1,2], start = 0
Output: true
Explanation:
One possible way to reach at index 3 with value 0 is:
index 0 -> index 4 -> index 1 -> index 3
Example 3:

Input: arr = [3,0,2,1,2], start = 2
Output: false
Explanation: There is no way to reach at index 1 with value 0.
*/

import (
	"fmt"
	"leetcode_submissions/utils"

	"github.com/TwiN/go-color"
)

type testCase struct {
	Slice  []int
	Start  int
	Expect bool
}

func Test_JumpGame3() {
	defer utils.Duration(utils.Track("Total Time"))

	var tests = []testCase{
		{[]int{0}, 0, true},
		{[]int{0, 1}, 1, true},
		{[]int{1, 0, 1}, 0, true},
		{[]int{4, 2, 3, 0, 3, 1, 2}, 0, true},
		{[]int{4, 2, 3, 0, 3, 1, 2}, 5, true},
		{[]int{3, 0, 2, 1, 2}, 0, false},
		{[]int{1, 1, 1}, 1, false},
	}

	for i, test := range tests {
		doTest(test, i)
	}
}

func doTest(test testCase, index int) {
	defer utils.Duration(utils.Track(fmt.Sprintf("TestCase %d", index)))

	var result = canReach(test.Slice, test.Start)
	fmt.Printf("%+v (%d): %s\n", test.Slice, test.Start, utils.If(result == test.Expect, color.InGreen(result), color.InRed(result)))
}
