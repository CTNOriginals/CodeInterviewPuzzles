package adventofcode

type Part int

const (
	P1 Part = iota
	P2
)

type Input = string
type Output = int

type FnSolver = func(input Input) Output
type PartSolver = map[Part]FnSolver
type FnPart = func(part Part)

type Entry struct {
	Name  string
	Test  FnPart
	Cases TestParts
	Solve FnPart
}
