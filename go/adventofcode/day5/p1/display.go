package p1

type Display int

func (this *Display) ADD(inst Instruction) {
	for num := inst.A; num > 0; num /= 10 {
		*this *= 10
	}

	*this += Display(inst.A)
}
func (this *Display) MUL(inst Instruction) {
	*this *= Display(inst.A)
}
func (this *Display) DIV(inst Instruction) {
	*this /= Display(inst.A)
}
func (this *Display) REP(inst Instruction) {

}
func (this *Display) OCT(inst Instruction) {

}
func (this *Display) DEL(inst Instruction) {
	*this /= 10
}

var DisplayCommands = map[Operation]func(this *Display, inst Instruction){
	ADD: (*Display).ADD,
	MUL: (*Display).MUL,
	DIV: (*Display).DIV,
	REP: (*Display).REP,
	OCT: (*Display).OCT,
	DEL: (*Display).DEL,
}

func (this *Display) Execute(inst Instruction) {
	DisplayCommands[inst.Op](this, inst)
}
