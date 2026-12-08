package main

import "fmt"

func removeSpace(str string) string {
	newStr := ""
	for i := 0; i < len(str); i++ {
		if string(str[i]) != " " {
			newStr += string(str[i])
		}
	}
	return newStr
}

func main() {
	str := "hey I LOVE JS "
	result := removeSpace(str)
	fmt.Println(result) // heyILOVEJS
}
