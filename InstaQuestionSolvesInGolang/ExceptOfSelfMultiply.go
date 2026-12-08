package main

import "fmt"

func OptimizedMultiplyExceptSelf(arr []int) []int {
	total := 1
	for _, elem := range arr {
		total *= elem
	}
	result := make([]int, len(arr))
	for i, elem := range arr {
		result[i] = total / elem
	}
	return result
}



func MultiplyExceptSelf(arr []int) []int {
	newArr := []int{}
	for i := 0; i < len(arr); i++ {
		sum := 1
		for j := 0; j < len(arr); j++ {
			if i != j {
				sum *= arr[j]
			}
		}
		newArr = append(newArr, sum)
	}
	return newArr
}

func main() {
	arr := []int{1, 4, 5, 6, 7}

	result := OptimizedMultiplyExceptSelf(arr)
	fmt.Println(result) // [840 210 168 140 120]

	res := MultiplyExceptSelf(arr)
	fmt.Println(res) // [840 210 168 140 120]
}
