package main

import (
	"fmt"
	"strconv"
)

// numDecodings counts number of ways to decode a numeric string using DP
func numDecodings(s string) int {
	if len(s) == 0 || s[0] == '0' {
		return 0
	}

	n := len(s)
	// dp[i] represents number of ways to decode s[0:i]
	dp := make([]int, n+1)

	// Base cases
	dp[0] = 1 // Empty string has one way to decode
	dp[1] = 1 // First character is valid (checked above)

	for i := 2; i <= n; i++ {
		// Check single digit (current character)
		if s[i-1] != '0' {
			dp[i] += dp[i-1]
		}

		// Check two digits (previous and current character)
		twoDigit, _ := strconv.Atoi(s[i-2 : i])
		if twoDigit >= 10 && twoDigit <= 26 {
			dp[i] += dp[i-2]
		}
	}

	return dp[n]
}

// numDecodingsSpaceOptimized uses only two variables
func numDecodingsSpaceOptimized(s string) int {
	if len(s) == 0 || s[0] == '0' {
		return 0
	}

	n := len(s)
	if n == 1 {
		return 1
	}

	// Only need previous two values
	prev2 := 1 // dp[0] - empty string
	prev1 := 1 // dp[1] - first character

	for i := 2; i <= n; i++ {
		current := 0

		// Check single digit
		if s[i-1] != '0' {
			current += prev1
		}

		// Check two digits
		twoDigit, _ := strconv.Atoi(s[i-2 : i])
		if twoDigit >= 10 && twoDigit <= 26 {
			current += prev2
		}

		// Update for next iteration
		prev2 = prev1
		prev1 = current
	}

	return prev1
}

// numDecodingsRecursiveMemo uses top-down recursive approach with memoization
func numDecodingsRecursiveMemo(s string) int {
	if len(s) == 0 {
		return 0
	}

	memo := make(map[int]int)

	var decodeFrom func(index int) int
	decodeFrom = func(index int) int {
		// Base case: reached end of string
		if index == len(s) {
			return 1
		}

		// Invalid: leading zero
		if s[index] == '0' {
			return 0
		}

		// Check memoization
		if val, exists := memo[index]; exists {
			return val
		}

		// Try single digit decoding
		ways := decodeFrom(index + 1)

		// Try two digit decoding if possible
		if index+1 < len(s) {
			twoDigit, _ := strconv.Atoi(s[index : index+2])
			if twoDigit >= 10 && twoDigit <= 26 {
				ways += decodeFrom(index + 2)
			}
		}

		memo[index] = ways
		return ways
	}

	return decodeFrom(0)
}

// numDecodingsIterative uses iterative approach without recursion
func numDecodingsIterative(s string) int {
	if len(s) == 0 || s[0] == '0' {
		return 0
	}

	n := len(s)
	if n == 1 {
		return 1
	}

	// Initialize for first two positions
	first := 1 // Ways to decode s[0:1]

	// Ways to decode s[0:2]
	second := 0
	if s[1] != '0' {
		second = 1
	}

	twoDigit, _ := strconv.Atoi(s[0:2])
	if twoDigit >= 10 && twoDigit <= 26 {
		second += 1
	}

	if n == 2 {
		return second
	}

	// Process remaining characters
	for i := 2; i < n; i++ {
		current := 0

		// Single digit
		if s[i] != '0' {
			current += second
		}

		// Two digits
		twoDigit, _ := strconv.Atoi(s[i-1 : i+1])
		if twoDigit >= 10 && twoDigit <= 26 {
			current += first
		}

		// Update for next iteration
		first = second
		second = current
	}

	return second
}

// DecodingsResult represents the result with both count and actual decodings
type DecodingsResult struct {
	Count     int
	Decodings []string
}

// numDecodingsWithActualDecodings returns both count and all possible decodings
func numDecodingsWithActualDecodings(s string) DecodingsResult {
	if len(s) == 0 || s[0] == '0' {
		return DecodingsResult{0, []string{}}
	}

	var generateDecodings func(index int) []string
	generateDecodings = func(index int) []string {
		if index == len(s) {
			return []string{""}
		}

		if s[index] == '0' {
			return []string{}
		}

		var result []string

		// Single digit decoding
		singleDigit, _ := strconv.Atoi(string(s[index]))
		letter := string('A' + rune(singleDigit-1))
		for _, suffix := range generateDecodings(index + 1) {
			result = append(result, letter+suffix)
		}

		// Two digit decoding
		if index+1 < len(s) {
			twoDigit, _ := strconv.Atoi(s[index : index+2])
			if twoDigit >= 10 && twoDigit <= 26 {
				letter := string('A' + rune(twoDigit-1))
				for _, suffix := range generateDecodings(index + 2) {
					result = append(result, letter+suffix)
				}
			}
		}

		return result
	}

	allDecodings := generateDecodings(0)
	return DecodingsResult{len(allDecodings), allDecodings}
}

// isValidEncoding checks if an encoding string is valid
func isValidEncoding(encoding string) bool {
	return numDecodings(encoding) > 0
}

// countDecodingsWithConstraints counts decodings excluding certain forbidden letters
func countDecodingsWithConstraints(s string, forbiddenLetters map[rune]bool) int {
	if len(s) == 0 || s[0] == '0' {
		return 0
	}

	var decodeFrom func(index int) int
	decodeFrom = func(index int) int {
		if index == len(s) {
			return 1
		}

		if s[index] == '0' {
			return 0
		}

		ways := 0

		// Single digit
		singleDigit, _ := strconv.Atoi(string(s[index]))
		letter := rune('A' + singleDigit - 1)
		if !forbiddenLetters[letter] {
			ways += decodeFrom(index + 1)
		}

		// Two digits
		if index+1 < len(s) {
			twoDigit, _ := strconv.Atoi(s[index : index+2])
			if twoDigit >= 10 && twoDigit <= 26 {
				letter := rune('A' + twoDigit - 1)
				if !forbiddenLetters[letter] {
					ways += decodeFrom(index + 2)
				}
			}
		}

		return ways
	}

	return decodeFrom(0)
}

