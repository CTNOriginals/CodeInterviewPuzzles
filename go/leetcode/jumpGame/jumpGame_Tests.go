package jumpgame

type TestCase struct {
	Slice  []int
	Expect bool
}

func Test_JumpGame() {
	var tests = []TestCase{
		{Slice: []int{0}, Expect: true},
		{Slice: []int{0, 1}, Expect: false},
		// {Slice: []int{1, 1, 1}, Expect: true},
		// {Slice: []int{2, 0, 0}, Expect: true},
		// {Slice: []int{2, 5, 0, 0}, Expect: true},
		// {Slice: []int{3, 2, 4, 2, 0}, Expect: true},
		// {Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		// {Slice: []int{3, 2, 1, 0, 4}, Expect: false},
		// {Slice: []int{4, 3, 2, 1, 0, 0}, Expect: true},
		// {Slice: []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0}, Expect: false},
		{
			Slice:  []int{30, 29, 28, 27, 26, 25, 24, 23, 22, 21, 20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 0, 0},
			Expect: false,
		},
	}

	for i, test := range tests {
		DoTest(test, i)
	}
}
