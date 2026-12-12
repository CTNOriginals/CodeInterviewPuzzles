package p1

import (
	"fmt"
	"strings"
)

type Display int

func Solve(input string) int {
	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")

	var buttons = strings.Split(input, " ")
	var instructions = make([]Instruction, len(buttons))

	for i, but := range buttons {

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
		fmt.Printf("%d: %s\n%v\n", i, but, instr)
		instructions = append(instructions, instr)
	}

	return 0
}
