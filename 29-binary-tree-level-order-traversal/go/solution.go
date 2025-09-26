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

// levelOrderBFS performs level order traversal using BFS with queue
// Time Complexity: O(n) where n is the number of nodes
// Space Complexity: O(w) where w is the maximum width of the tree
func levelOrderBFS(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	var result [][]int
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		var levelValues []int

		// Process all nodes at current level
		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]
			levelValues = append(levelValues, node.Val)

			// Add children for next level
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		result = append(result, levelValues)
	}

	return result
}

// levelOrderDFS performs level order traversal using DFS with level tracking
// Time Complexity: O(n)
// Space Complexity: O(h) where h is the height of the tree
func levelOrderDFS(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	var result [][]int
	dfs(root, 0, &result)
	return result
}

func dfs(node *TreeNode, level int, result *[][]int) {
	if node == nil {
		return
	}

	// Add new level if this is the first node at this level
	if level >= len(*result) {
		*result = append(*result, []int{})
	}

	// Add current node to its level
	(*result)[level] = append((*result)[level], node.Val)

	// Traverse children
	dfs(node.Left, level+1, result)
	dfs(node.Right, level+1, result)
}

// levelOrderTwoQueues performs level order traversal using two queues approach
// Time Complexity: O(n)
// Space Complexity: O(w) where w is the maximum width of the tree
func levelOrderTwoQueues(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	var result [][]int
	currentLevel := []*TreeNode{root}

	for len(currentLevel) > 0 {
		var nextLevel []*TreeNode
		var levelValues []int

		for _, node := range currentLevel {
			levelValues = append(levelValues, node.Val)

			if node.Left != nil {
				nextLevel = append(nextLevel, node.Left)
			}
			if node.Right != nil {
				nextLevel = append(nextLevel, node.Right)
			}
		}

		result = append(result, levelValues)
		currentLevel = nextLevel
	}

	return result
}

// NodeLevel represents a node with its level
type NodeLevel struct {
	Node  *TreeNode
	Level int
}

// levelOrderIterativeLevels performs level order traversal using iterative approach with explicit level tracking
// Time Complexity: O(n)
// Space Complexity: O(n)
func levelOrderIterativeLevels(root *TreeNode) [][]int {
	if root == nil {
		return [][]int{}
	}

	var result [][]int
	queue := []NodeLevel{{Node: root, Level: 0}}

	for len(queue) > 0 {
		nodeLevel := queue[0]
		queue = queue[1:]

		node := nodeLevel.Node
		level := nodeLevel.Level

		// Add new level if needed
		if level >= len(result) {
			result = append(result, []int{})
		}

		result[level] = append(result[level], node.Val)

		// Add children with next level
		if node.Left != nil {
			queue = append(queue, NodeLevel{Node: node.Left, Level: level + 1})
		}
		if node.Right != nil {
			queue = append(queue, NodeLevel{Node: node.Right, Level: level + 1})
		}
	}

	return result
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
func testLevelOrder() {
	fmt.Println("Testing level order traversal functions:")

	// Test case 1: [3,9,20,null,null,15,7]
	root1 := createTreeFromSlice([]interface{}{3, 9, 20, nil, nil, 15, 7})
	expected1 := [][]int{{3}, {9, 20}, {15, 7}}

	// Test case 2: Single node
	root2 := createTreeFromSlice([]interface{}{1})
	expected2 := [][]int{{1}}

	// Test case 3: Empty tree
	var root3 *TreeNode = nil
	expected3 := [][]int{}

	// Test case 4: Left skewed tree
	root4 := createTreeFromSlice([]interface{}{1, 2, nil, 3})
	expected4 := [][]int{{1}, {2}, {3}}

	// Test case 5: Right skewed tree
	root5 := createTreeFromSlice([]interface{}{1, nil, 2, nil, 3})
	expected5 := [][]int{{1}, {2}, {3}}

	// Test case 6: Complete binary tree
	root6 := createTreeFromSlice([]interface{}{1, 2, 3, 4, 5, 6, 7})
	expected6 := [][]int{{1}, {2, 3}, {4, 5, 6, 7}}

	testCases := []struct {
		root        *TreeNode
		expected    [][]int
		description string
	}{
		{root1, expected1, "Standard case"},
		{root2, expected2, "Single node"},
		{root3, expected3, "Empty tree"},
		{root4, expected4, "Left skewed"},
		{root5, expected5, "Right skewed"},
		{root6, expected6, "Complete tree"},
	}

	functions := []struct {
		name string
		fn   func(*TreeNode) [][]int
	}{
		{"BFS", levelOrderBFS},
		{"DFS", levelOrderDFS},
		{"Two queues", levelOrderTwoQueues},
		{"Iterative levels", levelOrderIterativeLevels},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		for _, fn := range functions {
			result := fn.fn(tc.root)
			status := "PASS"
			if !reflect.DeepEqual(result, tc.expected) {
				status = "FAIL"
				fmt.Printf("  %s: %s - expected %v, got %v\n", fn.name, status, tc.expected, result)
			} else {
				fmt.Printf("  %s: %s\n", fn.name, status)
			}
		}
	}

	// Additional test: Large tree
	fmt.Println("\nAdditional test: Larger tree")
	largeRoot := createTreeFromSlice([]interface{}{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	result := levelOrderBFS(largeRoot)
	expected := [][]int{{1}, {2, 3}, {4, 5, 6, 7}, {8, 9, 10, 11, 12, 13, 14, 15}}
	if reflect.DeepEqual(result, expected) {
		fmt.Println("Large tree test: PASS")
	} else {
		fmt.Printf("Large tree test: FAIL - expected %v, got %v\n", expected, result)
	}
}

func main() {
	testLevelOrder()
}
