import "slices"

func findClosestElements(arr []int, k int, x int) []int {
	slices.Sort(arr)
	left := 0
	right := k
	for right < len(arr) {
		if arr[right] == arr[left] || isCloser(arr[right], arr[left], x) {
			left++
			right++
		} else {
			break
		}
	}
	return arr[left:right]
}

func isCloser(a, b int, x int) bool {
	dist1 := distance(a, x)
	dist2 := distance(b, x)
	if dist1 == dist2 {
		return a < b
	}
	return dist1 < dist2
}

func distance(x, y int) int {
	dist := x - y
	if dist < 0 {
		return -dist
	}
	return dist
}