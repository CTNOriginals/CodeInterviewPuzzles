package day5

import adventofcode "leetcode_submissions/adventofcode"

var part1 = []adventofcode.TestCase{
	// {
	// 	Input:  "[1]",
	// 	Expect: 123,
	// },
	// {
	// 	Input:  "[1] [*2]",
	// 	Expect: 172,
	// },
	// {
	// 	Input:  "[1] [*2] [/3]",
	// 	Expect: 175,
	// },
	// {
	// 	// duplicate buttons, each value counted once: 0, 5, 55, 555
	// 	Input:  `[5] [5]`,
	// 	Expect: 615,
	// },
	// {
	// 	// no button can get the display away from 0
	// 	Input:  `[bksp] [/3] [*5] [oct]`,
	// 	Expect: 0,
	// },
	// {
	// 	// replacing digits works on the starting 0: 0, 8, 24, 72
	// 	Input:  `[0->8] [*3]`,
	// 	Expect: 104,
	// },
	{
		// multi-digit append, and bksp takes off only one digit
		Input:  `[12] [bksp]`,
		Expect: 122670,
	},
	// {
	// 	// oct of 8 is 10, *0 goes back to 0, bksp on one digit gives 0
	// 	Input:  `[8] [oct] [bksp] [*0]`,
	// 	Expect: 1245,
	// },
}

var tests = adventofcode.TestParts{
	adventofcode.P1: part1,
	adventofcode.P2: []adventofcode.TestCase{
		{
			Input:  "",
			Expect: 0,
		},
	},
}
