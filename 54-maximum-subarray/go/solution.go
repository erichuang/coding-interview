package main

import (
	"fmt"
	"math"
)

// maxSubArray finds the maximum sum of any contiguous subarray using Kadane's algorithm.
// Time Complexity: O(n)
// Space Complexity: O(1)
func maxSubArray(nums []int) int {
	maxSum := nums[0]
	currentSum := nums[0]

	for i := 1; i < len(nums); i++ {
		// Either start new subarray or extend existing one
		currentSum = max(nums[i], currentSum+nums[i])
		// Update global maximum
		maxSum = max(maxSum, currentSum)
	}

	return maxSum
}

// maxSubArrayWithIndices finds maximum subarray sum and returns sum along with start and end indices.
func maxSubArrayWithIndices(nums []int) (int, int, int) {
	maxSum := nums[0]
	currentSum := nums[0]
	start, end := 0, 0
	tempStart := 0

	for i := 1; i < len(nums); i++ {
		if nums[i] > currentSum+nums[i] {
			// Start new subarray
			currentSum = nums[i]
			tempStart = i
		} else {
			// Extend existing subarray
			currentSum = currentSum + nums[i]
		}

		if currentSum > maxSum {
			maxSum = currentSum
			start = tempStart
			end = i
		}
	}

	return maxSum, start, end
}

// maxSubArrayDivideConquer uses divide and conquer approach for finding maximum subarray.
// Time Complexity: O(n log n)
// Space Complexity: O(log n) - recursion stack
func maxSubArrayDivideConquer(nums []int) int {

	// maxCrossingSum finds maximum sum for subarray crossing the middle point
	maxCrossingSum := func(arr []int, left, mid, right int) int {
		// Find maximum sum for left part ending at mid
		leftSum := math.MinInt32
		currentSum := 0
		for i := mid; i >= left; i-- {
			currentSum += arr[i]
			leftSum = max(leftSum, currentSum)
		}

		// Find maximum sum for right part starting from mid+1
		rightSum := math.MinInt32
		currentSum = 0
		for i := mid + 1; i <= right; i++ {
			currentSum += arr[i]
			rightSum = max(rightSum, currentSum)
		}

		return leftSum + rightSum
	}

	// Recursive helper function
	var maxSubArrayRec func([]int, int, int) int
	maxSubArrayRec = func(arr []int, left, right int) int {
		if left == right {
			return arr[left]
		}

		mid := (left + right) / 2

		// Maximum sum in left half
		leftMax := maxSubArrayRec(arr, left, mid)

		// Maximum sum in right half
		rightMax := maxSubArrayRec(arr, mid+1, right)

		// Maximum sum crossing the middle
		crossMax := maxCrossingSum(arr, left, mid, right)

		return max(leftMax, rightMax, crossMax)
	}

	return maxSubArrayRec(nums, 0, len(nums)-1)
}

// max returns the maximum of two or three integers
func max(a, b int, c ...int) int {
	result := a
	if b > result {
		result = b
	}
	for _, val := range c {
		if val > result {
			result = val
		}
	}
	return result
}

func main() {
	testCases := []struct {
		nums     []int
		expected int
	}{
		{[]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}, 6},
		{[]int{1}, 1},
		{[]int{5, 4, -1, 7, 8}, 23},
		{[]int{-1, -2, -3, -4}, -1},
		{[]int{1, 2, 3, 4, 5}, 15},
		{[]int{-5, -2, -8, -1}, -1},
	}

	for _, tc := range testCases {
		result1 := maxSubArray(tc.nums)
		result2 := maxSubArrayDivideConquer(tc.nums)
		sumVal, start, end := maxSubArrayWithIndices(tc.nums)

		fmt.Printf("Input: %v\n", tc.nums)
		fmt.Printf("Kadane's Algorithm: %d\n", result1)
		fmt.Printf("Divide & Conquer: %d\n", result2)
		fmt.Printf("With indices: sum=%d, subarray=%v\n", sumVal, tc.nums[start:end+1])
		fmt.Printf("Expected: %d\n", tc.expected)

		if result1 != tc.expected {
			fmt.Printf("❌ Kadane's failed: expected %d, got %d\n", tc.expected, result1)
			return
		}
		if result2 != tc.expected {
			fmt.Printf("❌ D&C failed: expected %d, got %d\n", tc.expected, result2)
			return
		}
		if sumVal != tc.expected {
			fmt.Printf("❌ With indices failed: expected %d, got %d\n", tc.expected, sumVal)
			return
		}
		fmt.Println("✅ All approaches passed")
	}

	fmt.Println("All test cases passed!")
}
