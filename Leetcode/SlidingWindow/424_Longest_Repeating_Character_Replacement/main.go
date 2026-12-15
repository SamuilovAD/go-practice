package main

import "fmt"

func main() {
	fmt.Printf("Longest repeating character replacement: %d", characterReplacement("ABBACDBAAAABV", 2))
}

// Time: O(n) Space:O(1)
func characterReplacement(s string, k int) int {
	var frequencyMap [26]int
	left, maxFreq, longest := 0, 0, 0
	for right := 0; right < len(s); right++ {
		letter := s[right] - 'A'
		frequencyMap[letter]++
		maxFreq = max(maxFreq, frequencyMap[letter])
		for {
			windowLength := right - left + 1
			replacements := windowLength - maxFreq
			if replacements <= k {
				break
			}
			frequencyMap[s[left]-'A']--
			left++
		}
		longest = max(longest, right-left+1)
	}

	return longest
}
