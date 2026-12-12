package p1

import (
	"fmt"
	"strconv"
	"strings"
)

type Display int

type Operation int

const (
	ADD Operation = iota
	MUL
	DIV
	REP
	OCT
	DEL
)

type Instruction struct {
	Op Operation
	A  int
	B  int
}

func NewInstruction(op Operation, button string) Instruction {
	var instruction = Instruction{
		Op: op,
	}

	var a string
	var b string

	switch op {
	case ADD:
		a = button
	case MUL, DIV:
		a = button[1:]
	case REP:
		var split = strings.Split(button, "->")
		a = split[0]
		b = split[1]
	}

	for i, val := range []string{a, b} {
		if len(val) == 0 {
			continue
		}

		var field = &instruction.A
		if i > 0 {
			field = &instruction.B
		}

		var err error
		*field, err = strconv.Atoi(val)

		if err != nil {
			panic(fmt.Errorf("Unable to convert string to number\n%v", err))
		}
	}

	return instruction
}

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
