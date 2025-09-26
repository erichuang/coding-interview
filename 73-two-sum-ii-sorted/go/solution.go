package main

import (
	"fmt"
)

// twoSum finds two numbers that add up to target using two pointers approach
func twoSum(numbers []int, target int) []int {
	left, right := 0, len(numbers)-1

	for left < right {
		currentSum := numbers[left] + numbers[right]

		if currentSum == target {
			return []int{left + 1, right + 1} // Convert to 1-indexed
		} else if currentSum < target {
			left++
		} else {
			right--
		}
	}

	return []int{-1, -1} // Should never reach here based on problem constraints
}

// twoSumBinarySearch finds two numbers that add up to target using binary search approach
func twoSumBinarySearch(numbers []int, target int) []int {
	// Binary search helper function
	binarySearch := func(arr []int, start, end, target int) int {
		for start <= end {
			mid := start + (end-start)/2
			if arr[mid] == target {
				return mid
			} else if arr[mid] < target {
				start = mid + 1
			} else {
				end = mid - 1
			}
		}
		return -1
	}

	for i := 0; i < len(numbers)-1; i++ {
		complement := target - numbers[i]
		// Search for complement in the rest of the array
		foundIndex := binarySearch(numbers, i+1, len(numbers)-1, complement)

		if foundIndex != -1 {
			return []int{i + 1, foundIndex + 1} // Convert to 1-indexed
		}
	}

	return []int{-1, -1} // Should never reach here
}

// twoSumHashMap finds two numbers that add up to target using hash map approach
func twoSumHashMap(numbers []int, target int) []int {
	numToIndex := make(map[int]int)

	for i, num := range numbers {
		complement := target - num

		if index, exists := numToIndex[complement]; exists {
			return []int{index + 1, i + 1} // Convert to 1-indexed
		}

		numToIndex[num] = i
	}

	return []int{-1, -1} // Should never reach here
}

// Helper function to compare slices
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	testCases := []struct {
		numbers  []int
		target   int
		expected []int
	}{
		{[]int{2, 7, 11, 15}, 9, []int{1, 2}},
		{[]int{2, 3, 4}, 6, []int{1, 3}},
		{[]int{-1, 0}, -1, []int{1, 2}},
		{[]int{1, 2, 3, 4, 4, 9, 56, 90}, 8, []int{4, 5}},
		{[]int{5, 25, 75}, 100, []int{2, 3}},
		{[]int{-3, -1, 0, 2, 4, 6}, 0, []int{2, 3}},
		{[]int{1, 3, 4, 5, 7, 10, 11}, 9, []int{3, 4}},
	}

	for i, tc := range testCases {
		// Make copies for each function call
		numbers1 := make([]int, len(tc.numbers))
		numbers2 := make([]int, len(tc.numbers))
		numbers3 := make([]int, len(tc.numbers))
		copy(numbers1, tc.numbers)
		copy(numbers2, tc.numbers)
		copy(numbers3, tc.numbers)

		result1 := twoSum(numbers1, tc.target)
		result2 := twoSumBinarySearch(numbers2, tc.target)
		result3 := twoSumHashMap(numbers3, tc.target)

		status1 := "✓"
		if !slicesEqual(result1, tc.expected) {
			status1 = "✗"
		}

		status2 := "✓"
		if !slicesEqual(result2, tc.expected) {
			status2 = "✗"
		}

		status3 := "✓"
		if !slicesEqual(result3, tc.expected) {
			status3 = "✗"
		}

		fmt.Printf("Test %d: %s two_pointers(%v, %d) = %v\n", i+1, status1, tc.numbers, tc.target, result1)
		fmt.Printf("         %s binary_search(%v, %d) = %v\n", status2, tc.numbers, tc.target, result2)
		fmt.Printf("         %s hash_map(%v, %d) = %v, expected %v\n", status3, tc.numbers, tc.target, result3, tc.expected)
	}
}
