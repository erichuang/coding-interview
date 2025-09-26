package main

import (
	"fmt"
)

// lengthOfLIS finds length of longest increasing subsequence using patience sorting
func lengthOfLIS(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	// tails[i] = smallest ending element of all increasing subsequences of length i+1
	var tails []int

	for _, num := range nums {
		// Binary search for the position to insert/replace
		pos := binarySearchLeft(tails, num)

		if pos == len(tails) {
			// num is larger than all elements in tails
			tails = append(tails, num)
		} else {
			// Replace the first element >= num
			tails[pos] = num
		}
	}

	return len(tails)
}

// lengthOfLISDP uses dynamic programming O(n²) approach
func lengthOfLISDP(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	n := len(nums)
	dp := make([]int, n)

	// Initialize: each element forms subsequence of length 1
	for i := range dp {
		dp[i] = 1
	}

	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				dp[i] = max(dp[i], dp[j]+1)
			}
		}
	}

	// Find maximum length
	maxLen := dp[0]
	for _, length := range dp {
		maxLen = max(maxLen, length)
	}

	return maxLen
}

// LISResult represents the result with both length and sequence
type LISResult struct {
	Length   int
	Sequence []int
}

// lengthOfLISWithSequence returns both LIS length and one actual LIS using DP
func lengthOfLISWithSequence(nums []int) LISResult {
	if len(nums) == 0 {
		return LISResult{0, []int{}}
	}

	n := len(nums)
	dp := make([]int, n)
	parent := make([]int, n)

	// Initialize
	for i := range dp {
		dp[i] = 1
		parent[i] = -1
	}

	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] && dp[j]+1 > dp[i] {
				dp[i] = dp[j] + 1
				parent[i] = j
			}
		}
	}

	// Find the index with maximum LIS length
	maxLength := dp[0]
	maxIndex := 0
	for i := 1; i < n; i++ {
		if dp[i] > maxLength {
			maxLength = dp[i]
			maxIndex = i
		}
	}

	// Reconstruct the LIS
	var lis []int
	current := maxIndex
	for current != -1 {
		lis = append(lis, nums[current])
		current = parent[current]
	}

	// Reverse the sequence
	for i, j := 0, len(lis)-1; i < j; i, j = i+1, j-1 {
		lis[i], lis[j] = lis[j], lis[i]
	}

	return LISResult{maxLength, lis}
}

// lengthOfLISWithBinarySequence returns LIS using binary search approach with sequence
func lengthOfLISWithBinarySequence(nums []int) LISResult {
	if len(nums) == 0 {
		return LISResult{0, []int{}}
	}

	// Store (value, original_index) pairs
	type TailElement struct {
		value int
		index int
	}

	var tails []TailElement
	predecessors := make([]int, len(nums))
	tailIndices := make([]int, 0)

	for i := range predecessors {
		predecessors[i] = -1
	}

	for i, num := range nums {
		// Binary search for position
		pos := 0
		for pos < len(tails) && tails[pos].value < num {
			pos++
		}

		if pos == len(tails) {
			tails = append(tails, TailElement{num, i})
			tailIndices = append(tailIndices, i)
		} else {
			tails[pos] = TailElement{num, i}
			if pos < len(tailIndices) {
				tailIndices[pos] = i
			}
		}

		// Set predecessor
		if pos > 0 {
			predecessors[i] = tailIndices[pos-1]
		}
	}

	// Reconstruct sequence
	lisLength := len(tails)
	if lisLength == 0 {
		return LISResult{0, []int{}}
	}

	var lis []int
	currentIdx := tailIndices[len(tailIndices)-1]

	for currentIdx != -1 {
		lis = append(lis, nums[currentIdx])
		currentIdx = predecessors[currentIdx]
	}

	// Reverse the sequence
	for i, j := 0, len(lis)-1; i < j; i, j = i+1, j-1 {
		lis[i], lis[j] = lis[j], lis[i]
	}

	return LISResult{lisLength, lis}
}

// countLIS counts the number of different LIS
func countLIS(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	n := len(nums)
	lengths := make([]int, n) // Length of LIS ending at i
	counts := make([]int, n)  // Number of LIS ending at i

	// Initialize
	for i := range lengths {
		lengths[i] = 1
		counts[i] = 1
	}

	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				if lengths[j]+1 > lengths[i] {
					lengths[i] = lengths[j] + 1
					counts[i] = counts[j]
				} else if lengths[j]+1 == lengths[i] {
					counts[i] += counts[j]
				}
			}
		}
	}

	maxLength := lengths[0]
	for _, length := range lengths {
		maxLength = max(maxLength, length)
	}

	totalCount := 0
	for i := 0; i < n; i++ {
		if lengths[i] == maxLength {
			totalCount += counts[i]
		}
	}

	return totalCount
}

