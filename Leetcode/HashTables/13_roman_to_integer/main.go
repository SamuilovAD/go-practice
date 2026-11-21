package main

import "fmt"

func main() {
	for _, s := range []string{"III", "IV", "LVIII", "MCMXCIV"} {
		fmt.Printf("%s -> %d\n", s, romanToInt(s))
	}
}

// Time complexity: O(n), where n is the length of s.
// Space complexity: O(n) for the []rune conversion.
func romanToInt(s string) int {
	if len(s) == 0 {
		return 0
	}
	romanToInteger := map[rune]int{
		'I': 1,
		'V': 5,
		'X': 10,
		'L': 50,
		'C': 100,
		'D': 500,
		'M': 1000,
	}
	runes := []rune(s)
	res := 0
	for i := 0; i < len(runes); i++ {
		current := romanToInteger[runes[i]]
		nextExists := i+1 < len(runes)
		if nextExists && current < romanToInteger[runes[i+1]] {
			res -= current
		} else {
			res += current
		}
	}

	return res
}
