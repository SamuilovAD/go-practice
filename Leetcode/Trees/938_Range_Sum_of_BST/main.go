package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// rangeSumBST sums the values in the inclusive range [low, high].
// Time: O(n) in the worst case, where n is the number of nodes.
// Space: O(h) for the recursion stack, where h is the tree height.
// The stack uses O(log n) space for a balanced tree and O(n) for a skewed tree.
func rangeSumBST(root *TreeNode, low, high int) int {
	if root == nil {
		return 0
	}

	if root.Val < low {
		return rangeSumBST(root.Right, low, high)
	} else if root.Val > high {
		return rangeSumBST(root.Left, low, high)
	}

	return rangeSumBST(root.Left, low, high) + root.Val + rangeSumBST(root.Right, low, high)
}

func main() {
	// BST in level order: [10, 5, 15, 3, 7, null, 18].
	root := &TreeNode{
		Val: 10,
		Left: &TreeNode{
			Val:   5,
			Left:  &TreeNode{Val: 3},
			Right: &TreeNode{Val: 7},
		},
		Right: &TreeNode{
			Val:   15,
			Right: &TreeNode{Val: 18},
		},
	}

	fmt.Println(rangeSumBST(root, 7, 15)) // 32
}
