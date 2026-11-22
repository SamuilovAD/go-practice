package main

import "fmt"

func main() {
	fmt.Println(insert([][]int{{1, 3}, {6, 9}}, []int{2, 7}))
	// Output: [[1 9]]

	fmt.Println(insert([][]int{{1, 2}}, []int{5, 6}))
	// Output: [[1 2] [5 6]]

	fmt.Println(insert(nil, []int{5, 6}))
	// Output: [[5 6]]
}

// Time: O(n), where n is the number of intervals.
// Auxiliary space: O(n), excluding the returned slice.
func insert(intervals [][]int, newInterval []int) [][]int {
	if len(intervals) == 0 {
		return [][]int{newInterval}
	}

	left, right := 0, len(intervals)-1
	target := newInterval[0]

	for left <= right {
		pivot := left + (right-left)/2
		if intervals[pivot][0] < target {
			left = pivot + 1
		} else {
			right = pivot - 1
		}
	}

	result := make([][]int, 0)
	result = append(result, intervals[:left]...)
	result = append(result, newInterval)
	result = append(result, intervals[left:]...)

	finalResult := make([][]int, 0)
	for _, interval := range result {
		if len(finalResult) == 0 || finalResult[len(finalResult)-1][1] < interval[0] {
			finalResult = append(finalResult, interval)
		} else {
			if finalResult[len(finalResult)-1][1] < interval[1] {
				finalResult[len(finalResult)-1][1] = interval[1]
			}
		}
	}

	return finalResult
}
