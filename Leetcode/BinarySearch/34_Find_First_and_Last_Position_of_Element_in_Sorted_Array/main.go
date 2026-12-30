package main

func searchRange(nums []int, target int) []int {
	firstOccurrence := findBound(nums, target, true)
	if firstOccurrence == -1 {
		return []int{-1, -1}
	}

	lastOccurrence := findBound(nums, target, false)
	return []int{firstOccurrence, lastOccurrence}
}

// Time Complexity: O(N), Space Complexity: O(1)
func findBound(nums []int, target int, isFirst bool) int {
	N := len(nums)
	left, right := 0, N-1

	for left <= right {
		pivot := left + (right-left)/2

		if nums[pivot] == target {
			if isFirst {
				if pivot == left || nums[pivot-1] != target {
					return pivot
				}
				right = pivot - 1
			} else {
				if pivot == right || nums[pivot+1] != target {
					return pivot
				}
				left = pivot + 1
			}
		} else if nums[pivot] > target {
			right = pivot - 1
		} else {
			left = pivot + 1
		}
	}

	return -1
}
