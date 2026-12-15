func palindromeChecker(str string) bool {
	left := 0
	right := len(str) - 1
	newStr := ""
	for right >= left {
		newStr += string(str[right])
		right--
	}
	return newStr == str
}
