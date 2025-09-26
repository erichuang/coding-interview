package main

import (
	"fmt"
	"sort"
)

// Node represents a node in the undirected graph
type Node struct {
	Val       int
	Neighbors []*Node
}

// cloneGraphDFS clones graph using depth-first search with recursion
// Time: O(V + E), Space: O(V) for hash map + recursion stack
func cloneGraphDFS(node *Node) *Node {
	if node == nil {
		return nil
	}

	// Hash map to store mapping from original node to cloned node
	cloned := make(map[*Node]*Node)

	var dfs func(*Node) *Node
	dfs = func(original *Node) *Node {
		// If already cloned, return the cloned version
		if clone, exists := cloned[original]; exists {
			return clone
		}

		// Create new node with same value
		clone := &Node{Val: original.Val}
		cloned[original] = clone

		// Recursively clone all neighbors
		for _, neighbor := range original.Neighbors {
			clone.Neighbors = append(clone.Neighbors, dfs(neighbor))
		}

		return clone
	}

	return dfs(node)
}

// cloneGraphBFS clones graph using breadth-first search
// Time: O(V + E), Space: O(V) for hash map + queue
func cloneGraphBFS(node *Node) *Node {
	if node == nil {
		return nil
	}

	// Hash map to store mapping from original to cloned nodes
	cloned := make(map[*Node]*Node)

	// Start with the given node
	queue := []*Node{node}
	cloned[node] = &Node{Val: node.Val}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Process all neighbors of current node
		for _, neighbor := range current.Neighbors {
			if _, exists := cloned[neighbor]; !exists {
				// Clone the neighbor and add to queue for processing
				cloned[neighbor] = &Node{Val: neighbor.Val}
				queue = append(queue, neighbor)
			}

			// Add the cloned neighbor to current cloned node's neighbors
			cloned[current].Neighbors = append(cloned[current].Neighbors, cloned[neighbor])
		}
	}

	return cloned[node]
}

// cloneGraphIterativeDFS clones graph using iterative DFS with stack
// Time: O(V + E), Space: O(V) for hash map + stack
func cloneGraphIterativeDFS(node *Node) *Node {
	if node == nil {
		return nil
	}

	// Hash map to store mapping from original to cloned nodes
	cloned := make(map[*Node]*Node)

	// Stack for DFS traversal
	stack := []*Node{node}
	cloned[node] = &Node{Val: node.Val}

	for len(stack) > 0 {
		current := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// Process all neighbors of current node
		for _, neighbor := range current.Neighbors {
			if _, exists := cloned[neighbor]; !exists {
				// Clone the neighbor and add to stack for processing
				cloned[neighbor] = &Node{Val: neighbor.Val}
				stack = append(stack, neighbor)
			}

			// Add the cloned neighbor to current cloned node's neighbors
			cloned[current].Neighbors = append(cloned[current].Neighbors, cloned[neighbor])
		}
	}

	return cloned[node]
}

// cloneGraphOptimized clones graph with optimized single-pass DFS
// Time: O(V + E), Space: O(V)
func cloneGraphOptimized(node *Node) *Node {
	if node == nil {
		return nil
	}

	visited := make(map[*Node]*Node)

	var clone func(*Node) *Node
	clone = func(original *Node) *Node {
		if clonedNode, exists := visited[original]; exists {
			return clonedNode
		}

		// Create clone and mark as visited immediately
		clonedNode := &Node{Val: original.Val}
		visited[original] = clonedNode

		// Clone neighbors
		for _, neighbor := range original.Neighbors {
			clonedNode.Neighbors = append(clonedNode.Neighbors, clone(neighbor))
		}

		return clonedNode
	}

	return clone(node)
}

// Helper function to build graph from adjacency list
func buildGraphFromAdjList(adjList [][]int) *Node {
	if len(adjList) == 0 {
		return nil
	}

	// Create all nodes first
	nodes := make(map[int]*Node)
	for i := 0; i < len(adjList); i++ {
		nodes[i+1] = &Node{Val: i + 1} // 1-indexed
	}

	// Connect neighbors
	for i, neighbors := range adjList {
		nodeVal := i + 1
		for _, neighborVal := range neighbors {
			nodes[nodeVal].Neighbors = append(nodes[nodeVal].Neighbors, nodes[neighborVal])
		}
	}

	return nodes[1]
}

// Helper function to convert graph back to adjacency list
func graphToAdjList(node *Node) [][]int {
	if node == nil {
		return [][]int{}
	}

	visited := make(map[int]bool)
	adjList := make(map[int][]int)

	var dfs func(*Node)
	dfs = func(current *Node) {
		if visited[current.Val] {
			return
		}

		visited[current.Val] = true
		neighbors := make([]int, len(current.Neighbors))
		for i, neighbor := range current.Neighbors {
			neighbors[i] = neighbor.Val
		}
		sort.Ints(neighbors) // Sort for consistent output
		adjList[current.Val] = neighbors

		for _, neighbor := range current.Neighbors {
			dfs(neighbor)
		}
	}

	dfs(node)

	// Convert to list format (1-indexed)
	maxVal := 0
	for val := range adjList {
		if val > maxVal {
			maxVal = val
		}
	}

	result := make([][]int, maxVal)
	for i := 1; i <= maxVal; i++ {
		if neighbors, exists := adjList[i]; exists {
			result[i-1] = neighbors
		} else {
			result[i-1] = []int{}
		}
	}

	return result
}

