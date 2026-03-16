package main

import "fmt"

func main() {
    var workArray [10]uint8
    
    for i := 0; i < 10; i++ {
        fmt.Scan(&workArray[i])
    }

    var a, b, c, d, e, f int
    fmt.Scan(&a, &b, &c, &d, &e, &f)

    workArray[a], workArray[b] = workArray[b], workArray[a]
    workArray[c], workArray[d] = workArray[d], workArray[c]
    workArray[e], workArray[f] = workArray[f], workArray[e]

    for i := 0; i < 10; i++ {
        fmt.Printf("%d ", workArray[i])
    }
}