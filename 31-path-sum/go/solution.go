package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// hasPathSumRecursive checks if tree has root-to-leaf path with target sum using recursion
// Time Complexity: O(n) where n is the number of nodes
// Space Complexity: O(h) where h is the height of the tree
func hasPathSumRecursive(root *TreeNode, targetSum int) bool {
	// Base case: empty tree
	if root == nil {
		return false
	}

	// Check if it's a leaf node
	if root.Left == nil && root.Right == nil {
		return root.Val == targetSum
	}

	// Recursively check left and right subtrees with updated sum
	remainingSum := targetSum - root.Val
	return hasPathSumRecursive(root.Left, remainingSum) || hasPathSumRecursive(root.Right, remainingSum)
}

// NodeSum represents a node with its remaining sum
type NodeSum struct {
	Node      *TreeNode
	Remaining int
}

// hasPathSumIterativeDFS checks if tree has root-to-leaf path with target sum using iterative DFS
// Time Complexity: O(n)
// Space Complexity: O(n) for stack
func hasPathSumIterativeDFS(root *TreeNode, targetSum int) bool {
	if root == nil {
		return false
	}

	// Stack stores NodeSum structs
	stack := []NodeSum{{Node: root, Remaining: targetSum - root.Val}}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		node := current.Node
		remaining := current.Remaining

		// Check if it's a leaf node
		if node.Left == nil && node.Right == nil {
			if remaining == 0 {
				return true
			}
		}

		// Add children to stack
		if node.Right != nil {
			stack = append(stack, NodeSum{Node: node.Right, Remaining: remaining - node.Right.Val})
		}
		if node.Left != nil {
			stack = append(stack, NodeSum{Node: node.Left, Remaining: remaining - node.Left.Val})
		}
	}

	return false
}

// hasPathSumBFS checks if tree has root-to-leaf path with target sum using BFS
// Time Complexity: O(n)
// Space Complexity: O(w) where w is the maximum width of the tree
func hasPathSumBFS(root *TreeNode, targetSum int) bool {
	if root == nil {
		return false
	}

	// Queue stores NodeSum structs
	queue := []NodeSum{{Node: root, Remaining: targetSum - root.Val}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		node := current.Node
		remaining := current.Remaining

		// Check if it's a leaf node
		if node.Left == nil && node.Right == nil {
			if remaining == 0 {
				return true
			}
		}

		// Add children to queue
		if node.Left != nil {
			queue = append(queue, NodeSum{Node: node.Left, Remaining: remaining - node.Left.Val})
		}
		if node.Right != nil {
			queue = append(queue, NodeSum{Node: node.Right, Remaining: remaining - node.Right.Val})
		}
	}

	return false
}

// hasPathSumWithPath checks if tree has root-to-leaf path with target sum and returns the path
// Time Complexity: O(n)
// Space Complexity: O(n)
func hasPathSumWithPath(root *TreeNode, targetSum int) (bool, []int) {
	if root == nil {
		return false, []int{}
	}

	var dfs func(node *TreeNode, remaining int, path []int) (bool, []int)
	dfs = func(node *TreeNode, remaining int, path []int) (bool, []int) {
		if node == nil {
			return false, []int{}
		}

		// Add current node to path
		currentPath := append(path, node.Val)

		// Check if it's a leaf node
		if node.Left == nil && node.Right == nil {
			if node.Val == remaining {
				return true, currentPath
			}
			return false, []int{}
		}

		// Check left subtree
		if found, resultPath := dfs(node.Left, remaining-node.Val, currentPath); found {
			return true, resultPath
		}

		// Check right subtree
		if found, resultPath := dfs(node.Right, remaining-node.Val, currentPath); found {
			return true, resultPath
		}

		return false, []int{}
	}

	return dfs(root, targetSum, []int{})
}

