package main

import "fmt"

func maxProductOfTwoElementOptimize(arr []int) int {
	largest := 0
	secondLargest := 0

	for i := 0; i < len(arr); i++ {
		if arr[i] > largest {
			secondLargest = largest
			largest = arr[i]
		} else if arr[i] > secondLargest {
			secondLargest = arr[i]
		}
	}

	return (largest - 1) * (secondLargest - 1)
}

func main() {
	arr := []int{3, 7, 2, 9, 5}
	ans := maxProductOfTwoElementOptimize(arr)
	fmt.Println(ans) 
}
