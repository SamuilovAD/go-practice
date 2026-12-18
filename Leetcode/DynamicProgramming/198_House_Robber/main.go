package main

import "fmt"

func main() {
	fmt.Println(robRecursion([]int{1, 2, 3, 1}))   // Expected: 4
	fmt.Println(robDP([]int{2, 7, 9, 3, 1}))       // Expected: 12
	fmt.Println(robRecursion([]int{10, 1, 1, 10})) // Expected: 20
	fmt.Println(robRecursion([]int{0, 0, 0, 0}))   // Expected: 0
	fmt.Println(robRecursion([]int{5}))            // Expected: 5
	fmt.Println(robRecursion([]int{}))             // Expected: 0
}

// Time Complexity: O(n) — single pass through the array.
// Space Complexity: O(1) — only two DP states are stored.
func robDP(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	// Base case initializations.
	robNextPlusOne := 0
	robNext := nums[n-1]
	for i := n - 2; i >= 0; i-- {
		// Choose between skipping and robbing the current house.
		current := max(robNext, robNextPlusOne+nums[i])
		// Shift DP states.
		robNextPlusOne = robNext
		robNext = current
	}

	return robNext
}

// Time Complexity: O(n) — each state is computed once.
// Space Complexity: O(n) — memoization array and recursion stack.
func robRecursion(nums []int) int {
	memo := make([]int, len(nums))
	// Initialize uncomputed states.
	for i := range memo {
		memo[i] = -1
	}

	return robFrom(0, nums, memo)
}

func robFrom(i int, nums []int, memo []int) int {
	// Base case: no houses left.
	if i >= len(nums) {
		return 0
	}
	// Return cached result.
	if memo[i] != -1 {
		return memo[i]
	}
	// Skip the current house.
	skip := robFrom(i+1, nums, memo)
	// Rob the current house and skip the adjacent one.
	take := nums[i] + robFrom(i+2, nums, memo)
	// Cache the optimal result.
	memo[i] = max(skip, take)

	return memo[i]
}
