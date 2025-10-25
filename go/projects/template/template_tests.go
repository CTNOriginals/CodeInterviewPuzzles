package template

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"
)

type testCase struct {
	Input  []int
	Expect []int
}

var tests []testCase = []testCase{}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		// Call main function
		_ = test // remove this

		utils.Duration(fmt.Sprintf("TestCase %d", i), startTime)
	}
}
