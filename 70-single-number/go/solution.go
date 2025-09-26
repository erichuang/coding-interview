package main

import (
	"fmt"
)

// singleNumber finds the single number that appears only once using XOR operation
func singleNumber(nums []int) int {
	result := 0
	for _, num := range nums {
		result ^= num
	}
	return result
}

// singleNumberSet finds the single number using a hash set approach
func singleNumberSet(nums []int) int {
	seen := make(map[int]bool)

	for _, num := range nums {
		if seen[num] {
			delete(seen, num)
		} else {
			seen[num] = true
		}
	}

	// Return the remaining element
	for num := range seen {
		return num
	}
	return 0 // Should never reach here
}

// singleNumberMath finds the single number using mathematical approach
// Formula: 2 * sum(unique_numbers) - sum(all_numbers) = single_number
func singleNumberMath(nums []int) int {
	uniqueSet := make(map[int]bool)
	sumAll := 0
	sumUnique := 0

	for _, num := range nums {
		sumAll += num
		if !uniqueSet[num] {
			uniqueSet[num] = true
			sumUnique += num
		}
	}

	return 2*sumUnique - sumAll
}

func main() {
	testCases := []struct {
		nums     []int
		expected int
	}{
		{[]int{2, 2, 1}, 1},
		{[]int{4, 1, 2, 1, 2}, 4},
		{[]int{1}, 1},
		{[]int{7, 3, 7}, 3},
		{[]int{0, 1, 0}, 1},
		{[]int{-1, -1, 2}, 2},
		{[]int{5, 5, 3, 3, 9, 9, 7}, 7},
	}

	for i, tc := range testCases {
		// Make copies for each function call
		nums1 := make([]int, len(tc.nums))
		nums2 := make([]int, len(tc.nums))
		nums3 := make([]int, len(tc.nums))
		copy(nums1, tc.nums)
		copy(nums2, tc.nums)
		copy(nums3, tc.nums)

		result1 := singleNumber(nums1)
		result2 := singleNumberSet(nums2)
		result3 := singleNumberMath(nums3)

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

		fmt.Printf("Test %d: %s xor(%v) = %d\n", i+1, status1, tc.nums, result1)
		fmt.Printf("         %s set(%v) = %d\n", status2, tc.nums, result2)
		fmt.Printf("         %s math(%v) = %d, expected %d\n", status3, tc.nums, result3, tc.expected)
	}
}
