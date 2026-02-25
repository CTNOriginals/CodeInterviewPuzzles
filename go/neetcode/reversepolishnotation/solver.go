package reversepolishnotation

import (
	"fmt"
	"math"
)

type Stack []int

func (this *Stack) push(val int) {
	*this = append(*this, val)
}

func (this *Stack) solve(ope string) {
	var a = (*this)[len(*this)-2]
	var b = (*this)[len(*this)-1]
	var x int = 0

	switch ope {
	case "+":
		x = a + b
	case "-":
		x = a - b
	case "*":
		x = a * b
	case "/":
		x = int(a / b)
	}

	*this = (*this)[0 : len(*this)-1]
	(*this)[len(*this)-1] = x
}

func evalRPN(tokens []string) int {
	var stack = Stack{}

	for _, token := range tokens {
		if isNum(token) {
			stack.push(toNum(token))
		} else {
			stack.solve(token)
		}

		fmt.Printf("%s: %v\n", token, stack)
	}

	return stack[len(stack)-1]
}

func isNum(token string) bool {
	return len(token) > 1 || token[0] > 47
}

func toNum(token string) int {
	var isNegative = token[0] == 45
	var num = 0

	if isNegative {
		token = token[1:]
	}

	for i, char := range token {
		num += (int(char) - 48) * int(math.Pow10(len(token)-1-i))
	}

	if isNegative {
		num *= -1
	}

	return num
}
