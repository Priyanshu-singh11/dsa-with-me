
package main

import "fmt"

func flatArray(list []any) []any {
    newArr := []any{}
    for _, item := range list {
        if inner, ok := item.([]any); ok {
            newArr = append(newArr, flatArray(inner)...)
        } else {
            newArr = append(newArr, item)
        }
    }
    return newArr
}

func main() {
    arr := []any{1, []any{2, []any{3, 4}}, 5, []any{6}}
    result := flatArray(arr)
    fmt.Println(result) // [1 2 3 4 5 6]
}
