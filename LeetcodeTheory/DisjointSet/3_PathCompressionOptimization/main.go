package main

import "fmt"

// NewDsPathCompression Constructor: Time O(N)
// Find: Time O(logN)
// Union: Time O(logN)
// Connected: Time O(logN)
func main() {
	ds := NewDsPathCompression(6)
	ds.Union(0, 1)
	ds.Union(1, 2)
	ds.Union(3, 4)
	fmt.Println(ds.Connected(0, 2)) // true
	fmt.Println(ds.Connected(0, 4)) // false
	ds.Union(2, 4)
	fmt.Println(ds.Connected(0, 4)) // true
	fmt.Println(ds.root)            // [0 0 0 0 0 5]
}

type DS struct {
	root []int
}

func NewDsPathCompression(size int) *DS {
	ds := DS{}
	for i := 0; i < size; i++ {
		ds.root[i] = i
	}
	return &ds
}

func (ds *DS) Find(vertex int) int {
	if ds.root[vertex] != vertex {
		ds.root[vertex] = ds.Find(ds.root[vertex])
	}
	return ds.root[vertex]
}

func (ds *DS) Union(vertex1, vertex2 int) {
	root1 := ds.Find(vertex1)
	root2 := ds.Find(vertex2)
	if root1 != root2 {
		ds.root[vertex2] = root1
	}
}

func (ds *DS) Connected(vertex1, vertex2 int) bool {
	return ds.Find(vertex1) == ds.Find(vertex2)
}
