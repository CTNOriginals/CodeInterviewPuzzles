package reversepolishnotation

import (
	"strconv"
)

func evalRPN(tokens []string) int {
	var stack = make([]int, 0)

	for _, token := range tokens {
		var len = len(stack)

		switch token {
		case "+":
			stack = append(stack[:len-2], stack[len-2]+stack[len-1])
		case "-":
			stack = append(stack[:len-2], stack[len-2]-stack[len-1])
		case "*":
			stack = append(stack[:len-2], stack[len-2]*stack[len-1])
		case "/":
			stack = append(stack[:len-2], stack[len-2]/stack[len-1])
		default:
			var num, _ = strconv.Atoi(token)
			stack = append(stack, num)
		}

		// fmt.Printf("%s: %v\n", token, stack)
	}

	return stack[0]
}
