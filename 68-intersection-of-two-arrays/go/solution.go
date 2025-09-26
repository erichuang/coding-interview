package main

import (
	"fmt"
	"sort"
)

// intersection finds intersection of two arrays using hash set approach.
// Time Complexity: O(n + m)
// Space Complexity: O(n + m)
func intersection(nums1, nums2 []int) []int {
	set1 := make(map[int]bool)
	set2 := make(map[int]bool)

	// Create sets
	for _, num := range nums1 {
		set1[num] = true
	}
	for _, num := range nums2 {
		set2[num] = true
	}

	// Find intersection
	var result []int
	for num := range set1 {
		if set2[num] {
			result = append(result, num)
		}
	}

	return result
}

// intersectionTwoSets finds intersection using two hash sets approach.
// Time Complexity: O(n + m)
// Space Complexity: O(n)
func intersectionTwoSets(nums1, nums2 []int) []int {
	set1 := make(map[int]bool)
	result := make(map[int]bool)

	// Add all elements from nums1 to set
	for _, num := range nums1 {
		set1[num] = true
	}

	// Check nums2 elements against set1
	for _, num := range nums2 {
		if set1[num] {
			result[num] = true
		}
	}

	// Convert result set to slice
	var resultSlice []int
	for num := range result {
		resultSlice = append(resultSlice, num)
	}

	return resultSlice
}

// intersectionSorting finds intersection using sorting and two pointers approach.
// Time Complexity: O(n log n + m log m)
// Space Complexity: O(n + m) for copying arrays
func intersectionSorting(nums1, nums2 []int) []int {
	// Create copies to avoid modifying original arrays
	nums1Copy := make([]int, len(nums1))
	nums2Copy := make([]int, len(nums2))
	copy(nums1Copy, nums1)
	copy(nums2Copy, nums2)

	sort.Ints(nums1Copy)
	sort.Ints(nums2Copy)

	i, j := 0, 0
	var result []int

	for i < len(nums1Copy) && j < len(nums2Copy) {
		if nums1Copy[i] == nums2Copy[j] {
			// Add to result if not already present
			if len(result) == 0 || result[len(result)-1] != nums1Copy[i] {
				result = append(result, nums1Copy[i])
			}
			i++
			j++
		} else if nums1Copy[i] < nums2Copy[j] {
			i++
		} else {
			j++
		}
	}

	return result
}

// intersectionBinarySearch finds intersection using binary search approach.
// Time Complexity: O(min(n,m) * log(max(n,m)))
// Space Complexity: O(max(n,m)) for copying and sorting array
func intersectionBinarySearch(nums1, nums2 []int) []int {
	// Make nums1 the smaller array
	if len(nums1) > len(nums2) {
		nums1, nums2 = nums2, nums1
	}

	// Sort nums2 for binary search
	nums2Copy := make([]int, len(nums2))
	copy(nums2Copy, nums2)
	sort.Ints(nums2Copy)

	result := make(map[int]bool)

	for _, num := range nums1 {
		// Binary search for num in nums2
		if binarySearch(nums2Copy, num) {
			result[num] = true
		}
	}

	// Convert result set to slice
	var resultSlice []int
	for num := range result {
		resultSlice = append(resultSlice, num)
	}

	return resultSlice
}

// binarySearch performs binary search on sorted array
func binarySearch(arr []int, target int) bool {
	left, right := 0, len(arr)-1

	for left <= right {
		mid := left + (right-left)/2
		if arr[mid] == target {
			return true
		} else if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return false
}

func main() {
	// Test cases
	testCases := []struct {
		nums1    []int
		nums2    []int
		expected []int
	}{
		{[]int{1, 2, 2, 1}, []int{2, 2}, []int{2}},
		{[]int{4, 9, 5}, []int{9, 4, 9, 8, 4}, []int{4, 9}},
		{[]int{1, 2, 3}, []int{4, 5, 6}, []int{}},
		{[]int{1}, []int{1}, []int{1}},
		{[]int{1, 2, 3, 4, 5}, []int{1, 2}, []int{1, 2}},
		{[]int{}, []int{1, 2, 3}, []int{}},
		{[]int{1, 1, 1}, []int{1}, []int{1}},
	}

	for i, tc := range testCases {
		result1 := intersection(copySlice(tc.nums1), copySlice(tc.nums2))
		result2 := intersectionTwoSets(copySlice(tc.nums1), copySlice(tc.nums2))
		result3 := intersectionSorting(copySlice(tc.nums1), copySlice(tc.nums2))
		result4 := intersectionBinarySearch(copySlice(tc.nums1), copySlice(tc.nums2))

		// Sort results for comparison
		sort.Ints(result1)
		sort.Ints(result2)
		sort.Ints(result3)
		sort.Ints(result4)
		expectedSorted := make([]int, len(tc.expected))
		copy(expectedSorted, tc.expected)
		sort.Ints(expectedSorted)

		status1 := "✓"
		if !slicesEqual(result1, expectedSorted) {
			status1 = "✗"
		}

		status2 := "✓"
		if !slicesEqual(result2, expectedSorted) {
			status2 = "✗"
		}

		status3 := "✓"
		if !slicesEqual(result3, expectedSorted) {
			status3 = "✗"
		}

		status4 := "✓"
		if !slicesEqual(result4, expectedSorted) {
			status4 = "✗"
		}

		fmt.Printf("Test %d: %s set_intersection(%v, %v) = %v\n", i+1, status1, tc.nums1, tc.nums2, result1)
		fmt.Printf("         %s two_sets(%v, %v) = %v\n", status2, tc.nums1, tc.nums2, result2)
		fmt.Printf("         %s sorting(%v, %v) = %v\n", status3, tc.nums1, tc.nums2, result3)
		fmt.Printf("         %s binary_search(%v, %v) = %v, expected %v\n", status4, tc.nums1, tc.nums2, result4, expectedSorted)
	}
}

// Helper function to copy slice
func copySlice(nums []int) []int {
	result := make([]int, len(nums))
	copy(result, nums)
	return result
}

// Helper function to compare slices for equality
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
