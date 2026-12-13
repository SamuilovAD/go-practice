package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

// getIntersectionNode returns the first node shared by both lists, or nil.
func getIntersectionNode(headA, headB *ListNode) *ListNode {
	pA := headA
	pB := headB
	for pA != pB {
		if pA != nil {
			pA = pA.Next
		} else {
			pA = headB
		}
		if pB != nil {
			pB = pB.Next
		} else {
			pB = headA
		}
	}
	return pA
}

func main() {
	// A: 4 -> 1 -> 8 -> 4 -> 5
	// B: 5 -> 6 -> 1 -> 8 -> 4 -> 5
	// Both lists share the same nodes starting at 8.
	shared := &ListNode{Val: 8, Next: &ListNode{Val: 4, Next: &ListNode{Val: 5}}}
	headA := &ListNode{Val: 4, Next: &ListNode{Val: 1, Next: shared}}
	headB := &ListNode{Val: 5, Next: &ListNode{Val: 6, Next: &ListNode{Val: 1, Next: shared}}}

	intersection := getIntersectionNode(headA, headB)
	if intersection == nil {
		fmt.Println("No intersection")
		return
	}

	fmt.Println("Intersection at:", intersection.Val)
	fmt.Println("Same node:", intersection == shared)
}
