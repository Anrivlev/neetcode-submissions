type StockInfo struct {
	price    int
	dayCount int
}

type StockSpanner struct {
	stack []StockInfo
}

func Constructor() StockSpanner {
	return StockSpanner{}
}

func (this *StockSpanner) Next(price int) int {
	if len(this.stack) == 0 {
		this.stack = append(this.stack, StockInfo{
			price:    price,
			dayCount: 1,
		})
		return 1
	}
	dayCount := 1
	for len(this.stack) > 0 {
		prev := this.stack[len(this.stack)-1]
		if prev.price > price {
			break
		} else {
			dayCount += prev.dayCount
		}
		this.stack = this.stack[:len(this.stack)-1]
	}
	this.stack = append(this.stack, StockInfo{
		price:    price,
		dayCount: dayCount,
	})
	return dayCount
}