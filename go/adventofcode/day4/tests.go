package day4

import (
	adventofcode "leetcode_submissions/adventofcode"
	"strings"
)

func inputStringer(input string) string {
	input = strings.Join(strings.Split(input, ""), " ")

	var lines = strings.Split(input, "\n")
	if len(lines) > 1 {
		return "\n " + input + "\n"
	}

	return input
}

var tests = adventofcode.TestParts{
	adventofcode.P1: []adventofcode.TestCase{
		// 		{
		// 			Input:    `?rv`,
		// 			Expect:   2,
		// 			Stringer: inputStringer,
		// 		},
		// 		{
		// 			Input:    `o??v???y`,
		// 			Expect:   5,
		// 			Stringer: inputStringer,
		// 		},
		// 		{
		// 			Input:    `rgbrgbrgbr`,
		// 			Expect:   3,
		// 			Stringer: inputStringer,
		// 		},
		// {
		// 	Input:    `ovgr??yb`,
		// 	Expect:   3,
		// 	Stringer: inputStringer,
		// },

		// 		{
		// 			Input: `??bg?v??
		// ??b?????
		// ???`,
		// 			Expect:   6,
		// 			Stringer: inputStringer,
		// 		},
		{
			Input:    `011?01`,
			Expect:   3,
			Stringer: inputStringer,
		},
	},
	adventofcode.P2: []adventofcode.TestCase{
		{
			Input:  "",
			Expect: 0,
		},
	},
}
