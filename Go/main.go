package main

import (
	"fmt"
	"leetcode_submissions/projects"
	"time"

	"github.com/TwiN/go-color"
)

var done = 0

func main() {
	fmt.Printf("\n---- Start %s ----\n", color.Colorize(color.Green, time.Now().Format(time.TimeOnly)))

	// projects.TestXor()
	// projects.TestAlternatingBits()
	// projects.TestReverseBits()
	// projects.TestSubstring()
	// projects.TestRemoveDuplicates()
	projects.Test_JumpGame()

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
