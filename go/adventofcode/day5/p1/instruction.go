package p1

import (
	"fmt"
	"strconv"
	"strings"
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

		var num, err = strconv.Atoi(val)

		if err != nil {
			panic(fmt.Errorf("Unable to convert string to number\n%v", err))
		}

		if i == 0 {
			instruction.A = num
		} else {
			instruction.B = num
		}
	}

	return instruction
}

func (this Instruction) String() string {
	switch this.Op {
	case REP:
		return fmt.Sprintf("%d%s%d", this.A, this.Op, this.B)
	case DEL, OCT:
		return fmt.Sprintf(" %s ", this.Op)
	}

	return fmt.Sprintf(" %s%d", this.Op, this.A)
}
