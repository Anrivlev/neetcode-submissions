type FreqStack struct {
	stack       [][]int
	frequencies map[int]int
}

func Constructor() FreqStack {
	return FreqStack{
		frequencies: make(map[int]int),
	}
}

func (this *FreqStack) Push(val int) {
	this.frequencies[val]++
	frequency := this.frequencies[val]
	if frequency > len(this.stack) {
		this.stack = append(this.stack, []int{})
	}
	this.stack[frequency-1] = append(this.stack[frequency-1], val)
}

func (this *FreqStack) Pop() int {
	lastRow := this.stack[len(this.stack)-1]
	value := lastRow[len(lastRow)-1]
	this.stack[len(this.stack)-1] = lastRow[:len(lastRow)-1]
	if len(this.stack[len(this.stack)-1]) == 0 {
		this.stack = this.stack[:len(this.stack)-1]
	}
	this.frequencies[value]--
	if this.frequencies[value] == 0 {
		delete(this.frequencies, value)
	}
	return value
}