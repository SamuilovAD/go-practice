package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func main() {
	fmt.Println(isPalindrome(buildList(1, 2, 2, 1)))    // true
	fmt.Println(isPalindrome(buildList(1, 2, 9, 2, 1))) // true
	fmt.Println(isPalindrome(buildList(1, 2, 1, 2)))    // false
	fmt.Println(isPalindrome(buildList(7)))             // true
}

// Time: O(n), extra space: O(1).
func isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}
	// Find the end of the first half, or the middle node for odd lengths.
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}
	secondHalf := reverseList(slow.Next)
	left, right := head, secondHalf
	isMatch := true
	for right != nil {
		if left.Val != right.Val {
			isMatch = false
			break
		}
		left = left.Next
		right = right.Next
	}
	// Restore the original list even after a mismatch.
	slow.Next = reverseList(secondHalf)

	return isMatch
}

func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	for head != nil {
		next := head.Next
		head.Next = prev
		prev = head
		head = next
	}
	return prev
}

func buildList(values ...int) *ListNode {
	dummy := ListNode{}
	tail := &dummy
	for _, value := range values {
		tail.Next = &ListNode{Val: value}
		tail = tail.Next
	}

	return dummy.Next
}
