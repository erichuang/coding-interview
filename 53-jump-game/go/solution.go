package main

import (
	"fmt"
	"math"
)

// canJump determines if you can reach the last index using greedy approach
func canJump(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}

	maxReach := 0 // Furthest position we can reach

	for i := 0; i < len(nums); i++ {
		// If current position is beyond our reach, we're stuck
		if i > maxReach {
			return false
		}

		// Update furthest reachable position
		maxReach = max(maxReach, i+nums[i])

		// If we can reach or exceed the last index, return true
		if maxReach >= len(nums)-1 {
			return true
		}
	}

	return false
}

// canJumpDP uses dynamic programming approach
func canJumpDP(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}

	n := len(nums)
	dp := make([]bool, n)
	dp[0] = true // Starting position is always reachable

	for i := 0; i < n; i++ {
		if dp[i] { // If position i is reachable
			// Mark all positions within jump range as reachable
			for j := 1; j <= nums[i] && i+j < n; j++ {
				dp[i+j] = true
				// Early termination if we reach the end
				if i+j == n-1 {
					return true
				}
			}
		}
	}

	return dp[n-1]
}

// canJumpBFS uses BFS approach treating as graph traversal
func canJumpBFS(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}

	n := len(nums)
	queue := []int{0} // Start from position 0
	visited := make(map[int]bool)
	visited[0] = true

	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]

		// Try all possible jumps from current position
		for jump := 1; jump <= nums[pos]; jump++ {
			nextPos := pos + jump

			// Check if we've reached the end
			if nextPos >= n-1 {
				return true
			}

			// Add unvisited positions to queue
			if !visited[nextPos] {
				visited[nextPos] = true
				queue = append(queue, nextPos)
			}
		}
	}

	return false
}

// canJumpRecursiveMemo uses recursive approach with memoization
func canJumpRecursiveMemo(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}

	memo := make(map[int]bool)

	var canReach func(pos int) bool
	canReach = func(pos int) bool {
		// Base case: reached or exceeded the end
		if pos >= len(nums)-1 {
			return true
		}

		// Check memoization
		if val, exists := memo[pos]; exists {
			return val
		}

		// Try all possible jumps
		for jump := 1; jump <= nums[pos]; jump++ {
			if canReach(pos + jump) {
				memo[pos] = true
				return true
			}
		}

		memo[pos] = false
		return false
	}

	return canReach(0)
}

// canJumpOptimizedScan is more intuitive version of greedy approach
func canJumpOptimizedScan(nums []int) bool {
	if len(nums) <= 1 {
		return true
	}

	furthest := 0

	for i := 0; i < len(nums)-1; i++ { // Don't need to check last position
		// Can we reach current position?
		if i > furthest {
			return false
		}

		// Update furthest reachable position
		furthest = max(furthest, i+nums[i])

		// Early return if we can reach the end
		if furthest >= len(nums)-1 {
			return true
		}
	}

	return furthest >= len(nums)-1
}

// minJumps finds minimum number of jumps to reach the end
func minJumps(nums []int) int {
	if len(nums) <= 1 {
		return 0
	}

	jumps := 0
	currentEnd := 0 // End of current jump range
	furthest := 0   // Furthest we can reach with current jumps

	for i := 0; i < len(nums)-1; i++ {
		// Update furthest reachable position
		furthest = max(furthest, i+nums[i])

		// If we've reached the end of current jump range
		if i == currentEnd {
			jumps++
			currentEnd = furthest

			// Early termination if we can reach the end
			if currentEnd >= len(nums)-1 {
				break
			}
		}
	}

	return jumps
}

// JumpResult represents the result with both reachability and path
type JumpResult struct {
	CanReach bool
	Path     []int
}

// canJumpWithPath returns both whether end is reachable and one possible path
func canJumpWithPath(nums []int) JumpResult {
	if len(nums) <= 1 {
		if len(nums) == 0 {
			return JumpResult{true, []int{}}
		}
		return JumpResult{true, []int{0}}
	}

	n := len(nums)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = -1
	}

	visited := make([]bool, n)
	queue := []int{0}
	visited[0] = true

	for len(queue) > 0 {
		pos := queue[0]
		queue = queue[1:]

		// Try all possible jumps
		for jump := 1; jump <= nums[pos]; jump++ {
			nextPos := pos + jump

			if nextPos >= n-1 {
				// Reached the end, reconstruct path
				var path []int
				current := pos
				for current != -1 {
					path = append(path, current)
					current = parent[current]
				}

				// Reverse path
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}

				path = append(path, n-1) // Add the final position
				return JumpResult{true, path}
			}

			if !visited[nextPos] {
				visited[nextPos] = true
				parent[nextPos] = pos
				queue = append(queue, nextPos)
			}
		}
	}

	return JumpResult{false, []int{}}
}

