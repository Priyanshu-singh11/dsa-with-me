package main

import "fmt"

func intersection(arrs ...[]int) []int {
	if len(arrs) == 0 {
		return []int{}
	}


	count := make(map[int]int)

	for i := 0; i < len(arrs); i++ {
		
		
		seen := make(map[int]bool)
		for j := 0; j < len(arrs[i]); j++ {
			if !seen[arrs[i][j]] {
				seen[arrs[i][j]] = true
				count[arrs[i][j]]++
			}
		}
	}

	var result []int
	for num, c := range count {
	
		if c == len(arrs) {
			result = append(result, num)
		}
	}
	return result
}

func main() {
	arr1 := []int{4, 6, 89, 9, 0}
	arr2 := []int{5, 8, 5, 7, 8}
	fmt.Println(intersection(arr1, arr2)) 

	arr3 := []int{4, 6, 8, 9}
	arr4 := []int{5, 8, 6, 7}
	fmt.Println(intersection(arr3, arr4)) 

	arr5 := []int{1, 2, 3, 4}
	arr6 := []int{2, 3, 5}
	arr7 := []int{2, 3, 9}
	fmt.Println(intersection(arr5, arr6, arr7))
}
