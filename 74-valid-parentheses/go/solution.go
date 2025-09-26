package main

import (
	"fmt"
	"strings"
)

// isValidStack checks if parentheses are valid using stack approach
func isValidStack(s string) bool {
	// Stack to track opening brackets
	var stack []rune

	// Mapping of closing to opening brackets
	mapping := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, char := range s {
		if openBracket, isClosing := mapping[char]; isClosing {
			// Closing bracket
			if len(stack) == 0 || stack[len(stack)-1] != openBracket {
				return false
			}
			// Pop from stack
			stack = stack[:len(stack)-1]
		} else {
			// Opening bracket
			stack = append(stack, char)
		}
	}

	// Valid if stack is empty (all brackets matched)
	return len(stack) == 0
}

// isValidOptimized uses optimized stack approach with early termination
func isValidOptimized(s string) bool {
	// Early termination for odd length strings
	if len(s)%2 == 1 {
		return false
	}

	var stack []rune
	opening := map[rune]bool{'(': true, '[': true, '{': true}
	mapping := map[rune]rune{')': '(', '}': '{', ']': '['}

	for _, char := range s {
		if opening[char] {
			stack = append(stack, char)
		} else if expectedOpen, isClosing := mapping[char]; isClosing {
			if len(stack) == 0 || stack[len(stack)-1] != expectedOpen {
				return false
			}
			stack = stack[:len(stack)-1]
		}
		// Skip any other characters (though problem states only brackets)
	}

	return len(stack) == 0
}

// isValidReplacement uses alternative approach with string replacement (less efficient)
func isValidReplacement(s string) bool {
	// Keep replacing valid pairs until no more changes
	for {
		originalLength := len(s)
		s = strings.ReplaceAll(s, "()", "")
		s = strings.ReplaceAll(s, "[]", "")
		s = strings.ReplaceAll(s, "{}", "")

		// If no replacements were made, break
		if len(s) == originalLength {
			break
		}
	}

	// Valid if string is empty
	return len(s) == 0
}

// TestCase represents a test case
type TestCase struct {
	input    string
	expected bool
}

// Test function
func testIsValid() {
	testCases := []TestCase{
		{"()", true},
		{"()[]{}", true},
		{"(]", false},
		{"([)]", false},
		{"{[]}", true},
		{"", true},
		{"((", false},
		{"))", false},
		{"(())", true},
		{"([{}])", true},
		{"([{]})", false},
		{"((()))", true},
		{"()[]{}()", true},
		{"([)]", false},
	}

	for i, tc := range testCases {
		// Test stack approach
		result1 := isValidStack(tc.input)
		if result1 != tc.expected {
			fmt.Printf("Test %d failed (stack): input '%s', got %v, expected %v\n",
				i+1, tc.input, result1, tc.expected)
			return
		}

		// Test optimized approach
		result2 := isValidOptimized(tc.input)
		if result2 != tc.expected {
			fmt.Printf("Test %d failed (optimized): input '%s', got %v, expected %v\n",
				i+1, tc.input, result2, tc.expected)
			return
		}

		// Test replacement approach
		result3 := isValidReplacement(tc.input)
		if result3 != tc.expected {
			fmt.Printf("Test %d failed (replacement): input '%s', got %v, expected %v\n",
				i+1, tc.input, result3, tc.expected)
			return
		}

		// Note: Counter approach will only work correctly for some cases
		// So we don't test it against all cases in this example
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testIsValid()
}
