package validanagram

import (
	"fmt"
	"leetcode_submissions/utils"
	"time"

	"github.com/TwiN/go-color"
)

type testCase struct {
	Input  [2]string
	Expect bool
}

var tests []testCase = []testCase{
	{
		Input:  [2]string{"racecar", "carrace"},
		Expect: true,
	},
	{
		Input:  [2]string{"jar", "jam"},
		Expect: false,
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = isAnagram(test.Input[0], test.Input[1])

		utils.Duration(fmt.Sprintf("%d: %v %s", i, test.Input, utils.If(result == test.Expect, color.InGreen(result), color.InRed(result))), startTime)
	}
}
