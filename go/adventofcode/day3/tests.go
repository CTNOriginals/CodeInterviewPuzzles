package day3

import adventofcode "leetcode_submissions/adventofcode"

var tests = adventofcode.TestParts{
	adventofcode.P1: []adventofcode.TestCase{
		{
			Input: `#...#
.....
.....
.....
#...#`,
			Expect: 1,
		},
		// 		{
		// 			Input: `#.###
		// .##.#
		// ##.##
		// .#.#.
		// .##.#`,
		// 			Expect: 1,
		// 		},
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
