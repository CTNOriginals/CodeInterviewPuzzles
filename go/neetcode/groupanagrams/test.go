package groupanagrams

import (
	"fmt"
	"leetcode_submissions/utils"
	"slices"
	"sort"
	"time"

	"github.com/TwiN/go-color"
)

type inputCase = []string
type expectCase = [][]string

type testCase struct {
	Input  inputCase
	Expect expectCase
}

var tests []testCase = []testCase{
	{
		Input: inputCase{"act", "pots", "tops", "cat", "stop", "hat"},
		Expect: expectCase{
			[]string{"hat"},
			[]string{"act", "cat"},
			[]string{"stop", "pots", "tops"},
		},
	},
	{
		Input: inputCase{"cab", "tin", "pew", "duh", "may", "ill", "buy", "bar", "max", "doc"},
		Expect: expectCase{
			[]string{"doc"},
			[]string{"max"},
			[]string{"bar"},
			[]string{"buy"},
			[]string{"ill"},
			[]string{"may"},
			[]string{"duh"},
			[]string{"pew"},
			[]string{"tin"},
			[]string{"cab"},
		},
	},
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		var startTime = time.Now()

		var result = groupAnagrams(test.Input)

		printResult(test, i, result, startTime)
	}
}

func printResult(test testCase, index int, result expectCase, startTime time.Time) {
	var isEqual = len(test.Expect) == len(result)

	var sumBytes = func(b []byte) int {
		var sum = 0

		for i, num := range b {
			sum += (int(num) * (int(num) - 96)) * (len(b) - i)
		}

		return sum
	}

	var sortCase = func(list expectCase) {
		for i := range list {
			sort.SliceStable(list[i], func(i2, j2 int) bool {
				var a = list[i][i2]
				var b = list[i][j2]

				return sumBytes([]byte(b))-sumBytes([]byte(a)) >= 0
			})
		}

		sort.SliceStable(list, func(i, j int) bool {
			var groupA = list[i]
			var groupB = list[j]

			return len(groupB)-len(groupA) >= 0
		})
	}

	sortCase(test.Expect)
	sortCase(result)

	if isEqual {
		for i, group := range test.Expect {
			if slices.Compare(group, result[i]) != 0 {
				isEqual = false
				break
			}
		}
	}

	var resultStr = utils.If(isEqual, color.InGreen(result), color.InRed(result))
	var output = fmt.Sprintf("%d: %v %s", index, test.Input, resultStr)

	utils.Duration(output, startTime)
}
