// Tried out making a test file instead of doing it in the same file all the time,
// i do not like this more over the other way so this will likely be the only one of its kind

package projects_test

import (
	"fmt"
	"testing"

	. "github.com/smartystreets/goconvey/convey"
)

type TestCase struct {
	Slice  []int
	Expect bool
}

func Test_canJump(t *testing.T) {
	var tests = []TestCase{
		{Slice: []int{2, 3, 1, 1, 4}, Expect: true},
		{Slice: []int{3, 2, 1, 0, 4}, Expect: false},
	}

	for _, test := range tests {
		Convey(fmt.Sprintf("Input is %+v", test.Slice), t, func() {
			So(canJump(test.Slice), ShouldEqual, test.Expect)
		})
	}
}

func canJump(s []int) bool
