package utils

import (
	"fmt"
	"time"
)

func Track(msg string) (string, time.Time) {
	return msg, time.Now()
}

func Duration(msg string, start time.Time) {
	var t = time.Since(start)
	fmt.Printf("%s: %v\n\n", msg, t.Round(time.Microsecond))
}
