package main

import "fmt"

func Anagram(str1, str2 string) string {
	if len(str1) != len(str2) {
		return "NOT ANAGRAM"
	}

	count := make(map[byte]int)


	for i := 0; i < len(str1); i++ {
		count[str1[i]]++
	}

	
	for i := 0; i < len(str2); i++ {
		count[str2[i]]--
		if count[str2[i]] < 0 {
			return "NOT ANAGRAM"
		}
	}
	return "ANAGRAM"
}

func main() {
	fmt.Println(Anagram("caure", "rauce"))
	fmt.Println(Anagram("aa", "ab"))       
	fmt.Println(Anagram("listen", "silent")) 
}
