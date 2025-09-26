/*
Factorial Trailing Zeroes - Mathematical Analysis

Problem: Count trailing zeroes in n! without computing the factorial.

Key insight: Trailing zeroes come from factors of 10 = 2 × 5.
Since there are always more factors of 2 than 5, count factors of 5.

Formula: ⌊n/5⌋ + ⌊n/25⌋ + ⌊n/125⌋ + ⌊n/625⌋ + ...

Time Complexity: O(log₅ n) - Number of powers of 5 ≤ n
Space Complexity: O(1) - Constant extra space
*/

package main

import (
	"fmt"
	"math/big"
)

// trailingZeroes counts trailing zeroes by counting factors of 5
func trailingZeroes(n int) int {
	count := 0
	powerOf5 := 5

	for powerOf5 <= n {
		count += n / powerOf5
		powerOf5 *= 5
	}

	return count
}

// trailingZeroesIterative alternative approach dividing by 5
func trailingZeroesIterative(n int) int {
	count := 0

	for n >= 5 {
		n /= 5
		count += n
	}

	return count
}

// trailingZeroesRecursive recursive approach
func trailingZeroesRecursive(n int) int {
	if n < 5 {
		return 0
	}

	return n/5 + trailingZeroesRecursive(n/5)
}

// trailingZeroesNaive computes factorial and counts zeroes (for small n)
func trailingZeroesNaive(n int) int {
	if n > 20 { // Prevent excessive computation
		return -1
	}

	// Compute factorial using big.Int for larger values
	factorial := big.NewInt(1)
	for i := 1; i <= n; i++ {
		factorial.Mul(factorial, big.NewInt(int64(i)))
	}

	// Count trailing zeroes
	count := 0
	ten := big.NewInt(10)
	zero := big.NewInt(0)
	remainder := big.NewInt(0)

	for factorial.Cmp(zero) > 0 {
		factorial.DivMod(factorial, ten, remainder)
		if remainder.Cmp(zero) != 0 {
			break
		}
		count++
	}

	return count
}

// countFactorsInFactorial counts factors of any prime in n!
func countFactorsInFactorial(n, factor int) int {
	count := 0
	power := factor

	for power <= n {
		count += n / power
		power *= factor
	}

	return count
}

// Test cases
func testTrailingZeroes() {
	testCases := []struct {
		input    int
		expected int
	}{
		{0, 0},
		{1, 0},
		{3, 0},
		{5, 1},
		{10, 2},
		{25, 6},
		{50, 12},
		{100, 24},
		{125, 31},
		{1000, 249},
	}

	functions := map[string]func(int) int{
		"Main Method": trailingZeroes,
		"Iterative":   trailingZeroesIterative,
		"Recursive":   trailingZeroesRecursive,
	}

	for _, tc := range testCases {
		fmt.Printf("Input: %d\n", tc.input)
		fmt.Printf("Expected: %d\n", tc.expected)

		allPass := true
		for name, fn := range functions {
			result := fn(tc.input)
			fmt.Printf("Got (%s): %d\n", name, result)
			if result != tc.expected {
				allPass = false
			}
		}

		// Test naive approach for small values
		if tc.input <= 20 {
			naiveResult := trailingZeroesNaive(tc.input)
			fmt.Printf("Got (Naive): %d\n", naiveResult)
			if naiveResult != tc.expected {
				allPass = false
			}
		}

		fmt.Printf("Pass: %t\n\n", allPass)
	}
}

// demonstrateFactorCounting shows how factors of 5 contribute
func demonstrateFactorCounting() {
	fmt.Println("Factor of 5 Counting Demonstration:")
	fmt.Println("==================================================")

	testValues := []int{25, 50, 125}

	for _, n := range testValues {
		fmt.Printf("n = %d\n", n)
		fmt.Printf("Multiples of 5: %d\n", n/5)
		fmt.Printf("Multiples of 25: %d\n", n/25)
		fmt.Printf("Multiples of 125: %d\n", n/125)
		fmt.Printf("Multiples of 625: %d\n", n/625)

		total := 0
		power := 5
		var breakdown []string

		for power <= n {
			contribution := n / power
			total += contribution
			breakdown = append(breakdown, fmt.Sprintf("%d//%d = %d", n, power, contribution))
			power *= 5
		}

		fmt.Printf("Total: ")
		for i, b := range breakdown {
			if i > 0 {
				fmt.Printf(" + ")
			}
			fmt.Printf("%s", b)
		}
		fmt.Printf(" = %d\n", total)
		fmt.Printf("Trailing zeroes in %d!: %d\n\n", n, total)
	}
}

// analyzeSmallFactorials shows the pattern for small factorials
func analyzeSmallFactorials() {
	fmt.Println("Small Factorial Analysis:")
	fmt.Println("========================================")

	for n := 0; n <= 10; n++ {
		factorial := big.NewInt(1)
		for i := 1; i <= n; i++ {
			factorial.Mul(factorial, big.NewInt(int64(i)))
		}

		// Count trailing zeroes manually
		temp := new(big.Int).Set(factorial)
		trailingCount := 0
		ten := big.NewInt(10)
		zero := big.NewInt(0)
		remainder := big.NewInt(0)

		for temp.Cmp(zero) > 0 {
			temp.DivMod(temp, ten, remainder)
			if remainder.Cmp(zero) != 0 {
				break
			}
			trailingCount++
		}

		// Count factors of 2 and 5
		factors2 := countFactorsInFactorial(n, 2)
		factors5 := countFactorsInFactorial(n, 5)

		fmt.Printf("%d! = %s\n", n, factorial.String())
		fmt.Printf("  Factors of 2: %d, Factors of 5: %d\n", factors2, factors5)
		fmt.Printf("  Trailing zeroes: %d = min(%d, %d)\n\n", trailingCount, factors2, factors5)
	}
}

func main() {
	analyzeSmallFactorials()
	demonstrateFactorCounting()
	testTrailingZeroes()
}
