package minwindow

type Lexer struct {
	Origin int
	Pos    int

	Content []rune
}

func NewLexer(content string) *Lexer {
	return &Lexer{
		Content: []rune(content),
	}
}

func (this Lexer) Peek() rune {
	return this.Content[this.Pos]
}

func (this *Lexer) Advance() bool {
	if this.Pos == len(this.Content)-1 {
		return false
	}

	this.Pos += 1

	return true
}

func (this *Lexer) Read() (char rune, atEnd bool) {
	return this.Peek(), this.Advance()
}

func (this *Lexer) Reset() {
	this.Pos = this.Origin
}

func (this *Lexer) Collapse() {
	this.Origin = this.Pos
}

func minWindow(s string, t string) string {
	return ""
}
