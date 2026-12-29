package main

import "fmt"

func main() {
	// Example 1: Path exists
	n := 3
	edges := [][]int{{0, 1}, {1, 2}, {2, 0}}

	fmt.Println(validPath(n, edges, 0, 2)) // true

	// Example 2: Disconnected graph
	n = 6
	edges = [][]int{{0, 1}, {0, 2}, {3, 5}, {5, 4}, {4, 3}}

	fmt.Println(validPath(n, edges, 0, 5)) // false

	// Example 3: Path exists after exploring dead ends
	n = 6
	edges = [][]int{{0, 1}, {0, 2}, {1, 3}, {1, 4}, {2, 5}}

	fmt.Println(validPath(n, edges, 0, 5)) // true

	// Example 4: Source equals destination
	fmt.Println(validPath(1, [][]int{}, 0, 0)) // true
}

// Time Complexity: O(V + E)
// - Building the adjacency list: O(V + E)
// - DFS traversal: O(V + E)
//
// Space Complexity: O(V + E)
// - Adjacency list: O(V + E)
// - Visited slice: O(V)
// - Recursion call stack: O(V) in the worst case
//
// V - number of vertices
// E - number of edges
func validPath(n int, edges [][]int, source int, destination int) bool {
	graph := make([][]int, n)

	// Build an adjacency list for an undirected graph
	for _, edge := range edges {
		u, v := edge[0], edge[1]

		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	visited := make([]bool, n)

	return dfs(graph, source, destination, visited)
}

func dfs(graph [][]int, vertex, destination int, visited []bool) bool {
	// Base case: destination reached
	if vertex == destination {
		return true
	}

	// Mark the current vertex as visited
	visited[vertex] = true

	// Explore all unvisited neighbors
	for _, neighbor := range graph[vertex] {
		if !visited[neighbor] {
			if dfs(graph, neighbor, destination, visited) {
				return true
			}
		}
	}

	// No path found through this vertex
	return false
}
