package main

import "fmt"

// search performs binary search in sorted array.
// Time Complexity: O(log n)
// Space Complexity: O(1)
func search(nums []int, target int) int {
	left, right := 0, len(nums)-1
	
	for left <= right {
		mid := left + (right-left)/2
		
		if nums[mid] == target {
			return mid
		} else if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	
	return -1
}

func main() {
	testCases := []struct {
		nums     []int
		target   int
		expected int
	}{
		{[]int{-1, 0, 3, 5, 9, 12}, 9, 4},
		{[]int{-1, 0, 3, 5, 9, 12}, 2, -1},
		{[]int{5}, 5, 0},
		{[]int{1, 3, 5}, 2, -1},
	}
	
	for _, tc := range testCases {
		result := search(tc.nums, tc.target)
		fmt.Printf("search(%v, %d) = %d, expected = %d\n", 
			tc.nums, tc.target, result, tc.expected)
		
		if result != tc.expected {
			fmt.Printf("❌ Failed\n")
			return
		}
		fmt.Println("✅ Passed")
	}
}