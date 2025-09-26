package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// lowestCommonAncestorRecursive finds LCA in BST using recursive approach with BST property
// Time Complexity: O(h) where h is the height of the tree
// Space Complexity: O(h) for recursion stack
func lowestCommonAncestorRecursive(root, p, q *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}

	// If both nodes are smaller than root, LCA is in left subtree
	if p.Val < root.Val && q.Val < root.Val {
		return lowestCommonAncestorRecursive(root.Left, p, q)
	}

	// If both nodes are larger than root, LCA is in right subtree
	if p.Val > root.Val && q.Val > root.Val {
		return lowestCommonAncestorRecursive(root.Right, p, q)
	}

	// If nodes split or one equals root, current node is LCA
	return root
}

// lowestCommonAncestorIterative finds LCA in BST using iterative approach with BST property
// Time Complexity: O(h) where h is the height of the tree
// Space Complexity: O(1)
func lowestCommonAncestorIterative(root, p, q *TreeNode) *TreeNode {
	current := root

	for current != nil {
		// If both nodes are smaller than current, go left
		if p.Val < current.Val && q.Val < current.Val {
			current = current.Left
		} else if p.Val > current.Val && q.Val > current.Val {
			// If both nodes are larger than current, go right
			current = current.Right
		} else {
			// If nodes split or one equals current, current is LCA
			return current
		}
	}

	return nil
}

// lowestCommonAncestorPathFinding finds LCA in BST using path finding approach
// Time Complexity: O(h)
// Space Complexity: O(h) for storing paths
func lowestCommonAncestorPathFinding(root, p, q *TreeNode) *TreeNode {
	// Find path from root to target node
	findPath := func(node, target *TreeNode) []*TreeNode {
		var path []*TreeNode
		current := node

		for current != nil {
			path = append(path, current)
			if target.Val == current.Val {
				break
			} else if target.Val < current.Val {
				current = current.Left
			} else {
				current = current.Right
			}
		}

		return path
	}

	// Find paths to both nodes
	pathP := findPath(root, p)
	pathQ := findPath(root, q)

	// Find LCA by comparing paths
	var lca *TreeNode
	minLen := len(pathP)
	if len(pathQ) < minLen {
		minLen = len(pathQ)
	}

	for i := 0; i < minLen; i++ {
		if pathP[i].Val == pathQ[i].Val {
			lca = pathP[i]
		} else {
			break
		}
	}

	return lca
}

// lowestCommonAncestorWithValidation finds LCA in BST with input validation
// Time Complexity: O(h)
// Space Complexity: O(1)
func lowestCommonAncestorWithValidation(root, p, q *TreeNode) *TreeNode {
	// Check if target node exists in BST
	nodeExists := func(node, target *TreeNode) bool {
		current := node
		for current != nil {
			if target.Val == current.Val {
				return true
			} else if target.Val < current.Val {
				current = current.Left
			} else {
				current = current.Right
			}
		}
		return false
	}

	// Validate inputs
	if root == nil || p == nil || q == nil {
		return nil
	}

	// Validate that both nodes exist
	if !nodeExists(root, p) || !nodeExists(root, q) {
		return nil
	}

	// Find LCA using standard approach
	return lowestCommonAncestorIterative(root, p, q)
}

// Helper functions for testing

