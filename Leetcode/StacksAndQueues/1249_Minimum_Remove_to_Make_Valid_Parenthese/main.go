package main

import "fmt"

// minRemoveToMakeValid removes the fewest parentheses needed
// to make the string valid.
// Time: O(n), where n is the length of s.
// Space: O(n) for the stack, removal flags, and result buffer.
func minRemoveToMakeValid(s string) string {
	indexesToRemove := make([]bool, len(s))
	stack := make([]int, 0)
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			stack = append(stack, i)
			break
		case ')':
			if len(stack) == 0 {
				indexesToRemove[i] = true
			} else {
				stack = stack[:len(stack)-1]
			}
			break
		}
	}
	for _, i := range stack {
		indexesToRemove[i] = true
	}
	result := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if !indexesToRemove[i] {
			result = append(result, s[i])
		}
	}

	return string(result)
}

func main() {
	fmt.Printf("%q\n", minRemoveToMakeValid("a)b(c)d"))  // "ab(c)d"
	fmt.Printf("%q\n", minRemoveToMakeValid("a)b(c(d)")) // "abc(d)"
	fmt.Printf("%q\n", minRemoveToMakeValid("))(("))     // ""
}
