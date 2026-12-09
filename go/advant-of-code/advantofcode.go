package advantofcode

type Part int

const (
	P1 Part = iota
	P2
)

type Input = string
type Output = int

type FnSolver = func(input Input) Output
type PartSolver = map[Part]FnSolver
