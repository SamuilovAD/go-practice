package main

import "fmt"

func main() {
	nums := []int{1, 3, 5, 6}
	fmt.Println(searchInsert(nums, 5)) // 2: target found
	fmt.Println(searchInsert(nums, 2)) // 1: insert in the middle
	fmt.Println(searchInsert(nums, 0)) // 0: insert at the beginning
	fmt.Println(searchInsert(nums, 7)) // 4: insert at the end
	fmt.Println(searchInsert(nil, 3))  // 0: empty slice
}

// Time: O(log n). Auxiliary space: O(1).
func searchInsert(nums []int, target int) int {
	left, right := 0, len(nums)-1
	for left <= right {
		pivot := left + (right-left)/2
		if nums[pivot] < target {
			left = pivot + 1
		} else {
			right = pivot - 1
		}
	}

	return left
}
