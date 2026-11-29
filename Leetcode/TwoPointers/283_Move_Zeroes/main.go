package main

import "fmt"

func main() {
	nums := []int{0, 1, 0, 3, 12}

	fmt.Println("Before:", nums)
	moveZeroes(nums)
	fmt.Println("After: ", nums)
}

// Time: O(n), where n is len(nums).
// Extra space: O(1).
func moveZeroes(nums []int) {
	write := 0
	for read, num := range nums {
		if num == 0 {
			continue
		}
		if read != write {
			nums[write], nums[read] = nums[read], nums[write]
		}
		write++
	}
}
