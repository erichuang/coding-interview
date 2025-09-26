package main

import (
	"fmt"
	"reflect"
)

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// buildTreeOptimized constructs binary tree from preorder and inorder traversals using HashMap
// Time Complexity: O(n) where n is the number of nodes
// Space Complexity: O(n) for HashMap and recursion stack
func buildTreeOptimized(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}

	// Create HashMap for O(1) inorder index lookup
	inorderMap := make(map[int]int)
	for i, val := range inorder {
		inorderMap[val] = i
	}

	preorderIdx := 0

	var buildHelper func(left, right int) *TreeNode
	buildHelper = func(left, right int) *TreeNode {
		if left > right {
			return nil
		}

		// Root is the next element in preorder
		rootVal := preorder[preorderIdx]
		preorderIdx++

		root := &TreeNode{Val: rootVal}

		// Find root position in inorder
		rootIdx := inorderMap[rootVal]

		// Build left subtree first (preorder: root -> left -> right)
		root.Left = buildHelper(left, rootIdx-1)
		// Build right subtree
		root.Right = buildHelper(rootIdx+1, right)

		return root
	}

	return buildHelper(0, len(inorder)-1)
}

// buildTreeBasic constructs binary tree using linear search approach
// Time Complexity: O(n²) in worst case
// Space Complexity: O(h) where h is the height of the tree
func buildTreeBasic(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}

	// Root is the first element in preorder
	rootVal := preorder[0]
	root := &TreeNode{Val: rootVal}

	// Find root position in inorder
	rootIdx := -1
	for i, val := range inorder {
		if val == rootVal {
			rootIdx = i
			break
		}
	}

	// Split arrays for left and right subtrees
	leftInorder := inorder[:rootIdx]
	rightInorder := inorder[rootIdx+1:]

	leftPreorder := preorder[1 : 1+len(leftInorder)]
	rightPreorder := preorder[1+len(leftInorder):]

	// Recursively build left and right subtrees
	root.Left = buildTreeBasic(leftPreorder, leftInorder)
	root.Right = buildTreeBasic(rightPreorder, rightInorder)

	return root
}

// buildTreeIterative constructs binary tree using iterative approach
// Time Complexity: O(n)
// Space Complexity: O(n) for stack and HashMap
func buildTreeIterative(preorder []int, inorder []int) *TreeNode {
	if len(preorder) == 0 || len(inorder) == 0 {
		return nil
	}

	// Create HashMap for inorder indices
	inorderMap := make(map[int]int)
	for i, val := range inorder {
		inorderMap[val] = i
	}

	root := &TreeNode{Val: preorder[0]}
	stack := []*TreeNode{root}

	for i := 1; i < len(preorder); i++ {
		nodeVal := preorder[i]
		node := &TreeNode{Val: nodeVal}
		parent := stack[len(stack)-1]

		// If this node should be left child
		if inorderMap[nodeVal] < inorderMap[parent.Val] {
			parent.Left = node
		} else {
			// Find the correct parent for right child
			for len(stack) > 0 && inorderMap[nodeVal] > inorderMap[stack[len(stack)-1].Val] {
				parent = stack[len(stack)-1]
				stack = stack[:len(stack)-1]
			}
			parent.Right = node
		}

		stack = append(stack, node)
	}

	return root
}

// Helper functions for testing

// preorderTraversal gets preorder traversal of tree
func preorderTraversal(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	result := []int{root.Val}
	result = append(result, preorderTraversal(root.Left)...)
	result = append(result, preorderTraversal(root.Right)...)
	return result
}

// inorderTraversal gets inorder traversal of tree
func inorderTraversal(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	result := []int{}
	result = append(result, inorderTraversal(root.Left)...)
	result = append(result, root.Val)
	result = append(result, inorderTraversal(root.Right)...)
	return result
}

