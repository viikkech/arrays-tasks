package main

import "fmt"

func main() {
    var N int
    fmt.Scan(&N)
    
    array := make([]int, N)

    for i := 0; i < N; i++ {
        fmt.Scan(&array[i])
    }

    count := 0
    for i := 0; i < N; i++ {
        if array[i] > 0 {
            count++
        }
    }
    
    fmt.Println(count)
}