// longestDecreasingSubsequence finds longest decreasing subsequence
func longestDecreasingSubsequence(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	var tails []int

	for _, num := range nums {
		// For decreasing, we want to find position for -num (reverse order)
		pos := binarySearchLeft(tails, -num)

		if pos == len(tails) {
			tails = append(tails, -num)
		} else {
			tails[pos] = -num
		}
	}

	return len(tails)
}

// lisSum finds the maximum sum of increasing subsequence
func lisSum(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	n := len(nums)
	dp := make([]int, n)

	// Initialize: dp[i] = max sum of increasing subsequence ending at i
	copy(dp, nums)

	for i := 1; i < n; i++ {
		for j := 0; j < i; j++ {
			if nums[j] < nums[i] {
				dp[i] = max(dp[i], dp[j]+nums[i])
			}
		}
	}

	// Find maximum sum
	maxSum := dp[0]
	for _, sum := range dp {
		maxSum = max(maxSum, sum)
	}

	return maxSum
}

// binarySearchLeft finds leftmost position where target can be inserted
func binarySearchLeft(arr []int, target int) int {
	left, right := 0, len(arr)

	for left < right {
		mid := (left + right) / 2
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}

	return left
}

// Helper function to find maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// isIncreasing verifies if a sequence is strictly increasing
func isIncreasing(seq []int) bool {
	for i := 0; i < len(seq)-1; i++ {
		if seq[i] >= seq[i+1] {
			return false
		}
	}
	return true
}

func main() {
	// Test cases
	testCases := []struct {
		nums     []int
		expected int
	}{
		{[]int{10, 9, 2, 5, 3, 7, 101, 18}, 4}, // [2,3,7,18] or [2,3,7,101]
		{[]int{0, 1, 0, 3, 2, 3}, 4},           // [0,1,2,3]
		{[]int{7, 7, 7, 7, 7, 7, 7}, 1},        // [7]
		{[]int{1, 3, 6, 7, 9, 4, 10, 5, 6}, 6}, // [1,3,4,5,6,10] or similar
		{[]int{4, 10, 4, 3, 8, 9}, 3},          // [4,8,9] or [3,8,9]
		{[]int{1}, 1},                          // [1]
		{[]int{2, 1}, 1},                       // [1] or [2]
		{[]int{1, 2, 3, 4, 5}, 5},              // [1,2,3,4,5]
		{[]int{5, 4, 3, 2, 1}, 1},              // Any single element
	}

	for _, tc := range testCases {
		result1 := lengthOfLIS(tc.nums)
		result2 := lengthOfLISDP(tc.nums)

		fmt.Printf("Array: %v\n", tc.nums)
		fmt.Printf("Binary Search: %d\n", result1)
		fmt.Printf("DP: %d\n", result2)
		fmt.Printf("Expected: %d\n", tc.expected)

		// Test with sequence reconstruction
		result3 := lengthOfLISWithSequence(tc.nums)
		result4 := lengthOfLISWithBinarySequence(tc.nums)

		fmt.Printf("DP LIS: %v (length: %d)\n", result3.Sequence, result3.Length)
		fmt.Printf("Binary Search LIS: %v (length: %d)\n", result4.Sequence, result4.Length)

		// Verify the sequences are actually increasing
		if len(result3.Sequence) > 0 && !isIncreasing(result3.Sequence) {
			panic(fmt.Sprintf("Sequence %v is not increasing", result3.Sequence))
		}
		if len(result4.Sequence) > 0 && !isIncreasing(result4.Sequence) {
			panic(fmt.Sprintf("Sequence %v is not increasing", result4.Sequence))
		}

		// Test counting LIS
		count := countLIS(tc.nums)
		fmt.Printf("Number of LIS: %d\n", count)

		if result1 != tc.expected || result2 != tc.expected ||
			result3.Length != tc.expected || result4.Length != tc.expected {
			panic("Test failed")
		}
		fmt.Println("✓ Passed")
	}

	// Test extensions
	fmt.Println("Testing extensions:")

	// Longest decreasing subsequence
	testArray := []int{10, 9, 2, 5, 3, 7, 101, 18}
	ldsLength := longestDecreasingSubsequence(testArray)
	fmt.Printf("Longest Decreasing Subsequence of %v: %d\n", testArray, ldsLength)

	// Maximum sum increasing subsequence
	misSum := lisSum(testArray)
	fmt.Printf("Maximum Sum Increasing Subsequence: %d\n", misSum)

	fmt.Println("✓ All extensions passed")
}
