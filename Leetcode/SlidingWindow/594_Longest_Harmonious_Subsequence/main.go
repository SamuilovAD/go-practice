package main

import (
	"fmt"
	"sort"
)

// Time: O(n log n) for sorting and O(n) for the sliding window.
// Auxiliary space: O(log n) including the sorting stack.
// The sliding window itself uses O(1) extra space.
func findLHS(nums []int) int {
	sort.Ints(nums)

	left, lhsLength := 0, 0
	for right, num := range nums {
		for num-nums[left] > 1 {
			left++
		}

		if num-nums[left] == 1 {
			lhsLength = max(lhsLength, right-left+1)
		}
	}

	return lhsLength
}

func main() {
	fmt.Println(findLHS([]int{1, 3, 2, 2, 5, 2, 3, 7})) // 5
	fmt.Println(findLHS([]int{1, 1, 3, 4}))             // 2
	fmt.Println(findLHS([]int{1, 1, 1, 1}))             // 0
}
