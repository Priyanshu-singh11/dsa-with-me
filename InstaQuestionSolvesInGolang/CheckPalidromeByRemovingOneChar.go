package main

import "fmt"

func checkValidPalindrome(s string) bool {
	left := 0
	right := len(s) - 1

	for left < right {
		if s[left] != s[right] {
			return isPalindrome(s, left+1, right) || isPalindrome(s, left, right-1)
		}
		left++
		right--
	}
	return true
}

func isPalindrome(s string, l, r int) bool {
	for l < r {
		if s[l] != s[r] {
			return false
		}
		l++
		r--
	}
	return true
}

func main() {
	str1 := "status"
	str2 := "sutats"

	fmt.Println(checkValidPalindrome(str1)) 
	fmt.Println(checkValidPalindrome(str2)) 

	// Better test:
	fmt.Println(checkValidPalindrome("abca")) 
	fmt.Println(checkValidPalindrome("abc"))  
}
