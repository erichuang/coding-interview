package main

import (
	"fmt"
)

// numIslandsDFS solves using depth-first search
// Time: O(m × n), Space: O(m × n) for recursion stack
func numIslandsDFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	m, n := len(grid), len(grid[0])
	count := 0

	var dfs func(int, int)
	dfs = func(i, j int) {
		// Base case: out of bounds or water/visited
		if i < 0 || i >= m || j < 0 || j >= n || grid[i][j] != '1' {
			return
		}

		// Mark as visited by changing to '0'
		grid[i][j] = '0'

		// Explore all 4 directions
		dfs(i+1, j) // down
		dfs(i-1, j) // up
		dfs(i, j+1) // right
		dfs(i, j-1) // left
	}

	// Iterate through each cell
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				count++
				dfs(i, j) // Explore the entire island
			}
		}
	}

	return count
}

// Point represents a coordinate
type Point struct {
	x, y int
}

// numIslandsBFS solves using breadth-first search
// Time: O(m × n), Space: O(min(m, n)) for queue
func numIslandsBFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	m, n := len(grid), len(grid[0])
	count := 0
	directions := []Point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

	bfs := func(startI, startJ int) {
		queue := []Point{{startI, startJ}}
		grid[startI][startJ] = '0' // Mark as visited

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			i, j := current.x, current.y

			// Explore all 4 directions
			for _, dir := range directions {
				ni, nj := i+dir.x, j+dir.y

				if ni >= 0 && ni < m && nj >= 0 && nj < n && grid[ni][nj] == '1' {
					grid[ni][nj] = '0' // Mark as visited
					queue = append(queue, Point{ni, nj})
				}
			}
		}
	}

	// Iterate through each cell
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				count++
				bfs(i, j) // Explore the entire island
			}
		}
	}

	return count
}

// numIslandsIterativeDFS solves using iterative DFS with stack
// Time: O(m × n), Space: O(m × n) for stack
func numIslandsIterativeDFS(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	m, n := len(grid), len(grid[0])
	count := 0
	directions := []Point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

	iterativeDFS := func(startI, startJ int) {
		stack := []Point{{startI, startJ}}

		for len(stack) > 0 {
			current := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			i, j := current.x, current.y

			// Check bounds and if it's land
			if i < 0 || i >= m || j < 0 || j >= n || grid[i][j] != '1' {
				continue
			}

			// Mark as visited
			grid[i][j] = '0'

			// Add all 4 directions to stack
			for _, dir := range directions {
				stack = append(stack, Point{i + dir.x, j + dir.y})
			}
		}
	}

	// Iterate through each cell
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				count++
				iterativeDFS(i, j)
			}
		}
	}

	return count
}

// UnionFind data structure for disjoint set operations
type UnionFind struct {
	parent []int
	rank   []int
	count  int
}

// NewUnionFind creates a new union-find structure
func NewUnionFind(size int) *UnionFind {
	uf := &UnionFind{
		parent: make([]int, size),
		rank:   make([]int, size),
		count:  0,
	}

	for i := 0; i < size; i++ {
		uf.parent[i] = i
	}

	return uf
}

// Find finds the root of element x with path compression
func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x]) // Path compression
	}
	return uf.parent[x]
}

// Union unites two elements by rank
func (uf *UnionFind) Union(x, y int) {
	px, py := uf.Find(x), uf.Find(y)
	if px == py {
		return
	}

	// Union by rank
	if uf.rank[px] < uf.rank[py] {
		px, py = py, px
	}
	uf.parent[py] = px
	if uf.rank[px] == uf.rank[py] {
		uf.rank[px]++
	}

	uf.count--
}

// Add increments the count (for adding new elements)
func (uf *UnionFind) Add() {
	uf.count++
}

// GetCount returns the number of disjoint sets
func (uf *UnionFind) GetCount() int {
	return uf.count
}

// numIslandsUnionFind solves using Union-Find data structure
// Time: O(m × n × α(m × n)), Space: O(m × n)
func numIslandsUnionFind(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	m, n := len(grid), len(grid[0])
	uf := NewUnionFind(m * n)
	directions := []Point{{0, 1}, {1, 0}} // Only right and down to avoid duplicates

	// First pass: add all land cells and count them
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				uf.Add()
			}
		}
	}

	// Second pass: union adjacent land cells
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' {
				current := i*n + j

				for _, dir := range directions {
					ni, nj := i+dir.x, j+dir.y

					if ni >= 0 && ni < m && nj >= 0 && nj < n && grid[ni][nj] == '1' {
						neighbor := ni*n + nj
						uf.Union(current, neighbor)
					}
				}
			}
		}
	}

	return uf.GetCount()
}

// numIslandsPreserveGrid solves without modifying the original grid
// Time: O(m × n), Space: O(m × n) for visited set
func numIslandsPreserveGrid(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	m, n := len(grid), len(grid[0])
	visited := make(map[Point]bool)
	count := 0

	var dfs func(int, int)
	dfs = func(i, j int) {
		if i < 0 || i >= m || j < 0 || j >= n ||
			visited[Point{i, j}] || grid[i][j] != '1' {
			return
		}

		visited[Point{i, j}] = true

		// Explore all 4 directions
		dfs(i+1, j)
		dfs(i-1, j)
		dfs(i, j+1)
		dfs(i, j-1)
	}

	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if grid[i][j] == '1' && !visited[Point{i, j}] {
				count++
				dfs(i, j)
			}
		}
	}

	return count
}

