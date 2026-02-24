package minstack

type MinStack struct {
	Stack []int
	Min   []int
}

func Constructor() MinStack {
	return MinStack{}
}

func (this *MinStack) Push(val int) {
	this.Stack = append(this.Stack, val)

	if len(this.Min) == 0 {
		this.Min = append(this.Min, val)
		return
	}

	var min = this.GetMin()

	if min > val {
		min = val
	}

	this.Min = append(this.Min, min)
}

func (this *MinStack) Pop() {
	this.Stack = this.Stack[0 : len(this.Stack)-1]
	this.Min = this.Min[0 : len(this.Min)-1]
}

func (this *MinStack) Top() int {
	return this.Stack[len(this.Stack)-1]
}

func (this *MinStack) GetMin() int {
	return this.Min[len(this.Min)-1]
}
