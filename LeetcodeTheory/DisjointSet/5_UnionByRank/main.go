package main

import "fmt"

type DSU struct {
	parent []int // Immediate parent of each vertex.
	rank   []int // For a root, the height of its tree in edges.
}

func NewDSU(size int) *DSU {
	dsu := &DSU{
		parent: make([]int, size),
		rank:   make([]int, size),
	}

	for i := range dsu.parent {
		dsu.parent[i] = i
	}

	return dsu
}

func (dsu *DSU) Find(a int) int {
	for dsu.parent[a] != a {
		a = dsu.parent[a]
	}
	return a
}

func (dsu *DSU) Union(a, b int) bool {
	rootA := dsu.Find(a)
	rootB := dsu.Find(b)

	if rootA == rootB {
		return false
	}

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

func main() {
	d := NewDSU(5)

	d.Union(0, 1)
	d.Union(2, 3)
	d.Union(0, 2)
	d.Union(0, 4)

	fmt.Println(d.Find(3))              // 0
	fmt.Println(d.parent[3])            // 2
	fmt.Println(d.Find(1) == d.Find(3)) // true
	fmt.Println(d.Union(1, 3))          // false
}
