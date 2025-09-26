package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// isSymmetricRecursive checks if binary tree is symmetric using recursion
func isSymmetricRecursive(root *TreeNode) bool {
	if root == nil {
		return true
	}

	return isMirror(root.Left, root.Right)
}

// isMirror is a helper function to check if two subtrees are mirrors
func isMirror(left, right *TreeNode) bool {
	// Both are nil
	if left == nil && right == nil {
		return true
	}

	// One is nil, the other is not
	if left == nil || right == nil {
		return false
	}

	// Values are different
	if left.Val != right.Val {
		return false
	}

	// Check if left.Left mirrors right.Right AND left.Right mirrors right.Left
	return isMirror(left.Left, right.Right) && isMirror(left.Right, right.Left)
}

// NodePair represents a pair of nodes for iterative traversal
type NodePair struct {
	Left  *TreeNode
	Right *TreeNode
}

// isSymmetricIterative checks if binary tree is symmetric using BFS
func isSymmetricIterative(root *TreeNode) bool {
	if root == nil {
		return true
	}

	queue := []NodePair{{Left: root.Left, Right: root.Right}}

	for len(queue) > 0 {
		pair := queue[0]
		queue = queue[1:]

		left, right := pair.Left, pair.Right

		// Both are nil
		if left == nil && right == nil {
			continue
		}

		// One is nil, the other is not
		if left == nil || right == nil {
			return false
		}

		// Values are different
		if left.Val != right.Val {
			return false
		}

		// Add children in mirror order
		queue = append(queue, NodePair{Left: left.Left, Right: right.Right})
		queue = append(queue, NodePair{Left: left.Right, Right: right.Left})
	}

	return true
}

// isSymmetricStack checks if binary tree is symmetric using stack-based DFS
func isSymmetricStack(root *TreeNode) bool {
	if root == nil {
		return true
	}

	stack := []NodePair{{Left: root.Left, Right: root.Right}}

	for len(stack) > 0 {
		pair := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		left, right := pair.Left, pair.Right

		// Both are nil
		if left == nil && right == nil {
			continue
		}

		// One is nil, the other is not
		if left == nil || right == nil {
			return false
		}

		// Values are different
		if left.Val != right.Val {
			return false
		}

		// Add children in mirror order
		stack = append(stack, NodePair{Left: left.Left, Right: right.Right})
		stack = append(stack, NodePair{Left: left.Right, Right: right.Left})
	}

	return true
}

// Helper function to create binary tree from level-order slice
func createTreeFromSlice(vals []interface{}) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}

	root := &TreeNode{Val: vals[0].(int)}
	queue := []*TreeNode{root}
	i := 1

	for len(queue) > 0 && i < len(vals) {
		node := queue[0]
		queue = queue[1:]

		// Add left child
		if i < len(vals) && vals[i] != nil {
			node.Left = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, node.Left)
		}
		i++

		// Add right child
		if i < len(vals) && vals[i] != nil {
			node.Right = &TreeNode{Val: vals[i].(int)}
			queue = append(queue, node.Right)
		}
		i++
	}

	return root
}

// Test function
func testIsSymmetric() {
	// Test case 1: Symmetric tree [1,2,2,3,4,4,3]
	root1 := createTreeFromSlice([]interface{}{1, 2, 2, 3, 4, 4, 3})
	if !isSymmetricRecursive(root1) || !isSymmetricIterative(root1) || !isSymmetricStack(root1) {
		fmt.Printf("Test 1 failed: expected true\n")
		return
	}

	// Test case 2: Asymmetric tree [1,2,2,null,3,null,3]
	root2 := createTreeFromSlice([]interface{}{1, 2, 2, nil, 3, nil, 3})
	if isSymmetricRecursive(root2) || isSymmetricIterative(root2) || isSymmetricStack(root2) {
		fmt.Printf("Test 2 failed: expected false\n")
		return
	}

	// Test case 3: Single node (symmetric)
	root3 := createTreeFromSlice([]interface{}{1})
	if !isSymmetricRecursive(root3) || !isSymmetricIterative(root3) || !isSymmetricStack(root3) {
		fmt.Printf("Test 3 failed: expected true\n")
		return
	}

	// Test case 4: Empty tree (symmetric)
	var root4 *TreeNode = nil
	if !isSymmetricRecursive(root4) || !isSymmetricIterative(root4) || !isSymmetricStack(root4) {
		fmt.Printf("Test 4 failed: expected true\n")
		return
	}

	// Test case 5: Two level symmetric tree [1,2,2]
	root5 := createTreeFromSlice([]interface{}{1, 2, 2})
	if !isSymmetricRecursive(root5) || !isSymmetricIterative(root5) || !isSymmetricStack(root5) {
		fmt.Printf("Test 5 failed: expected true\n")
		return
	}

	// Test case 6: Two level asymmetric tree [1,2,3]
	root6 := createTreeFromSlice([]interface{}{1, 2, 3})
	if isSymmetricRecursive(root6) || isSymmetricIterative(root6) || isSymmetricStack(root6) {
		fmt.Printf("Test 6 failed: expected false\n")
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testIsSymmetric()
}
