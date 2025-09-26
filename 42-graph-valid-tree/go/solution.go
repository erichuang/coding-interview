package main

import (
	"fmt"
)

// validTree determines if the given edges form a valid tree.
// Uses DFS with cycle detection approach.
// Time Complexity: O(n + E) where E = number of edges
// Space Complexity: O(n + E) for adjacency list and recursion stack
func validTree(n int, edges [][]int) bool {
	// A tree with n nodes must have exactly n-1 edges
	if len(edges) != n-1 {
		return false
	}

	// Build adjacency list
	graph := make([][]int, n)
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	// DFS to check connectivity and cycle detection
	visited := make([]bool, n)

	var dfs func(node, parent int) bool
	dfs = func(node, parent int) bool {
		visited[node] = true

		for _, neighbor := range graph[node] {
			if neighbor == parent {
				continue // Skip back edge to parent
			}

			if visited[neighbor] {
				return false // Cycle detected
			}

			if !dfs(neighbor, node) {
				return false
			}
		}

		return true
	}

	// Check if graph is connected and acyclic
	if !dfs(0, -1) {
		return false
	}

	// Check if all nodes are visited (connected)
	for _, v := range visited {
		if !v {
			return false
		}
	}

	return true
}

// UnionFind data structure for cycle detection
type UnionFind struct {
	parent []int
	rank   []int
}

// NewUnionFind creates a new UnionFind structure
func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	rank := make([]int, n)

	for i := 0; i < n; i++ {
		parent[i] = i
	}

	return &UnionFind{parent, rank}
}

// Find returns the root with path compression
func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

// Union connects two sets by rank
// Returns false if x and y are already in same set (cycle), true otherwise
func (uf *UnionFind) Union(x, y int) bool {
	rootX, rootY := uf.Find(x), uf.Find(y)

	if rootX == rootY {
		return false // Already connected - would create cycle
	}

	// Union by rank
	if uf.rank[rootX] < uf.rank[rootY] {
		uf.parent[rootX] = rootY
	} else if uf.rank[rootX] > uf.rank[rootY] {
		uf.parent[rootY] = rootX
	} else {
		uf.parent[rootY] = rootX
		uf.rank[rootX]++
	}

	return true
}

// validTreeUnionFind uses Union-Find for detecting cycles and connectivity.
// Time Complexity: O(n + E × α(n)) where α is inverse Ackermann
// Space Complexity: O(n) for Union-Find structure
func validTreeUnionFind(n int, edges [][]int) bool {
	// A tree with n nodes must have exactly n-1 edges
	if len(edges) != n-1 {
		return false
	}

	uf := NewUnionFind(n)

	// Process all edges
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		if !uf.Union(u, v) {
			return false // Cycle detected
		}
	}

	return true // No cycles and exactly n-1 edges means valid tree
}

// validTreeBFS uses BFS for connectivity check with edge count validation.
// Time Complexity: O(n + E)
// Space Complexity: O(n + E)
func validTreeBFS(n int, edges [][]int) bool {
	// A tree with n nodes must have exactly n-1 edges
	if len(edges) != n-1 {
		return false
	}

	// Special case: single node
	if n == 1 {
		return true
	}

	// Build adjacency list
	graph := make([][]int, n)
	for _, edge := range edges {
		u, v := edge[0], edge[1]
		graph[u] = append(graph[u], v)
		graph[v] = append(graph[v], u)
	}

	// BFS to check connectivity
	visited := make([]bool, n)
	queue := []int{0}
	visited[0] = true
	count := 1

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]

		for _, neighbor := range graph[node] {
			if !visited[neighbor] {
				visited[neighbor] = true
				queue = append(queue, neighbor)
				count++
			}
		}
	}

	// Check if all nodes are reachable
	return count == n
}

func main() {
	testCases := []struct {
		n        int
		edges    [][]int
		expected bool
	}{
		{5, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 4}}, true},
		{5, [][]int{{0, 1}, {1, 2}, {2, 3}, {1, 3}, {1, 4}}, false},
		{1, [][]int{}, true},
		{2, [][]int{{0, 1}}, true},
		{2, [][]int{}, false},
		{4, [][]int{{0, 1}, {2, 3}}, false},         // Disconnected
		{3, [][]int{{0, 1}, {1, 2}, {2, 0}}, false}, // Cycle
	}

	for i, tc := range testCases {
		result1 := validTree(tc.n, tc.edges)
		result2 := validTreeUnionFind(tc.n, tc.edges)
		result3 := validTreeBFS(tc.n, tc.edges)

		fmt.Printf("Test %d: n=%d, edges=%v\n", i+1, tc.n, tc.edges)
		fmt.Printf("DFS: %t, Union-Find: %t, BFS: %t, Expected: %t\n",
			result1, result2, result3, tc.expected)

		if result1 != tc.expected || result2 != tc.expected || result3 != tc.expected {
			fmt.Println("❌ Failed")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
