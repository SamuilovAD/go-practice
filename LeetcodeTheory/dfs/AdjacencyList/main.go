package main

import "fmt"

func main() {
	graph := [][]int{
		{1, 2},    // 0
		{0, 3, 4}, // 1
		{0, 5},    // 2
		{1},       // 3
		{1},       // 4
		{2},       // 5
	}
	visited := make([]bool, len(graph))
	for vertex := 0; vertex < len(graph); vertex++ {
		if !visited[vertex] {
			dfs(graph, vertex, visited)
		}
	}
}

func dfs(graph [][]int, vertex int, visited []bool) {
	visited[vertex] = true
	fmt.Print(vertex, " ")
	for _, neighbor := range graph[vertex] {
		if !visited[neighbor] {
			dfs(graph, neighbor, visited)
		}
	}
}
