func sortedSquares(nums []int) []int {
    n := len(nums)
    left := 0
    right := n-1
    k := n-1
    ans := make([]int,n)
    for left<=right{
        leftSq := nums[left]*nums[left]
        rightSq := nums[right]*nums[right]
        if leftSq>rightSq{
            ans[k] = leftSq
            left += 1
        }else{
            ans[k] = rightSq
            right -= 1
        }
        k--
    }
    return ans
}