// canJumpWithObstacles handles jump game with obstacles
func canJumpWithObstacles(nums []int, obstacles map[int]bool) bool {
	if len(nums) <= 1 {
		return true
	}

	if obstacles[0] { // Cannot start if starting position is blocked
		return false
	}

	maxReach := 0

	for i := 0; i < len(nums); i++ {
		if i > maxReach || obstacles[i] {
			continue
		}

		// From position i, find furthest non-obstacle position we can reach
		for jump := 1; jump <= nums[i]; jump++ {
			nextPos := i + jump
			if nextPos >= len(nums)-1 {
				return true
			}
			if !obstacles[nextPos] {
				maxReach = max(maxReach, nextPos)
			}
		}
	}

	return maxReach >= len(nums)-1
}

// jumpGameIIAllPaths finds all possible paths to reach the end with minimum jumps
func jumpGameIIAllPaths(nums []int) [][]int {
	if len(nums) <= 1 {
		if len(nums) == 0 {
			return [][]int{{}}
		}
		return [][]int{{0}}
	}

	// First, find minimum jumps needed
	minJumpsNeeded := minJumps(nums)
	if minJumpsNeeded == math.MaxInt32 {
		return [][]int{}
	}

	var findPaths func(pos int, path []int, jumpsUsed int) [][]int
	findPaths = func(pos int, path []int, jumpsUsed int) [][]int {
		if pos >= len(nums)-1 {
			if jumpsUsed == minJumpsNeeded {
				newPath := make([]int, len(path))
				copy(newPath, path)
				newPath = append(newPath, len(nums)-1)
				return [][]int{newPath}
			}
			return [][]int{}
		}

		if jumpsUsed >= minJumpsNeeded {
			return [][]int{}
		}

		var allPaths [][]int
		for jump := 1; jump <= nums[pos]; jump++ {
			nextPos := pos + jump
			if nextPos < len(nums) {
				newPath := make([]int, len(path))
				copy(newPath, path)
				newPath = append(newPath, pos)

				paths := findPaths(nextPos, newPath, jumpsUsed+1)
				allPaths = append(allPaths, paths...)
			}
		}

		return allPaths
	}

	return findPaths(0, []int{}, 0)
}

// Helper function to find maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected bool
	}{
		{[]int{2, 3, 1, 1, 4}, true},  // Can reach end
		{[]int{3, 2, 1, 0, 4}, false}, // Stuck at position 3
		{[]int{2, 0, 0}, true},        // Just barely reachable
		{[]int{1, 0, 1, 0}, false},    // Cannot pass first 0
		{[]int{0}, true},              // Single element
		{[]int{1}, true},              // Single element
		{[]int{2, 5, 0, 0}, true},     // Can jump over zeros
		{[]int{1, 1, 1, 1}, true},     // Each step by 1
		{[]int{4, 0, 0, 0, 0}, true},  // Big jump at start
		{[]int{1, 0, 0, 0, 0}, false}, // Cannot make it
	}

	for _, tc := range testCases {
		result1 := canJump(tc.nums)
		result2 := canJumpDP(tc.nums)
		result3 := canJumpBFS(tc.nums)
		result4 := canJumpRecursiveMemo(tc.nums)
		result5 := canJumpOptimizedScan(tc.nums)

		fmt.Printf("Array: %v\n", tc.nums)
		fmt.Printf("Greedy: %t\n", result1)
		fmt.Printf("DP: %t\n", result2)
		fmt.Printf("BFS: %t\n", result3)
		fmt.Printf("Recursive+Memo: %t\n", result4)
		fmt.Printf("Optimized Scan: %t\n", result5)
		fmt.Printf("Expected: %t\n", tc.expected)

		// Test with path finding
		result6 := canJumpWithPath(tc.nums)
		fmt.Printf("Can reach with path: %t, Path: %v\n", result6.CanReach, result6.Path)

		if result1 != tc.expected || result2 != tc.expected ||
			result3 != tc.expected || result4 != tc.expected ||
			result5 != tc.expected || result6.CanReach != tc.expected {
			panic("Test failed")
		}
		fmt.Println("✓ Passed\n")
	}

	// Test extensions
	fmt.Println("Testing extensions:")

	// Minimum jumps
	minJumpTests := []struct {
		nums     []int
		expected int
	}{
		{[]int{2, 3, 1, 1, 4}, 2}, // 0->1->4 or 0->2->4
		{[]int{2, 3, 0, 1, 4}, 2}, // Must go 0->1->4
		{[]int{1, 1, 1, 1}, 3},    // 0->1->2->3
	}

	for _, tc := range minJumpTests {
		minJumpsResult := minJumps(tc.nums)
		fmt.Printf("Min jumps for %v: %d, Expected: %d\n", tc.nums, minJumpsResult, tc.expected)
		if minJumpsResult != tc.expected {
			panic("Min jumps test failed")
		}
	}

	// Test with obstacles
	obstaclesTest := []int{2, 3, 1, 1, 4}
	obstacles := map[int]bool{1: true, 3: true} // Block positions 1 and 3
	canAvoidObstacles := canJumpWithObstacles(obstaclesTest, obstacles)
	fmt.Printf("Can jump avoiding obstacles %v: %t\n", obstacles, canAvoidObstacles)

	fmt.Println("✓ All extensions passed")
}
