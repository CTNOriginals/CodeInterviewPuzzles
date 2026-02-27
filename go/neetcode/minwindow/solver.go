package minwindow

import (
	"fmt"
	"slices"
	"strings"
)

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

func (this Lexer) AtEnd() bool {
	return this.Pos == len(this.Content)-1
}

func (this Lexer) Length() int {
	return this.Pos - this.Origin
}

func (this *Lexer) Advance() bool {
	if this.AtEnd() {
		return false
	}

	this.Pos += 1

	return true
}

func (this *Lexer) Backup() bool {
	if this.Pos <= this.Origin {
		return false
	}

	this.Pos -= 1

	return true
}

func (this *Lexer) Read() (char rune, atEnd bool) {
	return this.Peek(), this.Advance()
}

func (this *Lexer) ReadUntil(fn func(char rune) (stop bool)) (success bool) {
	var char = this.Peek()

	for !fn(char) {
		if !this.Advance() {
			return false
		}

		char = this.Peek()
	}

	return true
}

func (this *Lexer) Reset() {
	this.Pos = this.Origin
}

func (this *Lexer) Collapse() {
	this.Origin = this.Pos
}

func (this Lexer) Stream() []rune {
	return this.Content[this.Origin : this.Pos+1]
}

func (this Lexer) Highlight() string {
	var invert = []rune("\x1b[7m")
	var reset = []rune("\x1b[0m")

	var content []rune = make([]rune, len(this.Content))
	copy(content, this.Content)
	content = slices.Insert(content, this.Pos+1, reset...)
	content = slices.Insert(content, this.Origin, invert...)

	return string(content)
}

func minWindow(s string, t string) string {
	var lexer = NewLexer(s)
	var subList = make([][]rune, 0)

	if len(s) < len(t) {
		return ""
	}

	var target = []rune(t)

step:
	for lexer.Origin < len(lexer.Content) {
		if !goToNext(lexer, target) {
			fmt.Printf("Lexer end: %s\n", lexer.Highlight())

			if lexer.AtEnd() { // bugged
				break
			}

			target = []rune(t)
			lexer.Reset()

			if !lexer.Advance() {
				break
			}

			continue
		}

		if lexer.Length() > 0 {
			lexer.Collapse()
		}

		for {
			printState(lexer, target)
			target = removeCharFromTarget(lexer, target)

			if len(target) == 0 {
				subList = append(subList, lexer.Stream())
				break
			}

			if !goToNext(lexer, target) {
				break step
			}
		}
	}

	var min = 1000
	var best = -1

	for i, sub := range subList {
		fmt.Printf("%v\n", string(sub))

		if len(sub) >= min {
			continue
		}

		best = i
		min = len(sub)
	}

	if best == -1 {
		return ""
	}

	return string(subList[best])
}

func goToNext(lexer *Lexer, target []rune) (success bool) {
	success = lexer.ReadUntil(func(char rune) (stop bool) {
		// println(string(char), string(target))
		return strings.ContainsRune(string(target), char)
	})

	return success
}

func removeCharFromTarget(lexer *Lexer, target []rune) []rune {
	var char = lexer.Peek()
	var ti = slices.Index(target, char)
	return append(target[:ti], target[ti+1:]...)
}

func printState(lexer *Lexer, target []rune) {
	fmt.Printf(
		"%d:%d = %s (%v) (%v)\n",
		lexer.Origin,
		lexer.Pos,
		lexer.Highlight(),
		string(lexer.Stream()),
		string(target),
	)
}
