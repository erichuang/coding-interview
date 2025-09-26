package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// maxDepthRecursive calculates maximum depth using recursion (DFS)
func maxDepthRecursive(root *TreeNode) int {
	if root == nil {
		return 0
	}

	leftDepth := maxDepthRecursive(root.Left)
	rightDepth := maxDepthRecursive(root.Right)

	return 1 + max(leftDepth, rightDepth)
}

// maxDepthBFS calculates maximum depth using BFS (level-order traversal)
func maxDepthBFS(root *TreeNode) int {
	if root == nil {
		return 0
	}

	queue := []*TreeNode{root}
	depth := 0

	for len(queue) > 0 {
		depth++
		levelSize := len(queue)

		// Process all nodes at current level
		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]

			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}

	return depth
}

// NodeDepth represents a node with its depth
type NodeDepth struct {
	Node  *TreeNode
	Depth int
}

// maxDepthDFSIterative calculates maximum depth using iterative DFS with stack
func maxDepthDFSIterative(root *TreeNode) int {
	if root == nil {
		return 0
	}

	stack := []NodeDepth{{Node: root, Depth: 1}}
	maxDepth := 0

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		if current.Depth > maxDepth {
			maxDepth = current.Depth
		}

		if current.Node.Right != nil {
			stack = append(stack, NodeDepth{Node: current.Node.Right, Depth: current.Depth + 1})
		}
		if current.Node.Left != nil {
			stack = append(stack, NodeDepth{Node: current.Node.Left, Depth: current.Depth + 1})
		}
	}

	return maxDepth
}

// Helper function to find maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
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
func testMaxDepth() {
	// Test case 1: [3,9,20,null,null,15,7]
	root1 := createTreeFromSlice([]interface{}{3, 9, 20, nil, nil, 15, 7})
	expected1 := 3
	if maxDepthRecursive(root1) != expected1 ||
		maxDepthBFS(root1) != expected1 ||
		maxDepthDFSIterative(root1) != expected1 {
		fmt.Printf("Test 1 failed: expected %d\n", expected1)
		return
	}

	// Test case 2: [1,null,2]
	root2 := createTreeFromSlice([]interface{}{1, nil, 2})
	expected2 := 2
	if maxDepthRecursive(root2) != expected2 ||
		maxDepthBFS(root2) != expected2 ||
		maxDepthDFSIterative(root2) != expected2 {
		fmt.Printf("Test 2 failed: expected %d\n", expected2)
		return
	}

	// Test case 3: Empty tree
	var root3 *TreeNode = nil
	expected3 := 0
	if maxDepthRecursive(root3) != expected3 ||
		maxDepthBFS(root3) != expected3 ||
		maxDepthDFSIterative(root3) != expected3 {
		fmt.Printf("Test 3 failed: expected %d\n", expected3)
		return
	}

	// Test case 4: Single node
	root4 := createTreeFromSlice([]interface{}{1})
	expected4 := 1
	if maxDepthRecursive(root4) != expected4 ||
		maxDepthBFS(root4) != expected4 ||
		maxDepthDFSIterative(root4) != expected4 {
		fmt.Printf("Test 4 failed: expected %d\n", expected4)
		return
	}

	// Test case 5: Complete binary tree
	root5 := createTreeFromSlice([]interface{}{1, 2, 3, 4, 5, 6, 7})
	expected5 := 3
	if maxDepthRecursive(root5) != expected5 ||
		maxDepthBFS(root5) != expected5 ||
		maxDepthDFSIterative(root5) != expected5 {
		fmt.Printf("Test 5 failed: expected %d\n", expected5)
		return
	}

	// Test case 6: Left skewed tree
	root6 := createTreeFromSlice([]interface{}{1, 2, nil, 3, nil})
	expected6 := 3
	if maxDepthRecursive(root6) != expected6 ||
		maxDepthBFS(root6) != expected6 ||
		maxDepthDFSIterative(root6) != expected6 {
		fmt.Printf("Test 6 failed: expected %d\n", expected6)
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testMaxDepth()
}
