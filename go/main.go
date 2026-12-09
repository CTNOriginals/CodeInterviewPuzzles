package main

import (
	"fmt"
	"leetcode_submissions/adventofcode"
	"os"
	"time"

	"github.com/TwiN/go-color"
)

var done = 0

func main() {
	fmt.Printf("\n---- Start %s ----\n", color.Colorize(color.Green, time.Now().Format(time.TimeOnly)))

	var args = os.Args[1:]

	adventofcode.ParseArgs(args)

	// projects.TestXor()
	// projects.TestAlternatingBits()
	// projects.TestReverseBits()
	// projects.TestSubstring()
	// projects.TestRemoveDuplicates()
	// jumpgame.Test_JumpGame()
	// jumpgame3.Test_JumpGame3()
	// sudoku.Test()
	// pathsum.Test()

	// validanagram.Test()
	// twosum.Test()
	// topkelements.Test()
	// encodedecode.Test()
	// validpalendrome.Test()
	// validsudoku.Test()
	// groupanagrams.Test()
	// productofarray.Test()
	// minstack.Test()
	// reversepolishnotation.Test()
	// binarysearch.Test()
	// minrotatedarray.Test()
	// singlylinkedlist.Test()
	// minwindow.Test()
	// findduplicatenum.Test()

	// top3mult.Test()
	// top3multP2.Test()
	// day2.PartOne()
	// colordistance.PartTwo()

	// var x = 0b000010110
	// var y = 0b000010101

	// fmt.Printf("  %09b\n  %09b\n\n& %09b\n| %09b\n^&%09b\n", x, y, x&y, x|y, x^y&x)

	// go goer("foo")
	// go goer("bar")

	// for done != 2 {
	// 	// time.Sleep(time.Millisecond * 100)
	// }
	// print("Done")
}

// func goer(prefix string) {
// 	fmt.Printf("%s: \n", prefix)
// 	for i := range 100 {
// 		fmt.Printf("%s: %d\n", prefix, i)
// 		time.Sleep(time.Millisecond * time.Duration(rand.Intn(100)))
// 	}

// 	done++
// }
