package singlylinkedlist

type Node struct {
	Val  int
	Next *Node
}

func NewNode(val int) *Node {
	return &Node{
		Val: val,
	}
}

type LinkedList struct {
	Head   *Node
	Length int
}

func NewLinkedList() *LinkedList {
	return &LinkedList{}
}

func (this *LinkedList) validIndex(index int) bool {
	return index > this.Length-1
}

func (this *LinkedList) getNode(index int) *Node {
	if this.validIndex(index) {
		return nil
	}

	var node = this.Head
	for range index {
		node = node.Next
	}

	return node
}

func (this *LinkedList) Get(index int) int {
	if this.validIndex(index) {
		return -1
	}

	return this.getNode(index).Val
}

func (this *LinkedList) InsertHead(val int) {
	if this.Head == nil {
		this.Head = NewNode(val)
		this.Length += 1
		return
	}

	var node = NewNode(val)

	node.Next = this.Head
	this.Head = node

	this.Length += 1
}

func (this *LinkedList) InsertTail(val int) {
	var node = NewNode(val)

	if this.Length == 0 {
		this.Head = node
		this.Length += 1
		return
	}

	var tail = this.getNode(this.Length - 1)

	tail.Next = node

	this.Length += 1
}

func (this *LinkedList) Remove(index int) bool {
	if this.validIndex(index) {
		return false
	}

	if index == 0 {
		this.Head = this.Head.Next
	} else {
		var node = this.getNode(index - 1)

		if index == this.Length-1 {
			node.Next = nil
		} else {
			node.Next = node.Next.Next
		}
	}

	this.Length -= 1

	return true
}

func (this *LinkedList) GetValues() []int {
	var values = make([]int, this.Length)

	for i := range this.Length {
		values[i] = this.Get(i)
	}

	return values
}
