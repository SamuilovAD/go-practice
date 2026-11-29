package main

import "fmt"

func main() {
	fmt.Printf("Min add to make string valid: %d \n", minAddToMakeValid("(((("))
	fmt.Printf("Min add to make string valid: %d \n", minAddToMakeValid("(())))()("))
	fmt.Printf("Min add to make string valid: %d \n", minAddToMakeValid(")(()("))
	fmt.Printf("Min add to make string valid: %d \n", minAddToMakeValid("()()()"))
}

// Time complexity: O(n), Space complexity: O(1)
func minAddToMakeValid(s string) int {
	numberOfOpenings, addOperations := 0, 0
	for _, symbol := range s {
		if symbol == '(' {
			numberOfOpenings++
		} else {
			if numberOfOpenings > 0 {
				numberOfOpenings--
			} else {
				addOperations++
			}
		}
	}

	return numberOfOpenings + addOperations
}
