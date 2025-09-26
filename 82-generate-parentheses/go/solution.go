package main

import (
	"fmt"
	"sort"
	"time"
)

// Backtracking solution for generating parentheses
func generateParenthesis(n int) []string {
	result := []string{}

	var backtrack func(current string, openCount, closeCount int)
	backtrack = func(current string, openCount, closeCount int) {
		// Base case: we've used all n pairs
		if len(current) == 2*n {
			result = append(result, current)
			return
		}

		// Add opening parenthesis if we haven't used all n
		if openCount < n {
			backtrack(current+"(", openCount+1, closeCount)
		}

		// Add closing parenthesis if it doesn't exceed opening ones
		if closeCount < openCount {
			backtrack(current+")", openCount, closeCount+1)
		}
	}

	backtrack("", 0, 0)
	return result
}

// Dynamic programming solution
func generateParenthesisDP(n int) []string {
	if n == 0 {
		return []string{""}
	}

	// dp[i] contains all valid combinations for i pairs
	dp := make([][]string, n+1)
	dp[0] = []string{""}

	for i := 1; i <= n; i++ {
		dp[i] = []string{}
		for j := 0; j < i; j++ {
			// For i pairs, we can have j pairs inside first parenthesis
			// and (i-1-j) pairs after the first parenthesis pair
			for _, left := range dp[j] {
				for _, right := range dp[i-1-j] {
					dp[i] = append(dp[i], "("+left+")"+right)
				}
			}
		}
	}

	return dp[n]
}

// Iterative solution using stack
func generateParenthesisIterative(n int) []string {
	if n == 0 {
		return []string{""}
	}

	result := []string{}

	// Stack contains state: [current_string, open_count, close_count]
	type State struct {
		current    string
		openCount  int
		closeCount int
	}

	stack := []State{{"", 0, 0}}

	for len(stack) > 0 {
		state := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		// If we've reached the target length
		if len(state.current) == 2*n {
			result = append(result, state.current)
			continue
		}

		// Add opening parenthesis if possible
		if state.openCount < n {
			stack = append(stack, State{state.current + "(", state.openCount + 1, state.closeCount})
		}

		// Add closing parenthesis if possible
		if state.closeCount < state.openCount {
			stack = append(stack, State{state.current + ")", state.openCount, state.closeCount + 1})
		}
	}

	return result
}

// Helper function to check if parentheses are valid
func isValidParentheses(s string) bool {
	count := 0
	for _, char := range s {
		switch char {
		case '(':
			count++
		case ')':
			count--
			if count < 0 {
				return false
			}
		}
	}
	return count == 0
}

// Test functions
func testGenerateParentheses() {
	fmt.Println("Testing Generate Parentheses:")

	testCases := []struct {
		n        int
		expected []string
	}{
		{1, []string{"()"}},
		{2, []string{"(())", "()()"}},
		{3, []string{"((()))", "(()())", "(())()", "()(())", "()()()"}},
	}

	for i, tc := range testCases {
		result1 := generateParenthesis(tc.n)
		result2 := generateParenthesisDP(tc.n)
		result3 := generateParenthesisIterative(tc.n)

		// Sort for comparison since order might differ
		sort.Strings(result1)
		sort.Strings(result2)
		sort.Strings(result3)
		sort.Strings(tc.expected)

		fmt.Printf("Test %d: n = %d\n", i+1, tc.n)
		fmt.Printf("  Expected: %v\n", tc.expected)
		fmt.Printf("  Backtracking: %v\n", result1)
		fmt.Printf("  Dynamic Programming: %v\n", result2)
		fmt.Printf("  Iterative: %v\n", result3)

		equal1 := stringSlicesEqual(result1, tc.expected)
		equal2 := stringSlicesEqual(result2, tc.expected)
		equal3 := stringSlicesEqual(result3, tc.expected)

		fmt.Printf("  All correct: %t\n\n", equal1 && equal2 && equal3)
	}
}

func stringSlicesEqual(a, b []string) bool {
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

func testEdgeCases() {
	fmt.Println("Testing edge cases:")

	// n = 0 (edge case)
	result0 := generateParenthesis(0)
	fmt.Printf("n=0: %v (should be empty or contain empty string)\n", result0)

	// n = 1
	result1 := generateParenthesis(1)
	fmt.Printf("n=1: %v\n", result1)

	// Test validity for n = 4
	result4 := generateParenthesis(4)
	allValid := true
	for _, s := range result4 {
		if !isValidParentheses(s) {
			allValid = false
			break
		}
	}
	fmt.Printf("n=4: Generated %d combinations, all valid: %t\n", len(result4), allValid)

	// Check Catalan numbers
	catalanNumbers := []int{1, 1, 2, 5, 14, 42, 132, 429} // C_0 to C_7
	for n := 1; n <= 5; n++ {
		result := generateParenthesis(n)
		expectedCount := catalanNumbers[n]
		fmt.Printf("n=%d: Generated %d, expected %d, correct: %t\n",
			n, len(result), expectedCount, len(result) == expectedCount)
	}
}

func testPerformance() {
	fmt.Println("Testing performance:")

	for _, n := range []int{5, 6, 7} {
		start := time.Now()
		result := generateParenthesis(n)
		duration := time.Since(start)

		fmt.Printf("n=%d: Generated %d combinations in %v\n", n, len(result), duration)
	}
}

func main() {
	testGenerateParentheses()
	testEdgeCases()
	testPerformance()
}
