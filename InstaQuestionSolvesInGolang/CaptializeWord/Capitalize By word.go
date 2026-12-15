package main

import (
	"fmt"
	"strings"
)

func OptimizeCapitalize(str, word string) string {
	words := strings.Split(str, " ")
	for i, w := range words {
		if w == word {
			words[i] = strings.ToUpper(w)
		}
	}
	return strings.Join(words, " ")
}

func main() {
	str := "hello this is javaScript"
	fmt.Println(OptimizeCapitalize(str, "javaScript"))
	// hello this is JAVASCRIPT

	fmt.Println(OptimizeCapitalize(str, "this"))
	
}
