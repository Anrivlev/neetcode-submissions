func simplifyPath(path string) string {
	tokens := strings.Split(path, "/")
	stack := []string{}
	for _, token := range tokens {
		switch token {
		case ".":
		case " ":
		case "":
		case "..":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			stack = append(stack, token)
		}
	}
	return "/" + strings.Join(stack, "/")
}