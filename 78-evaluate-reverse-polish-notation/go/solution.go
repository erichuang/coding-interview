package main

import (
	"fmt"
	"strconv"
)

// Stack-based solution for evaluating RPN
func evalRPN(tokens []string) int {
	stack := []int{}
	operators := map[string]bool{"+": true, "-": true, "*": true, "/": true}

	for _, token := range tokens {
		if operators[token] {
			// Pop two operands (second operand first, then first operand)
			second := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			first := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			// Apply operation
			var result int
			switch token {
			case "+":
				result = first + second
			case "-":
				result = first - second
			case "*":
				result = first * second
			case "/":
				// Division should truncate toward zero
				result = first / second
			}

			stack = append(stack, result)
		} else {
			// Token is a number, convert and push to stack
			num, _ := strconv.Atoi(token)
			stack = append(stack, num)
		}
	}

	// Final result is the only element left in stack
	return stack[0]
}

// Alternative implementation using function map
func evalRPNAlternative(tokens []string) int {
	stack := []int{}

	// Define operations as functions
	operations := map[string]func(int, int) int{
		"+": func(a, b int) int { return a + b },
		"-": func(a, b int) int { return a - b },
		"*": func(a, b int) int { return a * b },
		"/": func(a, b int) int { return a / b }, // Already truncates toward zero in Go
	}

	for _, token := range tokens {
		if op, exists := operations[token]; exists {
			second := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			first := stack[len(stack)-1]
			stack = stack[:len(stack)-1]

			result := op(first, second)
			stack = append(stack, result)
		} else {
			num, _ := strconv.Atoi(token)
			stack = append(stack, num)
		}
	}

	return stack[0]
}

// Test functions
func testEvaluateRPN() {
	fmt.Println("Testing Evaluate RPN:")

	testCases := []struct {
		tokens   []string
		expected int
	}{
		{[]string{"2", "1", "+", "3", "*"}, 9},
		{[]string{"4", "13", "5", "/", "+"}, 6},
		{[]string{"10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"}, 22},
		{[]string{"4", "3", "-"}, 1},
		{[]string{"15", "7", "1", "1", "+", "/", "/", "3", "*", "2", "1", "1", "+", "+", "-"}, 5},
		{[]string{"3", "11", "+", "5", "-"}, 9},
		{[]string{"18"}, 18},
		{[]string{"2", "3", "+"}, 5},
		{[]string{"6", "-132", "/"}, 0}, // 6 / -132 = 0 (truncated toward zero)
	}

	for i, tc := range testCases {
		result1 := evalRPN(tc.tokens)
		result2 := evalRPNAlternative(tc.tokens)

		fmt.Printf("Test %d: tokens = %v\n", i+1, tc.tokens)
		fmt.Printf("  Expected: %d\n", tc.expected)
		fmt.Printf("  Standard solution: %d\n", result1)
		fmt.Printf("  Alternative solution: %d\n", result2)
		fmt.Printf("  Both correct: %t\n\n", result1 == tc.expected && result2 == tc.expected)
	}
}

func testEdgeCases() {
	fmt.Println("Testing edge cases:")

	// Single number
	result1 := evalRPN([]string{"42"})
	fmt.Printf("Single number: %d (expected: 42)\n", result1)

	// Simple operations
	result2 := evalRPN([]string{"1", "2", "+"})
	fmt.Printf("Simple addition: %d (expected: 3)\n", result2)

	result3 := evalRPN([]string{"5", "3", "-"})
	fmt.Printf("Simple subtraction: %d (expected: 2)\n", result3)

	result4 := evalRPN([]string{"4", "5", "*"})
	fmt.Printf("Simple multiplication: %d (expected: 20)\n", result4)

	result5 := evalRPN([]string{"6", "2", "/"})
	fmt.Printf("Simple division: %d (expected: 3)\n", result5)

	// Division truncating toward zero
	result6 := evalRPN([]string{"5", "-3", "/"})
	fmt.Printf("Division 5/-3: %d (expected: -1)\n", result6)

	result7 := evalRPN([]string{"-5", "3", "/"})
	fmt.Printf("Division -5/3: %d (expected: -1)\n", result7)

	// Negative numbers
	result8 := evalRPN([]string{"-1", "2", "+"})
	fmt.Printf("Negative number addition: %d (expected: 1)\n", result8)

	result9 := evalRPN([]string{"1", "-2", "*"})
	fmt.Printf("Negative number multiplication: %d (expected: -2)\n", result9)

	fmt.Println("All edge cases completed!")
}

func testComplexExpressions() {
	fmt.Println("Testing complex expressions:")

	// (1 + 2) * (3 + 4) = 21
	// RPN: 1 2 + 3 4 + *
	result1 := evalRPN([]string{"1", "2", "+", "3", "4", "+", "*"})
	fmt.Printf("(1+2)*(3+4): %d (expected: 21)\n", result1)

	// (5 - 3) / (2 + 1) = 0 (truncated)
	// RPN: 5 3 - 2 1 + /
	result2 := evalRPN([]string{"5", "3", "-", "2", "1", "+", "/"})
	fmt.Printf("(5-3)/(2+1): %d (expected: 0)\n", result2)

	// 2 * 3 + 4 * 5 = 26
	// RPN: 2 3 * 4 5 * +
	result3 := evalRPN([]string{"2", "3", "*", "4", "5", "*", "+"})
	fmt.Printf("2*3+4*5: %d (expected: 26)\n", result3)

	fmt.Println("All complex expression tests completed!")
}

func main() {
	testEvaluateRPN()
	testEdgeCases()
	testComplexExpressions()
}
