package main

import "fmt"

func main() {
	numbers := []int{1, 2, 4, 6, 10}
	target := 8

	fmt.Println(twoSum(numbers, target)) // [2 4], because 2 + 6 = 8.
}

// Time: O(n), where n is the number of elements.
// Extra space: O(1).
func twoSum(numbers []int, target int) []int {
	low, high := 0, len(numbers)-1

	for low < high {
		sum := numbers[low] + numbers[high]

		if sum == target {
			return []int{low + 1, high + 1}
		} else if sum < target {
			low++
		} else {
			high--
		}
	}

	return []int{-1, -1}
}
