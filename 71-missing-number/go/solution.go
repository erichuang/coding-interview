package main

import (
	"fmt"
	"sort"
)

// missingNumber finds the missing number using mathematical sum approach
func missingNumber(nums []int) int {
	n := len(nums)
	expectedSum := n * (n + 1) / 2
	actualSum := 0

	for _, num := range nums {
		actualSum += num
	}

	return expectedSum - actualSum
}

// missingNumberXor finds the missing number using XOR operation
func missingNumberXor(nums []int) int {
	n := len(nums)
	result := 0

	// XOR all numbers from 0 to n
	for i := 0; i <= n; i++ {
		result ^= i
	}

	// XOR all numbers in the array
	for _, num := range nums {
		result ^= num
	}

	return result
}

// missingNumberSet finds the missing number using hash set approach
func missingNumberSet(nums []int) int {
	n := len(nums)
	numSet := make(map[int]bool)

	// Add all numbers to the set
	for _, num := range nums {
		numSet[num] = true
	}

	// Check which number from 0 to n is missing
	for i := 0; i <= n; i++ {
		if !numSet[i] {
			return i
		}
	}

	return -1 // Should never reach here
}

// missingNumberSort finds the missing number using sorting approach
func missingNumberSort(nums []int) int {
	sort.Ints(nums)
	n := len(nums)

	// Check if missing number is at the beginning
	if nums[0] != 0 {
		return 0
	}

	// Check for the first mismatch
	for i := 1; i < n; i++ {
		if nums[i] != nums[i-1]+1 {
			return nums[i-1] + 1
		}
	}

	// Missing number is at the end
	return n
}

func main() {
	testCases := []struct {
		nums     []int
		expected int
	}{
		{[]int{3, 0, 1}, 2},
		{[]int{0, 1}, 2},
		{[]int{9, 6, 4, 2, 3, 5, 7, 0, 1}, 8},
		{[]int{1}, 0},
		{[]int{0}, 1},
		{[]int{1, 2}, 0},
		{[]int{0, 1, 2, 3, 4, 5, 7}, 6},
		{[]int{2, 0}, 1},
	}

	for i, tc := range testCases {
		// Make copies for each function call since sort modifies the slice
		nums1 := make([]int, len(tc.nums))
		nums2 := make([]int, len(tc.nums))
		nums3 := make([]int, len(tc.nums))
		nums4 := make([]int, len(tc.nums))
		copy(nums1, tc.nums)
		copy(nums2, tc.nums)
		copy(nums3, tc.nums)
		copy(nums4, tc.nums)

		result1 := missingNumber(nums1)
		result2 := missingNumberXor(nums2)
		result3 := missingNumberSet(nums3)
		result4 := missingNumberSort(nums4)

		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		status3 := "✓"
		if result3 != tc.expected {
			status3 = "✗"
		}

		status4 := "✓"
		if result4 != tc.expected {
			status4 = "✗"
		}

		fmt.Printf("Test %d: %s sum(%v) = %d\n", i+1, status1, tc.nums, result1)
		fmt.Printf("         %s xor(%v) = %d\n", status2, tc.nums, result2)
		fmt.Printf("         %s set(%v) = %d\n", status3, tc.nums, result3)
		fmt.Printf("         %s sort(%v) = %d, expected %d\n", status4, tc.nums, result4, tc.expected)
	}
}
