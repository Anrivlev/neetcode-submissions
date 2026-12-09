type MyStack struct {
	queue list.List
}

func Constructor() MyStack {
	return MyStack{}
}

func (this *MyStack) Push(x int) {
	end := this.queue.PushBack(x)
	for elem := this.queue.Front(); elem != end; elem = this.queue.Front() {
		this.queue.PushBack(elem.Value)
		this.queue.Remove(elem)
	}
}

func (this *MyStack) Pop() int {
	front := this.queue.Front()
	this.queue.Remove(front)
	return front.Value.(int)
}

func (this *MyStack) Top() int {
	front := this.queue.Front()
	return front.Value.(int)
}

func (this *MyStack) Empty() bool {
	return this.queue.Len() == 0
}