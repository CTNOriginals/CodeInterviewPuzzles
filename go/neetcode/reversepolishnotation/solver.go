package reversepolishnotation

import (
	"fmt"
	"math"
)

func evalRPN(tokens []string) int {
	// var stack = []int{}

	for _, token := range tokens {
		if isNum(token) {
			fmt.Printf("%s: %d\n", token, toNum(token))
		}
	}

	return 0
}

func isNum(token string) bool {
	var val = rune(token[0])

	if val > 47 && val < 58 {
		return true
	}

	return false
}

func toNum(token string) int {
	var num = 0

	for i, char := range token {
		num += (int(char) - 48) * int(math.Pow10(len(token)-1-i))
	}

	return num
}
