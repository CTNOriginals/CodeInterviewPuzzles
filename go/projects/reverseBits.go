package projects

import (
	"fmt"
)

func TestReverseBits() {
	// fmt.Printf("%08b %d\n%08b %d\n\n", 0b00100101, 0b00100101, bits.Reverse8(0b100101), bits.Reverse8(0b100101))

	var tests = [2][]int{{43261596, 964176192}, {2147483644, 1073741822}}
	// var tests = [][2]int{{0b00100101, 0b10100100}}

	for _, test := range tests {
		var in = test[0]
		var expect = test[1]
		var out = reverseBits(in)
		print("\n")
		fmt.Printf("%32b (%d)\n%32b (%d)\n%32b (%d)\n\n", in, in, out, out, expect, expect)
	}
}

func intPow(n, m int) int {
	if m == 0 {
		return 1
	}

	if m == 1 {
		return n
	}

	result := n
	for i := 2; i <= m; i++ {
		result *= n
	}
	return result
}

// func reverseBits(n int) int {
// 	var x = n
// 	var out int = n

// 	for i := 0; i < 6; i++ {
// 		var b = x & 0b1
// 		x = x >> 1

// 		var buf = out
// 		var place = intPow(2, i)
// 		out &= b * place
// 		fmt.Printf("%d | %d^%d(%d) = %b (%d)\n", buf, b, i, place, out, out)
// 	}

// 	return out
// }

const m0 = 0x5555555555555555 // 01010101 ...
const m1 = 0x3333333333333333 // 00110011 ...
const m2 = 0x0f0f0f0f0f0f0f0f // 00001111 ...
const m3 = 0x00ff00ff00ff00ff // etc.

func reverseBytes(x uint32) uint32 {
	const m = 1<<32 - 1
	x = x>>8&(m3&m) | x&(m3&m)<<8
	return x>>16 | x<<16
}

func reverseBits(n int) int {
	const m = 1<<32 - 1
	n = n>>1&(m0&m) | n&(m0&m)<<1
	n = n>>2&(m1&m) | n&(m1&m)<<2
	n = n>>4&(m2&m) | n&(m2&m)<<4
	return int(reverseBytes(uint32(n)))
}