// findAllPathSums finds all root-to-leaf paths with their sums
func findAllPathSums(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	var result [][]int

	var dfs func(node *TreeNode, path []int)
	dfs = func(node *TreeNode, path []int) {
		if node == nil {
			return
		}

		currentPath := append(path, node.Val)

		// If it's a leaf node, add path to result
		if node.Left == nil && node.Right == nil {
			pathCopy := make([]int, len(currentPath))
			copy(pathCopy, currentPath)
			result = append(result, pathCopy)
			return
		}

		// Traverse children
		dfs(node.Left, currentPath)
		dfs(node.Right, currentPath)
	}

	dfs(root, []int{})
	return result
}

// Helper function to calculate sum of a slice
func sum(arr []int) int {
	total := 0
	for _, val := range arr {
		total += val
	}
	return total
}

// Test function
func testHasPathSum() {
	fmt.Println("Testing path sum functions:")

	// Test case 1: Standard case with path
	// Tree: [5,4,8,11,null,13,4,7,2,null,null,null,1]
	root1 := &TreeNode{Val: 5}
	root1.Left = &TreeNode{Val: 4}
	root1.Right = &TreeNode{Val: 8}
	root1.Left.Left = &TreeNode{Val: 11}
	root1.Left.Left.Left = &TreeNode{Val: 7}
	root1.Left.Left.Right = &TreeNode{Val: 2}
	root1.Right.Left = &TreeNode{Val: 13}
	root1.Right.Right = &TreeNode{Val: 4}
	root1.Right.Right.Right = &TreeNode{Val: 1}

	// Test case 2: No valid path
	root2 := &TreeNode{Val: 1}
	root2.Left = &TreeNode{Val: 2}
	root2.Right = &TreeNode{Val: 3}

	// Test case 3: Empty tree
	var root3 *TreeNode = nil

	// Test case 4: Single node matching target
	root4 := &TreeNode{Val: 5}

	// Test case 5: Single node not matching target
	root5 := &TreeNode{Val: 3}

	// Test case 6: Negative values
	root6 := &TreeNode{Val: -3}
	root6.Left = &TreeNode{Val: 9}
	root6.Right = &TreeNode{Val: -6}
	root6.Left.Left = &TreeNode{Val: 4}
	root6.Left.Right = &TreeNode{Val: 2}

	testCases := []struct {
		root        *TreeNode
		target      int
		expected    bool
		description string
	}{
		{root1, 22, true, "Standard case with valid path"},
		{root1, 26, true, "Alternative path (5->8->13)"},
		{root2, 5, false, "No valid path"},
		{root3, 0, false, "Empty tree"},
		{root4, 5, true, "Single node matching"},
		{root5, 5, false, "Single node not matching"},
		{root6, 10, true, "Negative values (-3->9->4)"},
	}

	functions := []struct {
		name string
		fn   func(*TreeNode, int) bool
	}{
		{"Recursive", hasPathSumRecursive},
		{"Iterative DFS", hasPathSumIterativeDFS},
		{"BFS", hasPathSumBFS},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Printf("  Target sum: %d, Expected: %t\n", tc.target, tc.expected)

		for _, fn := range functions {
			result := fn.fn(tc.root, tc.target)
			status := "PASSED"
			if result != tc.expected {
				status = "FAILED"
			}
			fmt.Printf("  %s: %t [%s]\n", fn.name, result, status)
		}

		// Test path finding function for valid cases
		if tc.expected {
			found, path := hasPathSumWithPath(tc.root, tc.target)
			if found {
				pathSum := sum(path)
				fmt.Printf("  Found path: %v (sum: %d)\n", path, pathSum)
			} else {
				fmt.Printf("  Path finding failed!\n")
			}
		}

		// Show all paths for first test case
		if i == 0 {
			fmt.Printf("  All root-to-leaf paths:\n")
			allPaths := findAllPathSums(tc.root)
			for j, path := range allPaths {
				pathSum := sum(path)
				fmt.Printf("    Path %d: %v (sum: %d)\n", j+1, path, pathSum)
			}
		}
	}

	fmt.Println("\nAll path sum tests completed!")
}

func main() {
	testHasPathSum()
}
