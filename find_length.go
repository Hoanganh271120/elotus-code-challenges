package main

import "fmt"

func findLength(nums1 []int, nums2 []int) int {
    m, n := len(nums1), len(nums2)
    dp := make([][]int, m+1)
    for i := range dp {
        dp[i] = make([]int, n+1)
    }
    
    maxLen := 0
    for i := 1; i <= m; i++ {
        for j := 1; j <= n; j++ {
            if nums1[i-1] == nums2[j-1] {
                dp[i][j] = dp[i-1][j-1] + 1
                if dp[i][j] > maxLen {
                    maxLen = dp[i][j]
                }
            }
        }
    }
    
    return maxLen
}

func main() {
    fmt.Println("=== Maximum Length of Repeated Subarray Test Cases ===")
    
    fmt.Println("\nTest 1:")
    fmt.Println("Input: nums1 = [1,2,3,2,1], nums2 = [3,2,1,4,7]")
    fmt.Println("Output:", findLength([]int{1, 2, 3, 2, 1}, []int{3, 2, 1, 4, 7}))
    fmt.Println("Expected: 3")
    
    fmt.Println("\nTest 2:")
    fmt.Println("Input: nums1 = [0,0,0,0,0], nums2 = [0,0,0,0,0]")
    fmt.Println("Output:", findLength([]int{0, 0, 0, 0, 0}, []int{0, 0, 0, 0, 0}))
    fmt.Println("Expected: 5")
}