// Helper function to verify clone correctness
func verifyCloneCorrectness(original, clone *Node) bool {
	if original == nil && clone == nil {
		return true
	}
	if original == nil || clone == nil {
		return false
	}

	// Check structure
	originalAdj := graphToAdjList(original)
	cloneAdj := graphToAdjList(clone)

	if !slicesEqual(originalAdj, cloneAdj) {
		return false
	}

	// Check that nodes are different objects
	visitedOriginal := make(map[*Node]bool)
	visitedClone := make(map[*Node]bool)

	var collectNodes func(*Node, map[*Node]bool)
	collectNodes = func(node *Node, visited map[*Node]bool) {
		if node == nil || visited[node] {
			return
		}
		visited[node] = true
		for _, neighbor := range node.Neighbors {
			collectNodes(neighbor, visited)
		}
	}

	collectNodes(original, visitedOriginal)
	collectNodes(clone, visitedClone)

	// Should have no overlapping object pointers
	for node := range visitedOriginal {
		if visitedClone[node] {
			return false
		}
	}

	return true
}

// Helper function to compare 2D slices
func slicesEqual(a, b [][]int) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if len(a[i]) != len(b[i]) {
			return false
		}
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				return false
			}
		}
	}

	return true
}

// Test function
func testCloneGraph() {
	fmt.Println("Testing clone graph functions:")

	methods := []struct {
		name string
		fn   func(*Node) *Node
	}{
		{"DFS Recursive", cloneGraphDFS},
		{"BFS", cloneGraphBFS},
		{"Iterative DFS", cloneGraphIterativeDFS},
		{"Optimized DFS", cloneGraphOptimized},
	}

	// Test case 1: Standard 4-node graph [[2,4],[1,3],[2,4],[1,3]]
	adjList1 := [][]int{{2, 4}, {1, 3}, {2, 4}, {1, 3}}
	graph1 := buildGraphFromAdjList(adjList1)

	fmt.Println("\nTest case 1: Standard 4-node graph")
	fmt.Printf("  Input: %v\n", adjList1)

	for _, method := range methods {
		cloned := method.fn(graph1)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph1, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, adjList1) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Test case 2: Single node with no neighbors [[]]
	adjList2 := [][]int{{}}
	graph2 := buildGraphFromAdjList(adjList2)

	fmt.Println("\nTest case 2: Single node with no neighbors")
	fmt.Printf("  Input: %v\n", adjList2)

	for _, method := range methods {
		cloned := method.fn(graph2)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph2, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, adjList2) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Test case 3: Empty graph
	var graph3 *Node = nil

	fmt.Println("\nTest case 3: Empty graph")
	fmt.Println("  Input: []")

	for _, method := range methods {
		cloned := method.fn(graph3)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph3, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, [][]int{}) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Test case 4: Two connected nodes [[2],[1]]
	adjList4 := [][]int{{2}, {1}}
	graph4 := buildGraphFromAdjList(adjList4)

	fmt.Println("\nTest case 4: Two connected nodes")
	fmt.Printf("  Input: %v\n", adjList4)

	for _, method := range methods {
		cloned := method.fn(graph4)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph4, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, adjList4) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Test case 5: Triangle graph [[2,3],[1,3],[1,2]]
	adjList5 := [][]int{{2, 3}, {1, 3}, {1, 2}}
	graph5 := buildGraphFromAdjList(adjList5)

	fmt.Println("\nTest case 5: Triangle graph")
	fmt.Printf("  Input: %v\n", adjList5)

	for _, method := range methods {
		cloned := method.fn(graph5)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph5, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, adjList5) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Test case 6: Linear chain [[2],[1,3],[2,4],[3]]
	adjList6 := [][]int{{2}, {1, 3}, {2, 4}, {3}}
	graph6 := buildGraphFromAdjList(adjList6)

	fmt.Println("\nTest case 6: Linear chain")
	fmt.Printf("  Input: %v\n", adjList6)

	for _, method := range methods {
		cloned := method.fn(graph6)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graph6, cloned)

		status := "PASSED"
		if !slicesEqual(resultAdj, adjList6) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %v [Deep Copy: %t] [%s]\n", method.name, resultAdj, isCorrect, status)
	}

	// Performance test with larger graph
	fmt.Println("\nPerformance test: Complete graph with 10 nodes")

	// Create complete graph where every node connects to every other node
	adjListLarge := make([][]int, 10)
	for i := 0; i < 10; i++ {
		for j := 1; j <= 10; j++ {
			if j != i+1 { // Don't connect to self
				adjListLarge[i] = append(adjListLarge[i], j)
			}
		}
	}

	graphLarge := buildGraphFromAdjList(adjListLarge)

	fmt.Println("  Graph has 10 nodes, each connected to 9 others (90 total edges)")

	for _, method := range methods {
		cloned := method.fn(graphLarge)
		resultAdj := graphToAdjList(cloned)
		isCorrect := verifyCloneCorrectness(graphLarge, cloned)

		nodesCount := len(resultAdj)
		edgesCount := 0
		for _, neighbors := range resultAdj {
			edgesCount += len(neighbors)
		}
		edgesCount /= 2 // Each edge counted twice in undirected graph

		status := "PASSED"
		if !slicesEqual(resultAdj, adjListLarge) || !isCorrect {
			status = "FAILED"
		}

		fmt.Printf("  %s: %d nodes, %d edges [Deep Copy: %t] [%s]\n",
			method.name, nodesCount, edgesCount, isCorrect, status)
	}

	fmt.Println("\nAll clone graph tests completed!")
}

func main() {
	testCloneGraph()
}
