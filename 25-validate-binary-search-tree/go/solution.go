package main

import (
	"fmt"
	"math"
)

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// isValidBSTBounds validates BST using recursive approach with min/max bounds
// Time Complexity: O(n) where n is the number of nodes
// Space Complexity: O(h) where h is the height of the tree (recursion stack)
func isValidBSTBounds(root *TreeNode) bool {
	return validate(root, math.Inf(-1), math.Inf(1))
}

func validate(node *TreeNode, minVal, maxVal float64) bool {
	// Empty tree is valid BST
	if node == nil {
		return true
	}

	// Check if current node violates BST property
	nodeVal := float64(node.Val)
	if nodeVal <= minVal || nodeVal >= maxVal {
		return false
	}

	// Recursively validate left and right subtrees with updated bounds
	return validate(node.Left, minVal, nodeVal) && validate(node.Right, nodeVal, maxVal)
}

// isValidBSTInorder validates BST using inorder traversal approach
// Time Complexity: O(n)
// Space Complexity: O(n) for recursion stack + O(n) for storing values
func isValidBSTInorder(root *TreeNode) bool {
	var values []int
	inorderTraversal(root, &values)

	// Check if values are in strictly increasing order
	for i := 1; i < len(values); i++ {
		if values[i] <= values[i-1] {
			return false
		}
	}

	return true
}

func inorderTraversal(node *TreeNode, values *[]int) {
	if node != nil {
		inorderTraversal(node.Left, values)
		*values = append(*values, node.Val)
		inorderTraversal(node.Right, values)
	}
}

// isValidBSTInorderOptimized validates BST using optimized inorder traversal (early termination)
// Time Complexity: O(n) - best case can terminate early
// Space Complexity: O(n) for recursion stack
func isValidBSTInorderOptimized(root *TreeNode) bool {
	prevVal := math.Inf(-1)
	return inorderValidate(root, &prevVal)
}

func inorderValidate(node *TreeNode, prevVal *float64) bool {
	if node == nil {
		return true
	}

	// Check left subtree
	if !inorderValidate(node.Left, prevVal) {
		return false
	}

	// Check current node
	nodeVal := float64(node.Val)
	if nodeVal <= *prevVal {
		return false
	}
	*prevVal = nodeVal

	// Check right subtree
	return inorderValidate(node.Right, prevVal)
}

// isValidBSTIterative validates BST using iterative inorder traversal with stack
// Time Complexity: O(n)
// Space Complexity: O(n) for stack
func isValidBSTIterative(root *TreeNode) bool {
	var stack []*TreeNode
	prevVal := math.Inf(-1)
	current := root

	for len(stack) > 0 || current != nil {
		// Go to leftmost node
		for current != nil {
			stack = append(stack, current)
			current = current.Left
		}

		// Process current node
		current = stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		nodeVal := float64(current.Val)
		if nodeVal <= prevVal {
			return false
		}
		prevVal = nodeVal

		// Move to right subtree
		current = current.Right
	}

	return true
}

// Helper function to create binary tree from slice representation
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
func testIsValidBST() {
	fmt.Println("Testing BST validation functions:")

	// Test case 1: Valid BST [2,1,3]
	root1 := createTreeFromSlice([]interface{}{2, 1, 3})

	// Test case 2: Invalid BST [5,1,4,null,null,3,6]
	root2 := createTreeFromSlice([]interface{}{5, 1, 4, nil, nil, 3, 6})

	// Test case 3: Invalid BST [2,2,2]
	root3 := createTreeFromSlice([]interface{}{2, 2, 2})

	// Test case 4: Single node
	root4 := createTreeFromSlice([]interface{}{1})

	// Test case 5: Empty tree
	var root5 *TreeNode = nil

	// Test case 6: Edge case with minimum/maximum integer values
	root6 := createTreeFromSlice([]interface{}{math.MinInt32, nil, math.MaxInt32})

	testCases := []struct {
		root     *TreeNode
		expected bool
		name     string
	}{
		{root1, true, "Valid BST [2,1,3]"},
		{root2, false, "Invalid BST [5,1,4,null,null,3,6]"},
		{root3, false, "Invalid BST [2,2,2]"},
		{root4, true, "Single node"},
		{root5, true, "Empty tree"},
		{root6, true, "Min/Max integer values"},
	}

	functions := []struct {
		name string
		fn   func(*TreeNode) bool
	}{
		{"Bounds approach", isValidBSTBounds},
		{"Inorder approach", isValidBSTInorder},
		{"Inorder optimized", isValidBSTInorderOptimized},
		{"Iterative approach", isValidBSTIterative},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.name)
		for _, fn := range functions {
			result := fn.fn(tc.root)
			status := "PASS"
			if result != tc.expected {
				status = "FAIL"
			}
			fmt.Printf("  %s: %t [%s]\n", fn.name, result, status)
		}
	}

	// Additional edge case tests
	fmt.Println("\nAdditional edge case tests:")

	// Left skewed tree that's valid
	leftSkewed := &TreeNode{Val: 3}
	leftSkewed.Left = &TreeNode{Val: 2}
	leftSkewed.Left.Left = &TreeNode{Val: 1}
	fmt.Printf("Left skewed valid BST: %t\n", isValidBSTBounds(leftSkewed))

	// Right skewed tree that's valid
	rightSkewed := &TreeNode{Val: 1}
	rightSkewed.Right = &TreeNode{Val: 2}
	rightSkewed.Right.Right = &TreeNode{Val: 3}
	fmt.Printf("Right skewed valid BST: %t\n", isValidBSTBounds(rightSkewed))

	// Complex invalid case
	complexInvalid := &TreeNode{Val: 10}
	complexInvalid.Left = &TreeNode{Val: 5}
	complexInvalid.Right = &TreeNode{Val: 15}
	complexInvalid.Right.Left = &TreeNode{Val: 6} // This makes it invalid
	complexInvalid.Right.Right = &TreeNode{Val: 20}
	fmt.Printf("Complex invalid BST: %t\n", isValidBSTBounds(complexInvalid))
}

func main() {
	testIsValidBST()
}
