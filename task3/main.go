package main

import "fmt"

func main() {
    array := [5]int{}

    for i := 0; i < 5; i++ {
        fmt.Scan(&array[i])
    }

    max := array[0]
    for i := 1; i < 5; i++ {
        if array[i] > max {
            max = array[i]
        }
    }
    
    fmt.Println(max)
}