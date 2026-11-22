package main

import "fmt"

func main() {
	fmt.Println(canJump([]int{2, 3, 1, 1, 4})) // true
	fmt.Println(canJump([]int{2, 1, 0, 5, 0})) // false
	fmt.Println(canJump([]int{0}))             // true
}

// Time: O(n) in the worst case.
// Auxiliary space: O(1).
func canJump(nums []int) bool {
	farthest := 0
	for i, jump := range nums {
		if i > farthest {
			return false
		}
		farthest = max(farthest, i+jump)
		if farthest >= len(nums)-1 {
			return true
		}
	}

	return false
}
