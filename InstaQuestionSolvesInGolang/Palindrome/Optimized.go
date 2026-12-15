package main

import "fmt"

func OptimizedPalindromeChecker(str string) bool {
	left := 0
	right := len(str) - 1

	for left < right {
		if str[left] != str[right] {
			return false
		}
		left++
		right--
	}
	return true
}

func main() {
	fmt.Println(OptimizedPalindromeChecker("madam")) // true
	fmt.Println(OptimizedPalindromeChecker("abca"))  // false
	fmt.Println(OptimizedPalindromeChecker("hello")) // false
	fmt.Println(OptimizedPalindromeChecker("racecar")) // true
}
