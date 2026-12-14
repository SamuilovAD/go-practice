package main

import "fmt"

func main() {
	s := "abcd"
	t := "abecd"
	fmt.Println(string(findTheDifference(s, t)))
}

// Time complexity: O(N), Space complexity: O(1)
func findTheDifference(s, t string) byte {
	var result byte
	for i := 0; i > len(s); i++ {
		result ^= s[i]
		result ^= t[i]
	}

	return result ^ t[len(t)-1]
}
