package main

import "fmt"

func sumOfDistancesInTree(n int, edges [][]int) []int {
    graph := make([][]int, n)
    for _, edge := range edges {
        u, v := edge[0], edge[1]
        graph[u] = append(graph[u], v)
        graph[v] = append(graph[v], u)
    }
    
    count := make([]int, n)
    dist := make([]int, n)
    result := make([]int, n)
    
    // First DFS: calculate count and dist for subtree rooted at 0
    var dfs1 func(node, parent int)
    dfs1 = func(node, parent int) {
        count[node] = 1
        for _, child := range graph[node] {
            if child != parent {
                dfs1(child, node)
                count[node] += count[child]
                dist[node] += dist[child] + count[child]
            }
        }
    }
    
    // Second DFS: calculate result for all nodes by re-rooting
    var dfs2 func(node, parent int)
    dfs2 = func(node, parent int) {
        if parent == -1 {
            result[node] = dist[node]
        } else {
            result[node] = result[parent] - count[node] + (n - count[node])
        }
        
        for _, child := range graph[node] {
            if child != parent {
                dfs2(child, node)
            }
        }
    }
    
    dfs1(0, -1)
    dfs2(0, -1)
    
    return result
}

func main() {
    fmt.Println("=== Sum of Distances in Tree Test Cases ===")
    
    fmt.Println("\nTest 1:")
    fmt.Println("Input: n = 6, edges = [[0,1],[0,2],[2,3],[2,4],[2,5]]")
    result1 := sumOfDistancesInTree(6, [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}, {2, 5}})
    fmt.Println("Output:", result1)
    fmt.Println("Expected: [8,12,6,10,10,10]")
    
    fmt.Println("\nTest 2:")
    fmt.Println("Input: n = 1, edges = []")
    result2 := sumOfDistancesInTree(1, [][]int{})
    fmt.Println("Output:", result2)
    fmt.Println("Expected: [0]")
    
    fmt.Println("\nTest 3:")
    fmt.Println("Input: n = 2, edges = [[1,0]]")
    result3 := sumOfDistancesInTree(2, [][]int{{1, 0}})
    fmt.Println("Output:", result3)
    fmt.Println("Expected: [1,1]")
}