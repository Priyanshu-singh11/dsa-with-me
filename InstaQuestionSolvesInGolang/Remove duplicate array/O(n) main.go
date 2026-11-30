func removeDuplicate(data []int) []int {
    seen := make(map[int]bool)
    newArr := []int{}
    for _, v := range data {
        if !seen[v] {
            seen[v] = true
            newArr = append(newArr, v)
        }
    }
    return newArr
}
