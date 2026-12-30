package main

import "fmt"

func main() {
	fruits := []int{1, 2, 3, 2, 2}
	fmt.Printf("Max number of fruits: %d", totalFruit(fruits)) //4
}

// Time Complexity: O(N) Space Complexity:O(N)
func totalFruit(fruits []int) int {
	basket := make(map[int]int)
	left := 0
	maxFruit := 0
	for right, fruit := range fruits {
		basket[fruit]++
		for len(basket) > 2 {
			leftFruit := fruits[left]
			basket[leftFruit]--
			if basket[leftFruit] == 0 {
				delete(basket, leftFruit)
			}
			left++
		}
		currentMax := right - left + 1
		maxFruit = max(maxFruit, currentMax)
	}
	return maxFruit
}
