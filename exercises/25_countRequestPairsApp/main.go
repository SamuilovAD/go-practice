package main

import "fmt"

//### Count Request Pairs
//
//You are given a slice `A` containing only `0`s and `1`s. A `0` represents a successful request, and a `1` represents a failed request.
//
//Write a function that returns the number of pairs of indices `(i, j)` such that `i < j`, `A[i] == 0`, and `A[j] == 1`. If the number of pairs exceeds `1,000,000,000`, return `-1`.
//
//```go
//func Solution(A []int) int {
//    // Write your solution here.
//}
//```
//
//For `A = []int{0, 1, 0, 1, 1}`, the answer is **5**. The successful request at index `0` is followed by three failed requests, and the successful request at index `2` is followed by two.
//
//| Input | Expected result |
//|---|---:|
//| `[0, 1, 0, 1, 1]` | `5` |
//| `[0, 0, 1, 1]` | `4` |
//| `[1, 1, 0, 0]` | `0` |
//| `[]` | `0` |
//
//The slice can contain up to `100,000` elements. Aim for `O(N)` time and `O(1)` extra space.

func main() {
	fmt.Println(Solution([]int{0, 1, 0, 1, 1}))
	fmt.Println(Solution([]int{0, 0, 1, 1}))
	fmt.Println(Solution([]int{1, 1, 0, 0}))
	fmt.Println(Solution([]int{}))
}

func Solution(A []int) int {
	pairsCounter := 0
	if len(A) == 0 {
		return pairsCounter
	}
	for slowPointer := 0; slowPointer < len(A); slowPointer++ {
		for fastPointer := slowPointer + 1; fastPointer < len(A); fastPointer++ {
			if A[slowPointer] == 1 {
				break
			}
			if A[slowPointer] == 0 && A[fastPointer] == 1 {
				pairsCounter++
			}
		}
	}
	return pairsCounter
}
