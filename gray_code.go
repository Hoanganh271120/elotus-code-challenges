package main

import "fmt"

func grayCode(n int) []int {
    size := 1 << n
    result := make([]int, size)
    
    for i := 0; i < size; i++ {
        result[i] = i ^ (i >> 1)
    }
    
    return result
}

func main() {
    fmt.Println("=== Gray Code Test Cases ===")
    
    fmt.Println("\nTest 1 (n=1):", grayCode(1))
    
    fmt.Println("\nTest 2 (n=2):", grayCode(2))
    
    fmt.Println("\nTest 3 (n=3):", grayCode(3))
}