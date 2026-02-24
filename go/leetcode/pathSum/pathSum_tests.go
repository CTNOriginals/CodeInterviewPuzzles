package pathsum

import (
	"fmt"
	"leetcode_submissions/utils"
	"strings"
	"time"

	"github.com/TwiN/go-color"
)

const nilI int = -1001

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func (this TreeNode) String() string {
	return fmt.Sprint(this.Val)
}

func (this TreeNode) RenderTree(depth int) string {
	// fmt.Printf("%d: [%t %t]\n", this.Val, this.Left != nil, this.Right != nil)

	var left string = "nil"
	var right string = "nil"

	if this.Left != nil {
		left = this.Left.RenderTree(depth + 1)
	}
	if this.Right != nil {
		right = this.Right.RenderTree(depth + 1)
	}

	if left == "nil" && right == "nil" {
		return this.String()
	}

	curIndent := strings.Repeat("_", depth)
	indent := strings.Repeat("_", depth+1)

	return fmt.Sprintf("%d: [\n%s%s\n%s%s\n%s]", this.Val, indent, left, indent, right, curIndent)
}

type testCase struct {
	Tree   []int
	Sum    int
	Expect bool
}

var tests []testCase = []testCase{
	{
		[]int{5, 4, 8, 11, nilI, 13, 4, 7, 2, nilI, nilI, nilI, 1},
		22,
		true,
	},
	{
		[]int{1, 2, 3},
		5,
		false,
	},
}

func ArrayToTree(arr []int) *TreeNode {
	layers := [][]*TreeNode{make([]*TreeNode, 1)}

	fmt.Printf("%v\n", arr)

	leaves := 1
	current := 0
	for i, num := range arr {
		layers[len(layers)-1][current] = &TreeNode{Val: num, Left: nil, Right: nil}

		current++
		if current == leaves {
			current = 0
			leaves *= 2
			if len(arr)-1 == i {
				break
			}
			layers = append(layers, make([]*TreeNode, min(leaves, len(arr[i:])-1)))
		}
	}

	for i := len(layers) - 1; i >= 0; i-- {
		layer := layers[i]
		// fmt.Printf("%d: %v\n", i, layer)

		if i == len(layers)-1 {
			continue
		}

		prev := layers[i+1]

		for j, node := range layer {
			if node.Val == nilI {
				continue
			}

			prevI := j * 2

			if prevI > len(prev)-1 {
				continue
			}
			node.Left = utils.If(prev[prevI].Val != nilI, prev[prevI], nil)

			if prevI+1 > len(prev)-1 {
				continue
			}
			node.Right = utils.If(prev[prevI+1].Val != nilI, prev[prevI+1], nil)
		}
	}

	fmt.Printf("%s\n", layers[0][0].RenderTree(0))

	return layers[0][0]
}

func Test() {
	defer utils.Duration(utils.Track("Total Time"))

	for i, test := range tests {
		startTime := time.Now()

		ret := hasPathSum(ArrayToTree(test.Tree), test.Sum)
		fmt.Printf("TestCase %d (%d):\n%s\n", i, test.Sum, utils.If(
			ret == test.Expect,
			color.InGreen(ret),
			color.InRed(ret),
		))

		utils.Duration("", startTime)
	}
}
