package main

import (
	"fmt"
	"reflect"
	"sort"
)

// threeSum finds all unique triplets in the array that sum to zero.
// Time Complexity: O(n²)
// Space Complexity: O(1) excluding output array
func threeSum(nums []int) [][]int {
	sort.Ints(nums)
	result := [][]int{}
	n := len(nums)

	for i := 0; i < n-2; i++ {
		// Skip duplicates for the first number
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}

		left, right := i+1, n-1
		target := -nums[i]

		for left < right {
			currentSum := nums[left] + nums[right]

			if currentSum == target {
				result = append(result, []int{nums[i], nums[left], nums[right]})

				// Skip duplicates for second number
				for left < right && nums[left] == nums[left+1] {
					left++
				}

				// Skip duplicates for third number
				for left < right && nums[right] == nums[right-1] {
					right--
				}

				left++
				right--
			} else if currentSum < target {
				left++
			} else {
				right--
			}
		}
	}

	return result
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected [][]int
	}{
		{[]int{-1, 0, 1, 2, -1, -4}, [][]int{{-1, -1, 2}, {-1, 0, 1}}},
		{[]int{0, 1, 1}, [][]int{}},
		{[]int{0, 0, 0}, [][]int{{0, 0, 0}}},
	}

	for i, tc := range testCases {
		result := threeSum(tc.nums)

		// Sort both slices for comparison
		sort.Slice(result, func(i, j int) bool {
			for k := 0; k < 3; k++ {
				if result[i][k] != result[j][k] {
					return result[i][k] < result[j][k]
				}
			}
			return false
		})

		sort.Slice(tc.expected, func(i, j int) bool {
			for k := 0; k < 3; k++ {
				if tc.expected[i][k] != tc.expected[j][k] {
					return tc.expected[i][k] < tc.expected[j][k]
				}
			}
			return false
		})

		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
