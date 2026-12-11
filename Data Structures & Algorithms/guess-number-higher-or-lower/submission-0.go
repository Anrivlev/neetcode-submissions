func guessNumber(n int) int {
	l, r := 1, n+1
	for l < r {
		m := l + (r-l)/2
		guessResult := guess(m)
		switch guessResult {
		case 0:
			return m
		case 1:
			l = m + 1
		case -1:
			r = m - 1
		}
	}
	return l
}