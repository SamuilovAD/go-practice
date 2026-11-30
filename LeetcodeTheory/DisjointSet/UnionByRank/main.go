package main

import "fmt"

func main() {
	d := NewDSU(5)

	d.Union(0, 1) // Root 0 reaches rank 1.
	d.Union(2, 3) // Root 2 reaches rank 1.
	d.Union(0, 2) // Root 2 joins root 0, which reaches rank 2.
	d.Union(0, 4) // Root 0 stays at rank 2.

	fmt.Println(d.Find(1) == d.Find(3)) // true
	fmt.Println(d.Union(1, 3))          // false
}

type DSU struct {
	parent []int // [vertice] = root vertice
	rank   []int // [vertice] = how many steps u need to reach the root
}

func NewDSU(size int) *DSU {
	dsu := &DSU{
		parent: make([]int, size),
		rank:   make([]int, size),
	}
	for i, _ := range dsu.parent {
		dsu.parent[i] = i
	}

	return dsu
}

// Find the root
func (dsu *DSU) Find(a int) int {
	if dsu.parent[a] != a {
		dsu.parent[a] = dsu.Find(dsu.parent[a]) // recursively find a root with compression
	}
	return dsu.parent[a]
}

func (dsu *DSU) Union(a, b int) bool {
	rootA := dsu.Find(a)
	rootB := dsu.Find(b)
	if rootA == rootB {
		return false // vertices already have the same parent
	}
	// A is alone (rank 0). D points to C, and C points to B (rank 2).
	// Correct: attach A under B. D still reaches B in 2 steps: D -> C -> B.
	// Wrong: attach B under A. D now needs 3 steps: D -> C -> B -> A.
	if dsu.rank[rootA] < dsu.rank[rootB] {
		dsu.parent[rootA] = rootB
	} else {
		dsu.parent[rootB] = rootA
	}
	if dsu.rank[rootA] == dsu.rank[rootB] {
		dsu.rank[rootA]++
	}
	return true
}
