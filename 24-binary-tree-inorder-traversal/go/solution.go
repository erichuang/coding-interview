package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// inorderTraversalRecursive performs inorder traversal using recursion
func inorderTraversalRecursive(root *TreeNode) []int {
	var result []int

	var inorder func(*TreeNode)
	inorder = func(node *TreeNode) {
		if node != nil {
			inorder(node.Left)                // Traverse left subtree
			result = append(result, node.Val) // Process current node
			inorder(node.Right)               // Traverse right subtree
		}
	}

	inorder(root)
	return result
}

// inorderTraversalIterative performs inorder traversal using iterative approach with stack
func inorderTraversalIterative(root *TreeNode) []int {
	var result []int
	var stack []*TreeNode
	current := root

	for len(stack) > 0 || current != nil {
		// Go to the leftmost node
		for current != nil {
			stack = append(stack, current)
			current = current.Left
		}

		// Current must be nil at this point
		current = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, current.Val)

		// Move to right subtree
		current = current.Right
	}

	return result
}

// inorderTraversalMorris performs inorder traversal using Morris traversal (O(1) space)
func inorderTraversalMorris(root *TreeNode) []int {
	var result []int
	current := root

	for current != nil {
		if current.Left == nil {
			// No left subtree, process current and go right
			result = append(result, current.Val)
			current = current.Right
		} else {
			// Find inorder predecessor
			predecessor := current.Left
			for predecessor.Right != nil && predecessor.Right != current {
				predecessor = predecessor.Right
			}

			if predecessor.Right == nil {
				// Make current the right child of predecessor
				predecessor.Right = current
				current = current.Left
			} else {
				// Revert the changes made
				predecessor.Right = nil
				result = append(result, current.Val)
				current = current.Right
			}
		}
	}

	return result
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

// Helper function to compare slices
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Test function
func testInorderTraversal() {
	// Test case 1: [1,null,2,3]
	root1 := createTreeFromSlice([]interface{}{1, nil, 2, 3})
	expected1 := []int{1, 3, 2}
	if !slicesEqual(inorderTraversalRecursive(root1), expected1) ||
		!slicesEqual(inorderTraversalIterative(root1), expected1) ||
		!slicesEqual(inorderTraversalMorris(root1), expected1) {
		fmt.Printf("Test 1 failed: expected %v\n", expected1)
		return
	}

	// Test case 2: Empty tree
	var root2 *TreeNode = nil
	expected2 := []int{}
	if !slicesEqual(inorderTraversalRecursive(root2), expected2) ||
		!slicesEqual(inorderTraversalIterative(root2), expected2) ||
		!slicesEqual(inorderTraversalMorris(root2), expected2) {
		fmt.Printf("Test 2 failed: expected %v\n", expected2)
		return
	}

	// Test case 3: Single node
	root3 := createTreeFromSlice([]interface{}{1})
	expected3 := []int{1}
	if !slicesEqual(inorderTraversalRecursive(root3), expected3) ||
		!slicesEqual(inorderTraversalIterative(root3), expected3) ||
		!slicesEqual(inorderTraversalMorris(root3), expected3) {
		fmt.Printf("Test 3 failed: expected %v\n", expected3)
		return
	}

	// Test case 4: Complete binary tree
	root4 := createTreeFromSlice([]interface{}{1, 2, 3, 4, 5, 6, 7})
	expected4 := []int{4, 2, 5, 1, 6, 3, 7}
	if !slicesEqual(inorderTraversalRecursive(root4), expected4) ||
		!slicesEqual(inorderTraversalIterative(root4), expected4) ||
		!slicesEqual(inorderTraversalMorris(root4), expected4) {
		fmt.Printf("Test 4 failed: expected %v\n", expected4)
		return
	}

	// Test case 5: Left skewed tree
	root5 := createTreeFromSlice([]interface{}{1, 2, nil, 3, nil})
	expected5 := []int{3, 2, 1}
	if !slicesEqual(inorderTraversalRecursive(root5), expected5) ||
		!slicesEqual(inorderTraversalIterative(root5), expected5) ||
		!slicesEqual(inorderTraversalMorris(root5), expected5) {
		fmt.Printf("Test 5 failed: expected %v\n", expected5)
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testInorderTraversal()
}
