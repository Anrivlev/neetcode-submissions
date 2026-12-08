func minSubArrayLen(target int, nums []int) int {
	left := 0
	right := 0
	currentSum := 0
	minLength := math.MaxInt
	for right < len(nums) {
		currentSum += nums[right]
		if currentSum >= target {
			for left < right && currentSum-nums[left] >= target {
				currentSum -= nums[left]
				left++
			}
			length := right - left + 1
			if length < minLength {
				fmt.Println(left, right, nums[left:right+1], currentSum)
				minLength = length
			}
		}
		right++
	}
	if minLength > len(nums) {
		return 0
	}
	return minLength
}