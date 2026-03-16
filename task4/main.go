package main

import "fmt"

func main() {
    var N int
    fmt.Scan(&N)
    
    array := make([]int, N)

    for i := 0; i < N; i++ {
        fmt.Scan(&array[i])
    }

    for i := 0; i < N; i += 2 {
        fmt.Printf("%d ", array[i])
    }
}