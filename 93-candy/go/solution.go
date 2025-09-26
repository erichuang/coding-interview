/*
Candy - Greedy Algorithm

Problem: Distribute minimum candies to children based on ratings with constraints:
- Each child gets at least 1 candy
- Children with higher rating get more candies than neighbors

Approach:
1. Left-to-right pass: Handle left neighbor constraint
2. Right-to-left pass: Handle right neighbor constraint
3. Take maximum of both requirements for each position

Time Complexity: O(n) - Two passes through array
Space Complexity: O(n) - Array to store candy distribution
*/

package main

import "fmt"

// candy calculates minimum candies needed to satisfy rating constraints
func candy(ratings []int) int {
	if len(ratings) == 0 {
		return 0
	}

	n := len(ratings)
	candies := make([]int, n)

	// Initialize each child with 1 candy
	for i := 0; i < n; i++ {
		candies[i] = 1
	}

	// Left to right pass - handle left neighbor constraint
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			candies[i] = candies[i-1] + 1
		}
	}

	// Right to left pass - handle right neighbor constraint
	for i := n - 2; i >= 0; i-- {
		if ratings[i] > ratings[i+1] {
			candies[i] = max(candies[i], candies[i+1]+1)
		}
	}

	// Sum total candies
	total := 0
	for _, candy := range candies {
		total += candy
	}

	return total
}

// candyOptimized calculates total without storing all candy values
func candyOptimized(ratings []int) int {
	if len(ratings) == 0 {
		return 0
	}

	n := len(ratings)
	leftCandies := make([]int, n)

	// Initialize and do left pass
	leftCandies[0] = 1
	for i := 1; i < n; i++ {
		if ratings[i] > ratings[i-1] {
			leftCandies[i] = leftCandies[i-1] + 1
		} else {
			leftCandies[i] = 1
		}
	}

	// Right to left pass - calculate on the fly
	total := leftCandies[n-1]
	rightCandy := 1

	for i := n - 2; i >= 0; i-- {
		if ratings[i] > ratings[i+1] {
			rightCandy++
		} else {
			rightCandy = 1
		}

		// Take maximum of left and right requirements
		total += max(leftCandies[i], rightCandy)
	}

	return total
}

// candySinglePass uses O(1) space with peak and valley detection
func candySinglePass(ratings []int) int {
	if len(ratings) == 0 {
		return 0
	}

	n := len(ratings)
	if n == 1 {
		return 1
	}

	total := 0
	i := 0

	for i < n {
		// Handle flat regions (equal ratings)
		if i == n-1 || ratings[i] == ratings[i+1] {
			total++
			i++
			continue
		}

		// Handle increasing sequence
		peak := 1
		for i < n-1 && ratings[i] < ratings[i+1] {
			peak++
			total += peak
			i++
		}

		// Handle decreasing sequence
		valley := 1
		startI := i
		for i < n-1 && ratings[i] > ratings[i+1] {
			valley++
			total += valley
			i++
		}

		// Adjust peak if it was part of decreasing sequence
		if startI < i { // We had a decreasing sequence
			adjustment := valley - peak
			if adjustment > 0 {
				total += adjustment
			}
		}
	}

	return total
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Test cases
func testCandy() {
	testCases := []struct {
		input    []int
		expected int
	}{
		{[]int{1, 0, 2}, 5},
		{[]int{1, 2, 2}, 4},
		{[]int{1}, 1},
		{[]int{1, 2, 3, 4, 5}, 15},          // Strictly increasing
		{[]int{5, 4, 3, 2, 1}, 15},          // Strictly decreasing
		{[]int{1, 3, 2, 2, 1}, 7},           // Peak in middle
		{[]int{1, 2, 87, 87, 87, 2, 1}, 13}, // Plateau
		{[]int{1, 6, 10, 8, 7, 3, 2}, 18},   // Peak then decrease
	}

	for _, tc := range testCases {
		result1 := candy(tc.input)
		result2 := candyOptimized(tc.input)
		result3 := candySinglePass(tc.input)

		fmt.Printf("Input: %v\n", tc.input)
		fmt.Printf("Expected: %d\n", tc.expected)
		fmt.Printf("Got (basic): %d\n", result1)
		fmt.Printf("Got (optimized): %d\n", result2)
		fmt.Printf("Got (single pass): %d\n", result3)

		pass := result1 == tc.expected &&
			result2 == tc.expected &&
			result3 == tc.expected
		fmt.Printf("Pass: %t\n\n", pass)
	}
}

func main() {
	testCandy()
}
