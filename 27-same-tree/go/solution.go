package main

import "fmt"

// TreeNode represents a binary tree node
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// isSameTreeRecursive checks if two binary trees are identical using recursion
func isSameTreeRecursive(p, q *TreeNode) bool {
	// Base case: both nodes are nil
	if p == nil && q == nil {
		return true
	}

	// One is nil, the other is not
	if p == nil || q == nil {
		return false
	}

	// Values are different
	if p.Val != q.Val {
		return false
	}

	// Recursively check left and right subtrees
	return isSameTreeRecursive(p.Left, q.Left) && isSameTreeRecursive(p.Right, q.Right)
}

// NodePair represents a pair of nodes for iterative traversal
type NodePair struct {
	First  *TreeNode
	Second *TreeNode
}

// isSameTreeIterative checks if two binary trees are identical using BFS
func isSameTreeIterative(p, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	}

	// Use slice as queue for BFS traversal
	queue := []NodePair{{First: p, Second: q}}

	for len(queue) > 0 {
		pair := queue[0]
		queue = queue[1:]

		node1, node2 := pair.First, pair.Second

		// Both are nil
		if node1 == nil && node2 == nil {
			continue
		}

		// One is nil, the other is not
		if node1 == nil || node2 == nil {
			return false
		}

		// Values are different
		if node1.Val != node2.Val {
			return false
		}

		// Add children to queue
		queue = append(queue, NodePair{First: node1.Left, Second: node2.Left})
		queue = append(queue, NodePair{First: node1.Right, Second: node2.Right})
	}

	return true
}

// isSameTreeStack checks if two binary trees are identical using stack-based DFS
func isSameTreeStack(p, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	}

	stack := []NodePair{{First: p, Second: q}}

	for len(stack) > 0 {
		pair := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		node1, node2 := pair.First, pair.Second

		// Both are nil
		if node1 == nil && node2 == nil {
			continue
		}

		// One is nil, the other is not
		if node1 == nil || node2 == nil {
			return false
		}

		// Values are different
		if node1.Val != node2.Val {
			return false
		}

		// Add children to stack
		stack = append(stack, NodePair{First: node1.Right, Second: node2.Right})
		stack = append(stack, NodePair{First: node1.Left, Second: node2.Left})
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
func testIsSameTree() {
	// Test case 1: Same trees [1,2,3]
	p1 := createTreeFromSlice([]interface{}{1, 2, 3})
	q1 := createTreeFromSlice([]interface{}{1, 2, 3})
	if !isSameTreeRecursive(p1, q1) || !isSameTreeIterative(p1, q1) || !isSameTreeStack(p1, q1) {
		fmt.Printf("Test 1 failed: expected true\n")
		return
	}

	// Test case 2: Different structure [1,2] vs [1,null,2]
	p2 := createTreeFromSlice([]interface{}{1, 2})
	q2 := createTreeFromSlice([]interface{}{1, nil, 2})
	if isSameTreeRecursive(p2, q2) || isSameTreeIterative(p2, q2) || isSameTreeStack(p2, q2) {
		fmt.Printf("Test 2 failed: expected false\n")
		return
	}

	// Test case 3: Different values [1,2,1] vs [1,1,2]
	p3 := createTreeFromSlice([]interface{}{1, 2, 1})
	q3 := createTreeFromSlice([]interface{}{1, 1, 2})
	if isSameTreeRecursive(p3, q3) || isSameTreeIterative(p3, q3) || isSameTreeStack(p3, q3) {
		fmt.Printf("Test 3 failed: expected false\n")
		return
	}

	// Test case 4: Both empty trees
	var p4, q4 *TreeNode = nil, nil
	if !isSameTreeRecursive(p4, q4) || !isSameTreeIterative(p4, q4) || !isSameTreeStack(p4, q4) {
		fmt.Printf("Test 4 failed: expected true\n")
		return
	}

	// Test case 5: One empty, one not
	p5 := createTreeFromSlice([]interface{}{1})
	var q5 *TreeNode = nil
	if isSameTreeRecursive(p5, q5) || isSameTreeIterative(p5, q5) || isSameTreeStack(p5, q5) {
		fmt.Printf("Test 5 failed: expected false\n")
		return
	}

	// Test case 6: Single node trees with same value
	p6 := createTreeFromSlice([]interface{}{1})
	q6 := createTreeFromSlice([]interface{}{1})
	if !isSameTreeRecursive(p6, q6) || !isSameTreeIterative(p6, q6) || !isSameTreeStack(p6, q6) {
		fmt.Printf("Test 6 failed: expected true\n")
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testIsSameTree()
}