// decodeWithWildcards handles wildcards ('*') which can represent any digit 1-9
func decodeWithWildcards(s string) int {
	const MOD = 1e9 + 7

	if len(s) == 0 {
		return 0
	}

	n := len(s)
	dp := make([]int, n+1)
	dp[0] = 1

	// Handle first character
	if s[0] == '*' {
		dp[1] = 9 // Can be any digit 1-9
	} else if s[0] != '0' {
		dp[1] = 1
	} else {
		return 0 // Cannot start with '0'
	}

	for i := 2; i <= n; i++ {
		// Single character
		if s[i-1] == '*' {
			dp[i] = (dp[i] + 9*dp[i-1]) % MOD
		} else if s[i-1] != '0' {
			dp[i] = (dp[i] + dp[i-1]) % MOD
		}

		// Two characters
		if s[i-2] == '*' {
			if s[i-1] == '*' {
				// ** can be 11-19, 21-26 = 15 combinations
				dp[i] = (dp[i] + 15*dp[i-2]) % MOD
			} else if s[i-1] >= '0' && s[i-1] <= '6' {
				// *0 to *6 can be 10-16, 20-26
				dp[i] = (dp[i] + 2*dp[i-2]) % MOD
			} else {
				// *7 to *9 can only be 17-19
				dp[i] = (dp[i] + dp[i-2]) % MOD
			}
		} else if s[i-2] == '1' {
			if s[i-1] == '*' {
				// 1* can be 11-19 = 9 combinations
				dp[i] = (dp[i] + 9*dp[i-2]) % MOD
			} else {
				// 10-19 are all valid
				dp[i] = (dp[i] + dp[i-2]) % MOD
			}
		} else if s[i-2] == '2' {
			if s[i-1] == '*' {
				// 2* can be 21-26 = 6 combinations
				dp[i] = (dp[i] + 6*dp[i-2]) % MOD
			} else if s[i-1] >= '0' && s[i-1] <= '6' {
				// 20-26 are valid
				dp[i] = (dp[i] + dp[i-2]) % MOD
			}
		}
	}

	return dp[n]
}

func main() {
	// Test cases
	testCases := []struct {
		s        string
		expected int
	}{
		{"12", 2},   // "AB" (1,2) or "L" (12)
		{"226", 3},  // "BZ" (2,26), "VF" (22,6), "BBF" (2,2,6)
		{"06", 0},   // Invalid due to leading zero
		{"0", 0},    // Invalid
		{"10", 1},   // "J" (10)
		{"27", 1},   // "BG" (2,7) - 27 is invalid
		{"1", 1},    // "A" (1)
		{"11", 2},   // "AA" (1,1) or "K" (11)
		{"111", 3},  // "AAA" (1,1,1), "KA" (11,1), "AK" (1,11)
		{"1111", 5}, // Multiple combinations
		{"101", 1},  // "JA" (10,1)
		{"110", 1},  // "AJ" (1,10)
		{"230", 0},  // Invalid: 30 is not valid, 0 cannot be decoded alone
	}

	for _, tc := range testCases {
		result1 := numDecodings(tc.s)
		result2 := numDecodingsSpaceOptimized(tc.s)
		result3 := numDecodingsRecursiveMemo(tc.s)
		result4 := numDecodingsIterative(tc.s)

		fmt.Printf("String: '%s'\n", tc.s)
		fmt.Printf("DP: %d\n", result1)
		fmt.Printf("Space-optimized: %d\n", result2)
		fmt.Printf("Recursive+Memo: %d\n", result3)
		fmt.Printf("Iterative: %d\n", result4)
		fmt.Printf("Expected: %d\n", tc.expected)

		// Test with actual decodings
		result5 := numDecodingsWithActualDecodings(tc.s)
		fmt.Printf("Actual decodings: %v\n", result5.Decodings)
		fmt.Printf("Count from decodings: %d\n", result5.Count)

		if result1 != tc.expected || result2 != tc.expected ||
			result3 != tc.expected || result4 != tc.expected ||
			result5.Count != tc.expected {
			panic("Test failed")
		}
		fmt.Println("✓ Passed")
	}

	// Test extensions
	fmt.Println("Testing extensions:")

	// Test with forbidden letters
	testStr := "12"
	forbidden := map[rune]bool{'A': true, 'L': true} // Forbid letters for 1 and 12
	constrainedCount := countDecodingsWithConstraints(testStr, forbidden)
	fmt.Printf("Decodings of '%s' without forbidden letters: %d\n", testStr, constrainedCount)

	// Test with wildcards
	wildcardTests := []struct {
		s        string
		expected int
	}{
		{"*", 9},
		{"1*", 18}, // 11-19: 9 two-digit + 9 single-digit
		{"*1", 11}, // 11, 21 + 9 single-digit ways
	}

	for _, tc := range wildcardTests {
		wildResult := decodeWithWildcards(tc.s)
		fmt.Printf("Wildcards '%s': %d, Expected: %d\n", tc.s, wildResult, tc.expected)
		if wildResult != tc.expected {
			panic("Wildcard test failed")
		}
	}

	fmt.Println("✓ All extensions passed")
}
