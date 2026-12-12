func rotate(nums []int, k int)  {
    n := len(nums)
    if n==0{
        return 
    }
    k = k%n
    if k==0{
        return 
    }
    reverse(nums,0,n-1)
    reverse(nums,0,k-1)
    reverse(nums,k,n-1)
}

func reverse(arr []int,l int,r int){
    for l<r{
        arr[l],arr[r] = arr[r],arr[l]
        l++
        r--
    }
}
