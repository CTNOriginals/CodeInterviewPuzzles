package p1

import (
	"fmt"
	"strings"
)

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

		buttons[i] = NewInstruction(op, but)
	}

	var combos = buttons.Combinations()
	// fmt.Printf("\n%s\n", combos)

	var numbers = make(map[int]Buttons)
	var sum = 0

	for _, buttons := range combos {
		var display = Display(0)
		for _, inst := range buttons {
			display.Execute(inst)
		}

		fmt.Printf("%d: %s\n", display, buttons)

		if _, exists := numbers[int(display)]; !exists {
			sum += int(display)
			numbers[int(display)] = buttons
		}
	}

	return sum
}
