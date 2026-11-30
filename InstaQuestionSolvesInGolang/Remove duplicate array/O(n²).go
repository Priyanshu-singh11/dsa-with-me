package main

import "fmt"

func removeDuplicate(data []int) []int {
    if len(data) == 0 {
        return []int{}
    }
    newArr := []int{}
    for i := 0; i <= len(data)-1; i++ {
        isFound := false
        for j := 0; j <= len(newArr)-1; j++ {
            if data[i] == newArr[j] {
                isFound = true
                break
            }
        }
        if !isFound {
            newArr = append(newArr, data[i])
        }
    }
    return newArr
}

func main() {
    arr := []int{2, 2, 4, 3, 6, 6, 6, 2, 2, 2}
    result := removeDuplicate(arr)
    fmt.Println(result) // [2 4 3 6]
}
