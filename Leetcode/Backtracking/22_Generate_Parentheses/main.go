package main

import "fmt"

func main() {
	n := 3
	result := generateParenthesis(n)
	fmt.Println(result)
	// Output: [((())) (()()) (())() ()(()) ()()()]
}

// Time Complexity: O(n * Cn) = O(4^n / sqrt(n))
// Auxiliary Space Complexity: O(n^2) due to string concatenation.
// Recursion Stack: O(n)
// Output Space Complexity: O(n * Cn)
//
// n  - number of parentheses pairs.
// Cn - nth Catalan number.
func generateParenthesis(n int) []string {
	var answer []string

	// Declare a recursive function.
	var backtracking func(currString string, leftCount, rightCount int)

	backtracking = func(currString string, leftCount, rightCount int) {
		// Base case: a valid combination is complete.
		if len(currString) == 2*n {
			answer = append(answer, currString)
			return
		}
		// Add an opening bracket if we have any remaining.
		if leftCount < n {
			backtracking(currString+"(", leftCount+1, rightCount)
		}
		// After returning from the previous recursive call,
		// currString and both counters retain their original values.

		// Add a closing bracket if there is an unmatched opening bracket.
		if rightCount < leftCount {
			backtracking(currString+")", leftCount, rightCount+1)
		}
	}

	// Start with an empty string and zero counters.
	backtracking("", 0, 0)

	return answer
}