// treeToList converts tree to level-order list representation
func treeToList(root *TreeNode) []interface{} {
	if root == nil {
		return []interface{}{}
	}

	result := []interface{}{}
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		if node != nil {
			result = append(result, node.Val)
			queue = append(queue, node.Left)
			queue = append(queue, node.Right)
		} else {
			result = append(result, nil)
		}
	}

	// Remove trailing nil values
	for len(result) > 0 && result[len(result)-1] == nil {
		result = result[:len(result)-1]
	}

	return result
}

// Test function
func testBuildTree() {
	fmt.Println("Testing tree construction functions:")

	// Test case 1: Standard case
	preorder1 := []int{3, 9, 20, 15, 7}
	inorder1 := []int{9, 3, 15, 20, 7}

	// Test case 2: Single node
	preorder2 := []int{-1}
	inorder2 := []int{-1}

	// Test case 3: Left skewed tree
	preorder3 := []int{1, 2, 3}
	inorder3 := []int{3, 2, 1}

	// Test case 4: Right skewed tree
	preorder4 := []int{1, 2, 3}
	inorder4 := []int{1, 2, 3}

	// Test case 5: Complete binary tree
	preorder5 := []int{1, 2, 4, 5, 3, 6, 7}
	inorder5 := []int{4, 2, 5, 1, 6, 3, 7}

	testCases := []struct {
		preorder    []int
		inorder     []int
		description string
	}{
		{preorder1, inorder1, "Standard case"},
		{preorder2, inorder2, "Single node"},
		{preorder3, inorder3, "Left skewed"},
		{preorder4, inorder4, "Right skewed"},
		{preorder5, inorder5, "Complete tree"},
	}

	functions := []struct {
		name string
		fn   func([]int, []int) *TreeNode
	}{
		{"Optimized", buildTreeOptimized},
		{"Basic", buildTreeBasic},
		{"Iterative", buildTreeIterative},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Printf("  Input: preorder=%v, inorder=%v\n", tc.preorder, tc.inorder)

		for _, fn := range functions {
			// Make copies to avoid modifying original arrays
			preorderCopy := make([]int, len(tc.preorder))
			inorderCopy := make([]int, len(tc.inorder))
			copy(preorderCopy, tc.preorder)
			copy(inorderCopy, tc.inorder)

			root := fn.fn(preorderCopy, inorderCopy)

			// Verify the constructed tree
			resultPreorder := preorderTraversal(root)
			resultInorder := inorderTraversal(root)

			if reflect.DeepEqual(resultPreorder, tc.preorder) && reflect.DeepEqual(resultInorder, tc.inorder) {
				treeRepr := treeToList(root)
				fmt.Printf("  %s: PASSED - %v\n", fn.name, treeRepr)
			} else {
				fmt.Printf("  %s: FAILED - incorrect tree construction\n", fn.name)
				fmt.Printf("    Expected preorder: %v, got: %v\n", tc.preorder, resultPreorder)
				fmt.Printf("    Expected inorder: %v, got: %v\n", tc.inorder, resultInorder)
			}
		}
	}

	fmt.Println("\nTree construction tests completed!")

	// Additional performance test
	fmt.Println("\nPerformance comparison for larger tree:")
	largePreorder := []int{1, 2, 4, 8, 9, 5, 10, 11, 3, 6, 12, 13, 7, 14, 15}
	largeInorder := []int{8, 4, 9, 2, 10, 5, 11, 1, 12, 6, 13, 3, 14, 7, 15}

	for _, fn := range functions {
		preorderCopy := make([]int, len(largePreorder))
		inorderCopy := make([]int, len(largeInorder))
		copy(preorderCopy, largePreorder)
		copy(inorderCopy, largeInorder)

		root := fn.fn(preorderCopy, inorderCopy)
		resultPreorder := preorderTraversal(root)

		if reflect.DeepEqual(resultPreorder, largePreorder) {
			fmt.Printf("  %s: PASSED on large tree\n", fn.name)
		} else {
			fmt.Printf("  %s: FAILED on large tree\n", fn.name)
		}
	}
}

func main() {
	testBuildTree()
}
