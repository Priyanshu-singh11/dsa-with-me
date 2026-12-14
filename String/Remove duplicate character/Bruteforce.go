package main

import "fmt"

func main() {
	name := "Hello"
	var repStr []byte

	for i := 0; i < len(name); i++ {
		isHave := false
		for j := 0; j < len(repStr); j++ {
			if name[i] == repStr[j] {
				isHave = true
				break
			}
		}
		if !isHave {
			repStr = append(repStr, name[i])
		}
	}
	fmt.Println(string(repStr)) 
	fmt.Println(repStr)      
}
