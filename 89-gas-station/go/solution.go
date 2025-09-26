package main

import "fmt"

// canCompleteCircuit finds starting gas station index to complete the circuit.
// Time Complexity: O(n) - Single pass through arrays
// Space Complexity: O(1) - Only using constant extra space
func canCompleteCircuit(gas []int, cost []int) int {
	totalGas := 0
	totalCost := 0
	for i := 0; i < len(gas); i++ {
		totalGas += gas[i]
		totalCost += cost[i]
	}

	// If total gas is less than total cost, impossible to complete circuit
	if totalGas < totalCost {
		return -1
	}

	currentGas := 0
	start := 0

	for i := 0; i < len(gas); i++ {
		// Net gas at current station
		currentGas += gas[i] - cost[i]

		// If we can't reach next station
		if currentGas < 0 {
			// Start from next station
			start = i + 1
			currentGas = 0
		}
	}

	return start
}

// canCompleteCircuitBruteForce brute force approach: try starting from each station.
// Time Complexity: O(n²) - Try each starting position
// Space Complexity: O(1)
func canCompleteCircuitBruteForce(gas []int, cost []int) int {
	n := len(gas)

	for start := 0; start < n; start++ {
		tank := 0
		canComplete := true

		// Try to complete circuit starting from this station
		for i := 0; i < n; i++ {
			station := (start + i) % n
			tank += gas[station] - cost[station]

			// If we run out of gas
			if tank < 0 {
				canComplete = false
				break
			}
		}

		if canComplete {
			return start
		}
	}

	return -1
}

func main() {
	type testCase struct {
		gas  []int
		cost []int
	}

	testCases := []testCase{
		{[]int{1, 2, 3, 4, 5}, []int{3, 4, 5, 1, 2}},
		{[]int{2, 3, 4}, []int{3, 4, 3}},
		{[]int{5, 1, 2, 3, 4}, []int{4, 4, 1, 5, 1}},
		{[]int{2}, []int{2}},
		{[]int{5, 8, 2, 8}, []int{6, 5, 6, 6}},
	}

	expected := []int{3, -1, 4, 0, 3}

	fmt.Println("Testing canCompleteCircuit functions:")
	fmt.Println("=====================================")

	for i, tc := range testCases {
		// Make copies to avoid modification
		gas1 := make([]int, len(tc.gas))
		gas2 := make([]int, len(tc.gas))
		cost1 := make([]int, len(tc.cost))
		cost2 := make([]int, len(tc.cost))
		copy(gas1, tc.gas)
		copy(gas2, tc.gas)
		copy(cost1, tc.cost)
		copy(cost2, tc.cost)

		result1 := canCompleteCircuit(gas1, cost1)
		result2 := canCompleteCircuitBruteForce(gas2, cost2)

		status1 := "✓"
		status2 := "✓"
		if result1 != expected[i] {
			status1 = "✗"
		}
		if result2 != expected[i] {
			status2 = "✗"
		}

		fmt.Printf("Test %d:\n", i+1)
		fmt.Printf("  Gas:         %v\n", tc.gas)
		fmt.Printf("  Cost:        %v\n", tc.cost)
		fmt.Printf("  Greedy:      %d %s\n", result1, status1)
		fmt.Printf("  Brute force: %d %s\n", result2, status2)
		fmt.Printf("  Expected:    %d\n", expected[i])
		fmt.Println()
	}
}
