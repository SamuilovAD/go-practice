package main

import "fmt"

// main runs an example with two provinces: {0, 1, 2} and {3}.
func main() {
	isConnected := [][]int{
		{1, 1, 0, 0},
		{1, 1, 1, 0},
		{0, 1, 1, 0},
		{0, 0, 0, 1},
	}
	fmt.Println(findCircleNum(isConnected)) // 2
}

// findCircleNum counts provinces by merging groups of connected cities.
// Time: O(n² + E·α(n)), where E is the number of direct connections.
// Extra space: O(n).
func findCircleNum(isConnected [][]int) int {
	n := len(isConnected)
	provinces := n

	dsu := DisjointSet{
		root: make([]int, n),
		rank: make([]int, n),
	}

	// Each city starts in its own province.
	for city := range dsu.root {
		dsu.root[city] = city
	}

	// Scan above the diagonal because each connection appears twice.
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if isConnected[i][j] == 1 && dsu.Union(i, j) {
				provinces--
			}
		}
	}

	return provinces
}

type DisjointSet struct {
	root []int
	rank []int
}

// Find returns the root of the vertex's group and shortens the path to it.
func (dsu *DisjointSet) Find(vertex int) int {
	if dsu.root[vertex] != vertex {
		dsu.root[vertex] = dsu.Find(dsu.root[vertex])
	}
	return dsu.root[vertex]
}

// Union merges two groups by rank and returns true if a merge occurred.
func (dsu *DisjointSet) Union(vertex1, vertex2 int) bool {
	root1 := dsu.Find(vertex1)
	root2 := dsu.Find(vertex2)

	if root1 == root2 {
		return false
	}

	if dsu.rank[root1] > dsu.rank[root2] {
		dsu.root[root2] = root1
	} else if dsu.rank[root2] > dsu.rank[root1] {
		dsu.root[root1] = root2
	} else {
		// Equal ranks: attach root2 and increase the rank of root1.
		dsu.root[root2] = root1
		dsu.rank[root1]++
	}

	return true
}
