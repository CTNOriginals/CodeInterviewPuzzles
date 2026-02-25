package singlylinkedlist

type LinkedList []int

func NewLinkedList() *LinkedList {
	var list = make(LinkedList, 0)
	return &list
}

func (ll LinkedList) validIndex(index int) bool {
	return index > len(ll)-1
}

func (ll LinkedList) Get(index int) int {
	if ll.validIndex(index) {
		return -1
	}

	return ll[index]
}

func (ll *LinkedList) InsertHead(val int) {
	*ll = append([]int{val}, *ll...)
}

func (ll *LinkedList) InsertTail(val int) {
	*ll = append(*ll, val)
}

func (ll *LinkedList) Remove(index int) bool {
	if ll.validIndex(index) {
		return false
	}

	*ll = append((*ll)[:index], (*ll)[index+1:]...)

	return true
}

func (ll *LinkedList) GetValues() []int {
	return *ll
}
