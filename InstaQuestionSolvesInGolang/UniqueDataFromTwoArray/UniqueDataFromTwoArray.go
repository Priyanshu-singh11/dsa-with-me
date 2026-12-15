package main

import "fmt"

func commonNumberArray(arrs ...[]int) []int {
	var newArr []int

	for i := 0; i < len(arrs); i++ {
		for j := 0; j < len(arrs[i]); j++ {
			isHave := false
			for k := 0; k < len(newArr); k++ {
				if newArr[k] == arrs[i][j] {
					isHave = true
				}
			}
			if !isHave {
				newArr = append(newArr, arrs[i][j])
			}
		}
	}
	return newArr
}

func main() {
	arr1 := []int{4, 6, 89, 9, 0}
	arr2 := []int{5, 8, 5, 7, 8}

	res := commonNumberArray(arr1, arr2)
	fmt.Println(res) 
}
