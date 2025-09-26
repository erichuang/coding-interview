package main

import (
	"fmt"
)

// climbStairs calculates number of ways to climb n stairs (can climb 1 or 2 steps at a time).
// Optimal iterative approach using constant space.
// Time Complexity: O(n)
// Space Complexity: O(1)
func climbStairs(n int) int {
	if n <= 2 {
		return n
	}

	// Only need to track last two values (like Fibonacci)
	prev2 := 1 // ways(1)
	prev1 := 2 // ways(2)

	for i := 3; i <= n; i++ {
		current := prev1 + prev2
		prev2 = prev1
		prev1 = current
	}

	return prev1
}

// climbStairsMemoization uses top-down dynamic programming with memoization.
// Time Complexity: O(n)
// Space Complexity: O(n) for memoization and recursion stack
func climbStairsMemoization(n int) int {
	memo := make(map[int]int)

	var dp func(int) int
	dp = func(steps int) int {
		if val, exists := memo[steps]; exists {
			return val
		}

		if steps <= 2 {
			return steps
		}

		memo[steps] = dp(steps-1) + dp(steps-2)
		return memo[steps]
	}

	return dp(n)
}

// climbStairsDPArray uses bottom-up dynamic programming with array.
// Time Complexity: O(n)
// Space Complexity: O(n)
func climbStairsDPArray(n int) int {
	if n <= 2 {
		return n
	}

	dp := make([]int, n+1)
	dp[1] = 1
	dp[2] = 2

	for i := 3; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}

	return dp[n]
}

// Matrix represents a 2x2 matrix
type Matrix [2][2]int

// multiply performs matrix multiplication for 2x2 matrices
func (m Matrix) multiply(other Matrix) Matrix {
	return Matrix{
		{m[0][0]*other[0][0] + m[0][1]*other[1][0], m[0][0]*other[0][1] + m[0][1]*other[1][1]},
		{m[1][0]*other[0][0] + m[1][1]*other[1][0], m[1][0]*other[0][1] + m[1][1]*other[1][1]},
	}
}

// power calculates matrix^power using binary exponentiation
func (m Matrix) power(p int) Matrix {
	if p == 1 {
		return m
	}

	if p%2 == 0 {
		half := m.power(p / 2)
		return half.multiply(half)
	} else {
		return m.multiply(m.power(p - 1))
	}
}

// climbStairsMatrixExponentiation uses matrix exponentiation for O(log n) time.
// Useful when n is very large.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func climbStairsMatrixExponentiation(n int) int {
	if n <= 2 {
		return n
	}

	// Base transformation matrix [[1,1],[1,0]]
	baseMatrix := Matrix{{1, 1}, {1, 0}}
	resultMatrix := baseMatrix.power(n - 1)

	// F(n) = resultMatrix[0][0] * F(2) + resultMatrix[0][1] * F(1)
	//      = resultMatrix[0][0] * 2 + resultMatrix[0][1] * 1
	return resultMatrix[0][0]*2 + resultMatrix[0][1]*1
}

// climbStairsRecursive uses naive recursive approach (for educational purposes).
// Time Complexity: O(2^n) - exponential
// Space Complexity: O(n) - recursion stack
func climbStairsRecursive(n int) int {
	if n <= 2 {
		return n
	}

	return climbStairsRecursive(n-1) + climbStairsRecursive(n-2)
}

func main() {
	testCases := []struct {
		n        int
		expected int
	}{
		{1, 1},
		{2, 2},
		{3, 3},
		{4, 5},
		{5, 8},
		{6, 13},
		{10, 89},
		{20, 10946},
	}

	for _, tc := range testCases {
		result1 := climbStairs(tc.n)
		result2 := climbStairsMemoization(tc.n)
		result3 := climbStairsDPArray(tc.n)
		result4 := climbStairsMatrixExponentiation(tc.n)

		fmt.Printf("n = %d\n", tc.n)
		fmt.Printf("Iterative: %d\n", result1)
		fmt.Printf("Memoization: %d\n", result2)
		fmt.Printf("DP Array: %d\n", result3)
		fmt.Printf("Matrix Exp: %d\n", result4)
		fmt.Printf("Expected: %d\n", tc.expected)

		// Only test recursive for small values due to exponential time
		if tc.n <= 10 {
			result5 := climbStairsRecursive(tc.n)
			fmt.Printf("Recursive: %d\n", result5)
			if result5 != tc.expected {
				fmt.Println("❌ Recursive failed")
				continue
			}
		}

		if result1 != tc.expected || result2 != tc.expected ||
			result3 != tc.expected || result4 != tc.expected {
			fmt.Println("❌ Failed")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
