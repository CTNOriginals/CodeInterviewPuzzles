package day3

import (
	adventofcode "leetcode_submissions/adventofcode"
	"strings"
)

func inputStringer(input string) string {
	input = strings.Join(strings.Split(input, ""), " ")
	return "\n " + input + "\n"
}

var tests = adventofcode.TestParts{
	adventofcode.P1: []adventofcode.TestCase{
		{
			Input: `#...#
.....
.....
.....
#...#`,
			Expect:   1,
			Stringer: inputStringer,
		},
		{
			Input: `#.###
.##.#
##.##
.#.#.
.##.#`,
			Expect:   1,
			Stringer: inputStringer,
		},
		// 		{
		// 			Input: `#..#
		// .##.
		// .##.
		// #..#`,
		// 			Expect: 2,
		// 		},
		// 		{
		// 			Input: `#.#.#
		// .....
		// #.#.#
		// .....
		// #.#.#`,
		// 			Expect: 5,
		// 		},
		// 		{
		// 			Input: `
		// #####
		// #####
		// #####
		// #####
		// #####`,
		// 			Expect: 30,
		// 		},
	},
	adventofcode.P2: []adventofcode.TestCase{
		{
			Input:  ``,
			Expect: 0,
		},
	},
}