// Helper function to copy 2D byte slice
func copyGrid(grid [][]byte) [][]byte {
	copied := make([][]byte, len(grid))
	for i := range grid {
		copied[i] = make([]byte, len(grid[i]))
		copy(copied[i], grid[i])
	}
	return copied
}

// Helper function to convert string grid to byte grid
func stringToByteGrid(strGrid [][]string) [][]byte {
	grid := make([][]byte, len(strGrid))
	for i := range strGrid {
		grid[i] = make([]byte, len(strGrid[i]))
		for j := range strGrid[i] {
			grid[i][j] = strGrid[i][j][0] // Convert string to byte
		}
	}
	return grid
}

// Test function
func testNumIslands() {
	fmt.Println("Testing number of islands functions:")

	// Test case 1: Single large island
	grid1 := [][]string{
		{"1", "1", "1", "1", "0"},
		{"1", "1", "0", "1", "0"},
		{"1", "1", "0", "0", "0"},
		{"0", "0", "0", "0", "0"},
	}
	expected1 := 1

	// Test case 2: Multiple islands
	grid2 := [][]string{
		{"1", "1", "0", "0", "0"},
		{"1", "1", "0", "0", "0"},
		{"0", "0", "1", "0", "0"},
		{"0", "0", "0", "1", "1"},
	}
	expected2 := 3

	// Test case 3: No islands (all water)
	grid3 := [][]string{
		{"0", "0", "0"},
		{"0", "0", "0"},
	}
	expected3 := 0

	// Test case 4: Single cell island
	grid4 := [][]string{{"1"}}
	expected4 := 1

	// Test case 5: All land
	grid5 := [][]string{
		{"1", "1"},
		{"1", "1"},
	}
	expected5 := 1

	// Test case 6: Diagonal islands (should not connect)
	grid6 := [][]string{
		{"1", "0", "1"},
		{"0", "1", "0"},
		{"1", "0", "1"},
	}
	expected6 := 5

	// Test case 7: Complex pattern
	grid7 := [][]string{
		{"1", "1", "1"},
		{"0", "1", "0"},
		{"1", "1", "1"},
	}
	expected7 := 1

	testCases := []struct {
		grid        [][]string
		expected    int
		description string
	}{
		{grid1, expected1, "Single large island"},
		{grid2, expected2, "Multiple islands"},
		{grid3, expected3, "No islands"},
		{grid4, expected4, "Single cell"},
		{grid5, expected5, "All land"},
		{grid6, expected6, "Diagonal pattern"},
		{grid7, expected7, "Complex connected island"},
	}

	methods := []struct {
		name string
		fn   func([][]byte) int
	}{
		{"DFS (Modifying)", numIslandsDFS},
		{"BFS", numIslandsBFS},
		{"Iterative DFS", numIslandsIterativeDFS},
		{"Union Find", numIslandsUnionFind},
		{"DFS (Preserving)", numIslandsPreserveGrid},
	}

	for i, tc := range testCases {
		fmt.Printf("\nTest case %d: %s\n", i+1, tc.description)
		fmt.Println("Grid:")
		for _, row := range tc.grid {
			fmt.Printf("  %v\n", row)
		}
		fmt.Printf("Expected: %d\n", tc.expected)

		for _, method := range methods {
			// Convert and copy grid for each method
			byteGrid := stringToByteGrid(tc.grid)
			if method.name != "DFS (Preserving)" {
				byteGrid = copyGrid(byteGrid) // Copy for methods that modify
			}

			result := method.fn(byteGrid)
			status := "PASSED"
			if result != tc.expected {
				status = "FAILED"
			}
			fmt.Printf("  %s: %d [%s]\n", method.name, result, status)
		}
	}

	// Performance test with larger grid
	fmt.Println("\nPerformance test with larger grid (20x20):")

	// Create checkerboard pattern
	largeGrid := make([][]string, 20)
	for i := 0; i < 20; i++ {
		largeGrid[i] = make([]string, 20)
		for j := 0; j < 20; j++ {
			// Create pattern with several islands
			if (i+j)%4 == 0 || (i+j)%4 == 1 {
				largeGrid[i][j] = "1"
			} else {
				largeGrid[i][j] = "0"
			}
		}
	}

	fmt.Println("Testing with 20x20 checkerboard-like pattern:")
	for _, method := range methods[:3] { // Test first 3 for performance
		byteGrid := copyGrid(stringToByteGrid(largeGrid))
		result := method.fn(byteGrid)
		fmt.Printf("  %s: %d islands found\n", method.name, result)
	}

	// Edge case: Very large single island
	fmt.Println("\nEdge case: Large single connected island (10x10):")
	singleIsland := make([][]string, 10)
	for i := 0; i < 10; i++ {
		singleIsland[i] = make([]string, 10)
		for j := 0; j < 10; j++ {
			singleIsland[i][j] = "1"
		}
	}

	expectedSingle := 1
	for _, method := range methods {
		byteGrid := stringToByteGrid(singleIsland)
		if method.name != "DFS (Preserving)" {
			byteGrid = copyGrid(byteGrid)
		}

		result := method.fn(byteGrid)
		status := "PASSED"
		if result != expectedSingle {
			status = "FAILED"
		}
		fmt.Printf("  %s: %d [%s]\n", method.name, result, status)
	}

	fmt.Println("\nAll number of islands tests completed!")
}

func main() {
	testNumIslands()
}
