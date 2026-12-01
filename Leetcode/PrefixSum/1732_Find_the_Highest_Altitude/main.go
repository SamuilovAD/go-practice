package main

import "fmt"

func main() {
	gain := []int{-5, 1, 5, 0, -7}
	result := largestAltitude(gain)
	fmt.Printf("Largest Altitude: %d", result)
}

// Time: O(N) Space: O(1)
func largestAltitude(gain []int) int {
	highest := 0
	sum := 0
	for _, value := range gain {
		sum += value
		highest = max(highest, sum)
	}
	return highest
}
