package main

import (
	"container/heap"
	"fmt"
	"math/rand"
	"time"
)

// findKthLargest finds the kth largest element using quickselect algorithm.
// Time Complexity: O(n) average, O(n²) worst case
// Space Complexity: O(1)
func findKthLargest(nums []int, k int) int {
	// Create a copy to avoid modifying the original
	numsCopy := make([]int, len(nums))
	copy(numsCopy, nums)

	return quickselect(numsCopy, 0, len(numsCopy)-1, len(numsCopy)-k)
}

// quickselect returns the k-smallest element in nums[left:right+1]
func quickselect(nums []int, left, right, kSmallest int) int {
	// Base case: the list contains only one element
	if left == right {
		return nums[left]
	}

	// Select a random pivot index
	rand.Seed(time.Now().UnixNano())
	pivotIndex := left + rand.Intn(right-left+1)

	// Partition around pivot and get its final position
	pivotIndex = partition(nums, left, right, pivotIndex)

	// The pivot is in its final sorted position
	if kSmallest == pivotIndex {
		return nums[kSmallest]
	} else if kSmallest < pivotIndex {
		// Go left
		return quickselect(nums, left, pivotIndex-1, kSmallest)
	} else {
		// Go right
		return quickselect(nums, pivotIndex+1, right, kSmallest)
	}
}

// partition partitions nums[left:right+1] around nums[pivotIndex]
func partition(nums []int, left, right, pivotIndex int) int {
	pivotValue := nums[pivotIndex]
	// Move pivot to end
	nums[pivotIndex], nums[right] = nums[right], nums[pivotIndex]

	// Partition: move all smaller elements to the left
	storeIndex := left
	for i := left; i < right; i++ {
		if nums[i] < pivotValue {
			nums[storeIndex], nums[i] = nums[i], nums[storeIndex]
			storeIndex++
		}
	}

	// Move pivot to its final place
	nums[right], nums[storeIndex] = nums[storeIndex], nums[right]
	return storeIndex
}

// MinHeap implements a min heap for integers
type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// findKthLargestHeap finds the kth largest element using min heap approach.
// Time Complexity: O(n log k)
// Space Complexity: O(k)
func findKthLargestHeap(nums []int, k int) int {
	h := &MinHeap{}
	heap.Init(h)

	for _, num := range nums {
		heap.Push(h, num)
		if h.Len() > k {
			heap.Pop(h)
		}
	}

	return (*h)[0]
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		k        int
		expected int
	}{
		{[]int{3, 2, 1, 5, 6, 4}, 2, 5},
		{[]int{3, 2, 3, 1, 2, 4, 5, 5, 6}, 4, 4},
		{[]int{1}, 1, 1},
		{[]int{1, 2}, 1, 2},
		{[]int{1, 2}, 2, 1},
		{[]int{2, 1}, 1, 2},
		{[]int{3, 2, 1, 5, 6, 4}, 1, 6},
		{[]int{3, 2, 1, 5, 6, 4}, 6, 1},
	}

	for i, tc := range testCases {
		// Test quickselect approach
		result1 := findKthLargest(tc.nums, tc.k)
		status1 := "✓"
		if result1 != tc.expected {
			status1 = "✗"
		}

		// Test heap approach
		result2 := findKthLargestHeap(tc.nums, tc.k)
		status2 := "✓"
		if result2 != tc.expected {
			status2 = "✗"
		}

		fmt.Printf("Test %d: %s quickselect(%v, %d) = %d\n", i+1, status1, tc.nums, tc.k, result1)
		fmt.Printf("         %s heap(%v, %d) = %d, expected %d\n", status2, tc.nums, tc.k, result2, tc.expected)
	}
}
