package main

import (
	"fmt"
	"leetcode_submissions/projects"
	"time"

	"github.com/TwiN/go-color"
)

func main() {
	fmt.Printf("\n---- Start %s ----\n", color.Colorize(color.Green, time.Now().Format(time.TimeOnly)))

	// projects.TestXor()
	// projects.TestAlternatingBits()
	// projects.TestReverseBits()
	// projects.TestSubstring()
	// projects.TestRemoveDuplicates()
	projects.Test_JumpGame()
}
