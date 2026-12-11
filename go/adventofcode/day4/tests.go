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

var otherCases = []adventofcode.TestCase{
	{
		Input:    `v`,
		Expect:   1,
		Stringer: inputStringer,
	},
	{
		Input:    `rgby`,
		Expect:   4,
		Stringer: inputStringer,
	},
	{
		Input:    `rgbrg`,
		Expect:   3,
		Stringer: inputStringer,
	},
	{
		Input:    `rgbor`,
		Expect:   4,
		Stringer: inputStringer,
	},
	{
		Input:    `b?b?g?`,
		Expect:   3,
		Stringer: inputStringer,
	},
	{
		Input:    `?o??y??o`,
		Expect:   2,
		Stringer: inputStringer,
	},
	{
		Input:    `rgrrgr?`,
		Expect:   3,
		Stringer: inputStringer,
	},
	{
		Input:    `y??y??g`,
		Expect:   4,
		Stringer: inputStringer,
	},
	{
		Input:    `????????`,
		Expect:   1,
		Stringer: inputStringer,
	},
	{
		Input:    `gg?gg?gg?gb`,
		Expect:   8,
		Stringer: inputStringer,
	},
	{
		Input: `v
rgby
rgbrg
rgbor
b?b?g?
?o??y??o
rgrrgr?
y??y??g
????????
gg?gg?gg?gb`,
		Expect:   33,
		Stringer: inputStringer,
	},
}

var edgecases = []adventofcode.TestCase{
	// 	{
	// 		Input:    `???goyo`,
	// 		Expect:   4,
	// 		Stringer: inputStringer,
	// 	},
	// 	{
	// 		Input:    `???yoro`,
	// 		Expect:   4,
	// 		Stringer: inputStringer,
	// 	},
	// 	{
	// 		Input:    `ry?rryr`,
	// 		Expect:   4,
	// 		Stringer: inputStringer,
	// 	},
	// 	{
	// 		Input:    `or??oroo`,
	// 		Expect:   4,
	// 		Stringer: inputStringer,
	// 	},
	// 	{
	// 		Input:    `yo??yoyy`,
	// 		Expect:   4,
	// 		Stringer: inputStringer,
	// 	},
	// 	{
	// 		Input: `rg
	// `,
	// 		Expect: 2,
	// 	},
}

var tests = adventofcode.TestParts{
	adventofcode.P1: append([]adventofcode.TestCase{
		// {
		// 	Input:    `?rv`,
		// 	Expect:   2,
		// 	Stringer: inputStringer,
		// },
		{
			Input:    `o??v???y`,
			Expect:   5,
			Stringer: inputStringer,
		},
		// {
		// 	Input:    `rgbrgbrgbr`,
		// 	Expect:   3,
		// 	Stringer: inputStringer,
		// },
		// {
		// 	Input:    `ovgr??yb`,
		// 	Expect:   8,
		// 	Stringer: inputStringer,
		// },

		// 		{
		// 			Input: `??bg?v??
		// ??b?????
		// ???`,
		// 			Expect:   6,
		// 			Stringer: inputStringer,
		// 		},
		// {
		// 	Input:    `01?110`,
		// 	Expect:   3,
		// 	Stringer: inputStringer,
		// },
		// {
		// 	Input:  data,
		// 	Expect: 7000,
		// 	Stringer: func(input adventofcode.Input) string {
		// 		// return strings.Join(strings.Split(string(input), "\n"), " -- ")
		// 		return ""
		// 	},
		// },
	}, edgecases...),
	adventofcode.P2: []adventofcode.TestCase{
		// 		{
		// 			Input: `v
		// rgbrgbr
		// o??v???y`,
		// 			Expect:   1,
		// 			Stringer: inputStringer,
		// 		},
		{
			Input:  data,
			Expect: 7000,
			Stringer: func(input adventofcode.Input) string {
				// return strings.Join(strings.Split(string(input), "\n"), " -- ")
				return ""
			},
		},
	},
}
