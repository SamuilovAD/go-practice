package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	// Input: [1,2,2,3,4,4,3]
	//
	//         1
	//       /   \
	//      2     2
	//     / \   / \
	//    3   4 4   3

	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 3},
			Right: &TreeNode{Val: 4},
		},
		Right: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 4},
			Right: &TreeNode{Val: 3},
		},
	}
	fmt.Println(isSymmetric(root)) // true
	// Break symmetry
	root.Right.Right.Val = 5

	fmt.Println(isSymmetric(root)) // false
}

// Time Complexity: O(n) - each node is visited at most twice.
// Space Complexity: O(h) - recursion call stack.
//   - Balanced tree: O(log n)
//   - Worst case: O(n)
//
// n - number of nodes in the tree.
// h - height of the tree.
func isSymmetric(root *TreeNode) bool {
	if root == nil {
		return true
	}

	return isMirror(root.Left, root.Right)
}

func isMirror(t1 *TreeNode, t2 *TreeNode) bool {
	// Both nodes are nil, so they are symmetric.
	if t1 == nil && t2 == nil {
		return true
	}

	// Only one node is nil, so symmetry is broken.
	if t1 == nil || t2 == nil {
		return false
	}

	// Compare values and mirrored subtrees.
	return (t1.Val == t2.Val) &&
		isMirror(t1.Left, t2.Right) &&
		isMirror(t1.Right, t2.Left)
}
