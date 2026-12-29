package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func main() {
	// Create a linked list: 4 -> 5 -> 1 -> 9
	head := &ListNode{
		Val: 4,
		Next: &ListNode{
			Val: 5,
			Next: &ListNode{
				Val:  1,
				Next: &ListNode{Val: 9},
			},
		},
	}

	fmt.Print("Before deletion: ")
	printList(head) // 4 -> 5 -> 1 -> 9

	// Delete the node with value 5
	deleteNode(head.Next)

	fmt.Print("After deletion: ")
	printList(head) // 4 -> 1 -> 9
}

// Time Complexity: O(1) - constant number of assignments
// Space Complexity: O(1) - no additional memory allocated
func deleteNode(node *ListNode) {
	// Copy the value from the next node
	node.Val = node.Next.Val

	// Skip the next node
	node.Next = node.Next.Next
}

func printList(head *ListNode) {
	for head != nil {
		fmt.Print(head.Val)
		if head.Next != nil {
			fmt.Print(" -> ")
		}
		head = head.Next
	}
	fmt.Println()
}