// createBSTFromSlice creates a BST from slice representation (level order)
func createBSTFromSlice(vals []interface{}) *TreeNode {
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

// findNodeByValue finds node with given value in BST
func findNodeByValue(root *TreeNode, value int) *TreeNode {
	current := root
	for current != nil {
		if value == current.Val {
			return current
		} else if value < current.Val {
			current = current.Left
		} else {
			current = current.Right
		}
	}
	return nil
}

// inorderTraversal gets inorder traversal of BST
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

// isValidBST validates that tree is a proper BST
func isValidBST(root *TreeNode) bool {
	var validate func(*TreeNode, int, int) bool
	validate = func(node *TreeNode, minVal, maxVal int) bool {
		if node == nil {
			return true
		}

		if node.Val <= minVal || node.Val >= maxVal {
			return false
		}

		return validate(node.Left, minVal, node.Val) && validate(node.Right, node.Val, maxVal)
	}

	const maxInt = int(^uint(0) >> 1)
	const minInt = -maxInt - 1
	return validate(root, minInt, maxInt)
}

// Test function
func testLowestCommonAncestor() {
	fmt.Println("Testing LCA functions:")

	// Create test BST: [6,2,8,0,4,7,9,null,null,3,5]
	//        6
	//      /   \
	//     2     8
	//   /  \   /  \
	//  0    4 7    9
	//      / \
	//     3   5

	root := &TreeNode{Val: 6}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 8}
	root.Left.Left = &TreeNode{Val: 0}
	root.Left.Right = &TreeNode{Val: 4}
	root.Right.Left = &TreeNode{Val: 7}
	root.Right.Right = &TreeNode{Val: 9}
	root.Left.Right.Left = &TreeNode{Val: 3}
	root.Left.Right.Right = &TreeNode{Val: 5}

	// Verify it's a valid BST
	fmt.Printf("Is valid BST: %t\n", isValidBST(root))
	fmt.Printf("BST structure (inorder): %v\n", inorderTraversal(root))

	// Test cases
	testCases := []struct {
		pVal        int
		qVal        int
		expectedVal int
		description string
	}{
		{2, 8, 6, "Different subtrees"},
		{2, 4, 2, "Ancestor-descendant relationship"},
		{3, 5, 4, "Both in same subtree"},
		{0, 9, 6, "Leaf nodes in different subtrees"},
		{7, 9, 8, "Both in right subtree"},
		{0, 3, 2, "Left subtree nodes"},
	}

	functions := []struct {
		name string
		fn   func(*TreeNode, *TreeNode, *TreeNode) *TreeNode
	}{
		{"Recursive", lowestCommonAncestorRecursive},
		{"Iterative", lowestCommonAncestorIterative},
		{"Path Finding", lowestCommonAncestorPathFinding},
		{"With Validation", lowestCommonAncestorWithValidation},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Printf("  LCA of %d and %d, expected: %d\n", tc.pVal, tc.qVal, tc.expectedVal)

		// Find actual node objects
		p := findNodeByValue(root, tc.pVal)
		q := findNodeByValue(root, tc.qVal)

		if p == nil || q == nil {
			fmt.Printf("  ERROR: Could not find nodes %d or %d\n", tc.pVal, tc.qVal)
			continue
		}

		for _, fn := range functions {
			lca := fn.fn(root, p, q)
			var resultVal *int
			if lca != nil {
				resultVal = &lca.Val
			}

			status := "PASSED"
			if resultVal == nil || *resultVal != tc.expectedVal {
				status = "FAILED"
			}

			if resultVal != nil {
				fmt.Printf("  %s: %d [%s]\n", fn.name, *resultVal, status)
			} else {
				fmt.Printf("  %s: nil [%s]\n", fn.name, status)
			}
		}
	}

	// Edge case tests
	fmt.Println("\nEdge case tests:")

	// Single node tree
	singleRoot := &TreeNode{Val: 5}
	lca := lowestCommonAncestorIterative(singleRoot, singleRoot, singleRoot)
	if lca != nil {
		fmt.Printf("Single node (self-ancestor): %d [Expected: 5]\n", lca.Val)
	} else {
		fmt.Printf("Single node (self-ancestor): nil [Expected: 5]\n")
	}

	// Two node tree
	twoRoot := &TreeNode{Val: 2}
	twoRoot.Left = &TreeNode{Val: 1}
	lca2 := lowestCommonAncestorIterative(twoRoot, twoRoot, twoRoot.Left)
	if lca2 != nil {
		fmt.Printf("Two nodes (root-leaf): %d [Expected: 2]\n", lca2.Val)
	} else {
		fmt.Printf("Two nodes (root-leaf): nil [Expected: 2]\n")
	}

	// Large BST performance test
	fmt.Println("\nPerformance test with larger BST:")
	largeBST := createBSTFromSlice([]interface{}{
		50, 30, 70, 20, 40, 60, 80, 10, 25, 35, 45, 55, 65, 75, 85,
	})

	if largeBST != nil {
		p := findNodeByValue(largeBST, 10)
		q := findNodeByValue(largeBST, 85)
		if p != nil && q != nil {
			lca := lowestCommonAncestorIterative(largeBST, p, q)
			if lca != nil {
				fmt.Printf("LCA of 10 and 85: %d [Expected: 50]\n", lca.Val)
			}
		}
	}

	fmt.Println("\nAll LCA tests completed!")
}

func main() {
	testLowestCommonAncestor()
}
