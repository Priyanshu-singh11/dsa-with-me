package main

import "fmt"

func maxProductOfTwoElement(arr []int) int {
	maxProduct := 0
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			product := (arr[i] - 1) * (arr[j] - 1)
			if product > maxProduct {
				maxProduct = product
			}
		}
	}
	return maxProduct
}

func main() {
	arr := []int{3, 4, 5, 2}
	res := maxProductOfTwoElement(arr)
	fmt.Println(res) 
}
