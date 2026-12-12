package p1

type Operation int

const (
	ADD Operation = iota
	MUL
	DIV
	REP
	OCT
	DEL
)

func (this Operation) String() string {
	return []string{
		"ADD",
		"MUL",
		"DIV",
		"REP",
		"OCT",
		"DEL",
	}[this]
}
