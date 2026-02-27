package utils

import (
	"fmt"
	"strings"
	"time"
)

func Track(msg string) (string, time.Time) {
	return msg, time.Now()
}

func Duration(msg string, start time.Time, suffix ...string) {
	var t = time.Since(start)
	fmt.Printf("%s: %v\n%s", msg, t.Round(time.Nanosecond), strings.Join(suffix, ""))
}
