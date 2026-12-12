package main

import "fmt"

func subtractMatrix(arr1, arr2 [][]int) interface{} {
	var tempArr [][]int

	if len(arr2) != len(arr1) {
		return "Not a valid matrix "
	}

	for i := 0; i < len(arr1); i++ {
		var matrix []int
		for j := 0; j < len(arr1[i]); j++ {
			if len(arr2[i]) != len(arr1[i]) {
				return "Not a valid matrix "
			}
			sub := arr1[i][j] - arr2[i][j]
			matrix = append(matrix, sub)
		}
		tempArr = append(tempArr, matrix)
	}
	return tempArr
}

func main() {
	arr1 := [][]int{
		{7, 8, 9},
		{6, 7, 8},
		{1, 4, 6},
	}
	arr2 := [][]int{
		{7, 8, 9},
		{6, 7, 8},
		{1, 4, 6},
	}

	result := subtractMatrix(arr1, arr2)
	fmt.Println(result)
}
