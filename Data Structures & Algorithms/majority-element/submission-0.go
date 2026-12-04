
func majorityElement(nums []int) int {
	frequencies := make(map[int]int)
	for _, num := range nums {
		frequencies[num]++
	}
	max := 0
	var maxNum int
	for num, count := range frequencies {
		if count > max {
			max = count
			maxNum = num
		}
	}
	return maxNum
}