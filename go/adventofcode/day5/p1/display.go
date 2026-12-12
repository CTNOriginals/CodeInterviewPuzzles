package p1

type Display int

func (this *Display) ADD(inst Instruction) {

}
func (this *Display) MUL(inst Instruction) {

}
func (this *Display) DIV(inst Instruction) {

}
func (this *Display) REP(inst Instruction) {

}
func (this *Display) OCT(inst Instruction) {

}
func (this *Display) DEL(inst Instruction) {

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
