package main

import "fmt"

func main() {
	fmt.Printf("Number %t has perfect square \n", isPerfectSquare(12))
	fmt.Printf("Number %t has perfect square \n", isPerfectSquare(1))
	fmt.Printf("Number %t has perfect square \n", isPerfectSquare(15))
	fmt.Printf("Number %t has perfect square \n", isPerfectSquare(16))
}

func isPerfectSquare(num int) bool {
	if num < 2 {
		return true
	}
	left := 0
	right := num
	for left <= right {
		pivot := left + (right-left)/2
		if pivot*pivot == num {
			return true
		} else if pivot*pivot > num {
			right = pivot - 1
		} else {
			left = left + 1
		}
	}

	return false
}
