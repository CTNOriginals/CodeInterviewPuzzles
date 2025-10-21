package projects

import "fmt"

func TestAlternatingBits() {
	var tests = []int{0b010, 0b101, 0b1101, 0b10010, 0b01011, 0b10100, 0b1010101, 0b0101010}

	for _, test := range tests {
		fmt.Printf("%d(%b): %t\n", test, test, hasAlternatingBits(test))
	}
}

func hasAlternatingBits(n int) bool {
	var by = fmt.Sprintf("%b", n)

	var prev = by[0]

	for i := 1; i < len(by); i++ {
		var bit = by[i]

		if bit == prev {
			return false
		}

		prev = bit
	}

	return true
}
