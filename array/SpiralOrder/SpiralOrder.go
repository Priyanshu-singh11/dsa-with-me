func spiralOrder(matrix [][]int) []int {
    m,n := len(matrix),len(matrix[0])
    srow,scol := 0,0
    erow,ecol := m-1,n-1
    
    arr := []int{}
    
   for srow<=erow && scol<=ecol{
        //Top
    for i:=scol;i<=ecol;i++{
        arr = append(arr,matrix[srow][i])
    }
    
    //Right
     for j:=srow+1;j<=erow;j++{
        arr = append(arr,matrix[j][ecol])
    }
    
    //Bottom
    for k:=ecol-1;k>=scol;k--{
        if srow==erow{
            break
        }
        arr = append(arr,matrix[erow][k])
    }
    
    //left
    for l:=erow-1;l>=srow+1;l--{
        if scol==ecol{
            break
        }
        arr = append(arr,matrix[l][scol])
        
    }
    
    srow++
    scol++
    erow--
    ecol--
   }
   return arr
}
