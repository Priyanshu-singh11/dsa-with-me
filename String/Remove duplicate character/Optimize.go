package main

import "fmt"

func main() {
	name := "Hello"
	seen := make(map[byte]bool)
	var repStr []byte

	for i := 0; i < len(name); i++ {
		if !seen[name[i]] {
			seen[name[i]] = true
			repStr = append(repStr, name[i])
		}
	}
	fmt.Println(string(repStr)) 
}
