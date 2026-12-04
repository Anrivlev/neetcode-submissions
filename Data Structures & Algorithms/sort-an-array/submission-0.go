func sortArray(nums []int) []int {
	if len(nums) == 0 {
		return nums
	}
	return _sort(nums)
}

func _sort(nums []int) []int {
	if len(nums) < 2 {
		return nums
	}
	if len(nums) == 2 {
		if nums[0] > nums[1] {
			nums[0], nums[1] = nums[1], nums[0]
		}
		return nums
	}
	center := len(nums) / 2
	return _merge(_sort(nums[:center]), _sort(nums[center:]))
}

func _merge(nums1 []int, nums2 []int) []int {
	i, l, r := 0, 0, 0
	merged := make([]int, len(nums1)+len(nums2))
	for l < len(nums1) && r < len(nums2) {
		if nums1[l] > nums2[r] {
			merged[i] = nums2[r]
			r++
		} else {
			merged[i] = nums1[l]
			l++
		}
		i++
	}
	for l < len(nums1) {
		merged[i] = nums1[l]
		i++
		l++
	}
	for r < len(nums2) {
		merged[i] = nums2[r]
		i++
		r++
	}
	return merged
}