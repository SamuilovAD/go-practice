package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 4},
			Right: &TreeNode{Val: 5},
		},
		Right: &TreeNode{Val: 3},
	}

	fmt.Println(diameterOfBinaryTree(root))              // 3: path 4 -> 2 -> 1 -> 3
	fmt.Println(diameterOfBinaryTree(&TreeNode{Val: 1})) // 0
	fmt.Println(diameterOfBinaryTree(nil))               // 0
}

// Time: O(n), where n is the number of nodes.
// Auxiliary space: O(h), where h is the tree height.
func diameterOfBinaryTree(root *TreeNode) int {
	diameter := 0

	var height func(*TreeNode) int
	height = func(node *TreeNode) int {
		if node == nil {
			return 0
		}

		leftDepth := height(node.Left)
		rightDepth := height(node.Right)

		diameter = max(diameter, leftDepth+rightDepth)
		return max(leftDepth, rightDepth) + 1
	}

	height(root)
	return diameter
}
