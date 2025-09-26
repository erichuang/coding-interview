package main

import "fmt"

// jump finds minimum number of jumps to reach the last index.
// Time Complexity: O(n) - Each position visited at most once
// Space Complexity: O(1) - Only using constant extra space
func jump(nums []int) int {
	if len(nums) <= 1 {
		return 0
	}

	jumps := 0
	currentEnd := 0 // End of current jump range
	farthest := 0   // Farthest position reachable

	// We don't need to process last element since we're already trying to reach it
	for i := 0; i < len(nums)-1; i++ {
		// Update farthest reachable position
		if i+nums[i] > farthest {
			farthest = i + nums[i]
		}

		// If we've reached the end of current jump range
		if i == currentEnd {
			jumps++
			currentEnd = farthest

			// Early termination if we can reach the end
			if currentEnd >= len(nums)-1 {
				break
			}
		}
	}

	return jumps
}

// jumpDP alternative DP solution (less efficient but more intuitive).
// Time Complexity: O(n²) in worst case
// Space Complexity: O(n) for DP array
func jumpDP(nums []int) int {
	n := len(nums)
	if n <= 1 {
		return 0
	}

	// dp[i] = minimum jumps to reach index i
	dp := make([]int, n)
	for i := 1; i < n; i++ {
		dp[i] = n // Initialize with impossible value
	}

	for i := 0; i < n; i++ {
		if dp[i] == n {
			continue
		}

		// Try all possible jumps from position i
		maxJump := nums[i]
		if i+maxJump >= n {
			maxJump = n - 1 - i
		}

		for j := 1; j <= maxJump; j++ {
			if dp[i]+1 < dp[i+j] {
				dp[i+j] = dp[i] + 1
			}
		}
	}

	return dp[n-1]
}

func main() {
	testCases := [][]int{
		{2, 3, 1, 1, 4},
		{2, 3, 0, 1, 4},
		{1},
		{1, 2},
		{1, 1, 1, 1},
		{2, 1},
		{5, 9, 3, 2, 1, 0, 2, 3, 3, 1, 0, 0},
	}

	expected := []int{2, 2, 0, 1, 3, 1, 3}

	fmt.Println("Testing jump functions:")
	fmt.Println("=======================")

	for i, nums := range testCases {
		// Make copies to avoid modification
		nums1 := make([]int, len(nums))
		nums2 := make([]int, len(nums))
		copy(nums1, nums)
		copy(nums2, nums)

		result1 := jump(nums1)
		result2 := jumpDP(nums2)

		status1 := "✓"
		status2 := "✓"
		if result1 != expected[i] {
			status1 = "✗"
		}
		if result2 != expected[i] {
			status2 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Input:      %v\n", nums)
		fmt.Printf("  Greedy:     %d %s\n", result1, status1)
		fmt.Printf("  DP:         %d %s\n", result2, status2)
		fmt.Printf("  Expected:   %d\n", expected[i])
		fmt.Println()
	}
}
