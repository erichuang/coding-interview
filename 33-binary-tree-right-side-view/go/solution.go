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

// rightSideViewBFS gets right side view using BFS level order traversal
// Time Complexity: O(n) where n is the number of nodes
// Space Complexity: O(w) where w is the maximum width of the tree
func rightSideViewBFS(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	var result []int
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)
		var rightmostVal int

		// Process all nodes at current level
		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]
			rightmostVal = node.Val // Last node processed is rightmost

			// Add children for next level
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}

		result = append(result, rightmostVal)
	}

	return result
}

// rightSideViewDFS gets right side view using DFS with reverse preorder traversal
// Time Complexity: O(n)
// Space Complexity: O(h) where h is the height of the tree
func rightSideViewDFS(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	var result []int

	var dfs func(*TreeNode, int)
	dfs = func(node *TreeNode, level int) {
		if node == nil {
			return
		}

		// If this is the first node we see at this level, it's the rightmost
		if level == len(result) {
			result = append(result, node.Val)
		}

		// Visit right first, then left (reverse preorder)
		dfs(node.Right, level+1)
		dfs(node.Left, level+1)
	}

	dfs(root, 0)
	return result
}

// NodeLevel represents a node with its level
type NodeLevel struct {
	Node  *TreeNode
	Level int
}

// rightSideViewLevelTracking gets right side view using BFS with explicit level tracking
// Time Complexity: O(n)
// Space Complexity: O(w)
func rightSideViewLevelTracking(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	var result []int
	queue := []NodeLevel{{Node: root, Level: 0}}
	levelRightmost := make(map[int]int) // level -> rightmost value

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		node := current.Node
		level := current.Level

		// Update rightmost value for this level
		levelRightmost[level] = node.Val

		// Add children with next level
		if node.Left != nil {
			queue = append(queue, NodeLevel{Node: node.Left, Level: level + 1})
		}
		if node.Right != nil {
			queue = append(queue, NodeLevel{Node: node.Right, Level: level + 1})
		}
	}

	// Convert map to slice
	maxLevel := -1
	for level := range levelRightmost {
		if level > maxLevel {
			maxLevel = level
		}
	}

	for level := 0; level <= maxLevel; level++ {
		result = append(result, levelRightmost[level])
	}

	return result
}

// rightSideViewIterativeDFS gets right side view using iterative DFS with stack
// Time Complexity: O(n)
// Space Complexity: O(h)
func rightSideViewIterativeDFS(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	var result []int
	stack := []NodeLevel{{Node: root, Level: 0}}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		node := current.Node
		level := current.Level

		// If this is the first node we see at this level, it's the rightmost
		if level == len(result) {
			result = append(result, node.Val)
		}

		// Add left first, then right (so right is processed first due to stack LIFO)
		if node.Left != nil {
			stack = append(stack, NodeLevel{Node: node.Left, Level: level + 1})
		}
		if node.Right != nil {
			stack = append(stack, NodeLevel{Node: node.Right, Level: level + 1})
		}
	}

	return result
}

// CoordinateInfo represents node position information
type CoordinateInfo struct {
	Value int
	Level int
	HPos  int
}

// NodeCoordinate represents a node with its coordinates
type NodeCoordinate struct {
	Node  *TreeNode
	Level int
	HPos  int
}

// rightSideViewWithCoordinates gets right side view with additional coordinate information
// Time Complexity: O(n)
// Space Complexity: O(w)
func rightSideViewWithCoordinates(root *TreeNode) []CoordinateInfo {
	if root == nil {
		return []CoordinateInfo{}
	}

	levelRightmost := make(map[int]CoordinateInfo) // level -> rightmost coordinate info
	queue := []NodeCoordinate{{Node: root, Level: 0, HPos: 0}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		node := current.Node
		level := current.Level
		hPos := current.HPos

		// Update rightmost for this level if this position is more to the right
		if existing, exists := levelRightmost[level]; !exists || hPos > existing.HPos {
			levelRightmost[level] = CoordinateInfo{Value: node.Val, Level: level, HPos: hPos}
		}

		// Add children
		if node.Left != nil {
			queue = append(queue, NodeCoordinate{Node: node.Left, Level: level + 1, HPos: hPos * 2})
		}
		if node.Right != nil {
			queue = append(queue, NodeCoordinate{Node: node.Right, Level: level + 1, HPos: hPos*2 + 1})
		}
	}

	// Convert to result format
	var result []CoordinateInfo
	maxLevel := -1
	for level := range levelRightmost {
		if level > maxLevel {
			maxLevel = level
		}
	}

	for level := 0; level <= maxLevel; level++ {
		result = append(result, levelRightmost[level])
	}

	return result
}

