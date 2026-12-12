package p1

import (
	"fmt"
	"strings"
)

type Display int

func Solve(input string) int {
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")

	var parts = strings.Split(input, " ")
	var buttons = make(Buttons, len(parts))

	for i, but := range parts {
		var op Operation = ADD

		switch {
		case but[0] == '*':
			op = MUL
		case but[0] == '/':
			op = DIV
		case but[0] == 'o':
			op = OCT
		case but[0] == 'b':
			op = DEL
		case strings.Contains(but, "->"):
			op = REP
		}

		var instr = NewInstruction(op, but)
		fmt.Printf("%v\n", instr)
		buttons[i] = instr
	}

	var comb = buttons.Combinations()

	fmt.Printf("\n%s\n", comb)

	return len(comb)
}
