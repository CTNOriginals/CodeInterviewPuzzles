package jumpgame3

type Node struct {
	Index int
	Val   int
	Left  *Node
	Right *Node

	Explored bool
}

func (this *Node) reach() bool {
	if this.Explored {
		return false
	}

	this.Explored = true

	if (this.Right != nil && this.Right.Val == 0) || (this.Left != nil && this.Left.Val == 0) {
		return true
	}

	if this.Left != nil && this.Left.reach() {
		return true
	}
	if this.Right != nil && this.Right.reach() {
		return true
	}

	return false
}

func canReach(arr []int, start int) bool {
	var list = make([]*Node, len(arr))

	for i, val := range arr {
		list[i] = &Node{Index: i, Val: val}
	}

	for i, node := range list {
		if i-node.Val >= 0 {
			node.Left = list[i-node.Val]
		}
		if i+node.Val < len(arr) {
			node.Right = list[i+node.Val]
		}
	}

	return list[start].reach()
}