// Helper function to extract values from coordinate info
func extractValues(coords []CoordinateInfo) []int {
	values := make([]int, len(coords))
	for i, coord := range coords {
		values[i] = coord.Value
	}
	return values
}

// Test function
func testRightSideView() {
	fmt.Println("Testing right side view functions:")

	// Test case 1: Standard case [1,2,3,null,5,null,4]
	root1 := &TreeNode{Val: 1}
	root1.Left = &TreeNode{Val: 2}
	root1.Right = &TreeNode{Val: 3}
	root1.Left.Right = &TreeNode{Val: 5}
	root1.Right.Right = &TreeNode{Val: 4}
	expected1 := []int{1, 3, 4}

	// Test case 2: Right skewed [1,null,3]
	root2 := &TreeNode{Val: 1}
	root2.Right = &TreeNode{Val: 3}
	expected2 := []int{1, 3}

	// Test case 3: Empty tree
	var root3 *TreeNode = nil
	expected3 := []int{}

	// Test case 4: Single node
	root4 := &TreeNode{Val: 1}
	expected4 := []int{1}

	// Test case 5: Left skewed tree
	root5 := &TreeNode{Val: 1}
	root5.Left = &TreeNode{Val: 2}
	root5.Left.Left = &TreeNode{Val: 3}
	expected5 := []int{1, 2, 3}

	// Test case 6: Complete binary tree
	root6 := &TreeNode{Val: 1}
	root6.Left = &TreeNode{Val: 2}
	root6.Right = &TreeNode{Val: 3}
	root6.Left.Left = &TreeNode{Val: 4}
	root6.Left.Right = &TreeNode{Val: 5}
	root6.Right.Left = &TreeNode{Val: 6}
	root6.Right.Right = &TreeNode{Val: 7}
	expected6 := []int{1, 3, 7}

	// Test case 7: Complex tree with left deeper than right
	root7 := &TreeNode{Val: 1}
	root7.Left = &TreeNode{Val: 2}
	root7.Right = &TreeNode{Val: 3}
	root7.Left.Left = &TreeNode{Val: 4}
	root7.Left.Left.Right = &TreeNode{Val: 5}
	expected7 := []int{1, 3, 4, 5}

	testCases := []struct {
		root        *TreeNode
		expected    []int
		description string
	}{
		{root1, expected1, "Standard case"},
		{root2, expected2, "Right skewed"},
		{root3, expected3, "Empty tree"},
		{root4, expected4, "Single node"},
		{root5, expected5, "Left skewed"},
		{root6, expected6, "Complete tree"},
		{root7, expected7, "Left deeper than right"},
	}

	functions := []struct {
		name string
		fn   func(*TreeNode) []int
	}{
		{"BFS", rightSideViewBFS},
		{"DFS", rightSideViewDFS},
		{"Level Tracking", rightSideViewLevelTracking},
		{"Iterative DFS", rightSideViewIterativeDFS},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Printf("  Expected: %v\n", tc.expected)

		for _, fn := range functions {
			result := fn.fn(tc.root)
			status := "PASSED"
			if !reflect.DeepEqual(result, tc.expected) {
				status = "FAILED"
			}
			fmt.Printf("  %s: %v [%s]\n", fn.name, result, status)
		}

		// Test coordinate function for non-empty trees
		if tc.root != nil {
			coords := rightSideViewWithCoordinates(tc.root)
			coordValues := extractValues(coords)
			coordStatus := "PASSED"
			if !reflect.DeepEqual(coordValues, tc.expected) {
				coordStatus = "FAILED"
			}
			fmt.Printf("  With Coordinates: %v -> %v [%s]\n", coords, coordValues, coordStatus)
		}
	}

	// Performance test with larger tree
	fmt.Println("\nPerformance test with larger tree:")
	largeRoot := &TreeNode{Val: 1}
	current := largeRoot
	for i := 2; i <= 100; i++ {
		current.Right = &TreeNode{Val: i}
		current = current.Right
	}

	result := rightSideViewBFS(largeRoot)
	fmt.Printf("Large right-skewed tree (100 nodes): %d levels, rightmost values: [%d...%d]\n",
		len(result), result[0], result[len(result)-1])

	fmt.Println("\nAll right side view tests completed!")
}

func main() {
	testRightSideView()
}
