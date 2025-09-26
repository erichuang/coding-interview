package main

import (
	"fmt"
	"math"
)

// coinChange finds minimum number of coins needed using DP
func coinChange(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}

	// dp[i] represents minimum coins needed to make amount i
	// Initialize with amount + 1 (impossible value)
	dp := make([]int, amount+1)
	for i := range dp {
		dp[i] = amount + 1
	}
	dp[0] = 0 // Base case: 0 coins needed for amount 0

	// For each amount from 1 to target
	for currentAmount := 1; currentAmount <= amount; currentAmount++ {
		// Try each coin denomination
		for _, coin := range coins {
			if coin <= currentAmount {
				// Update if using this coin gives better result
				dp[currentAmount] = min(dp[currentAmount], dp[currentAmount-coin]+1)
			}
		}
	}

	// Return result if possible, otherwise -1
	if dp[amount] == amount+1 {
		return -1
	}
	return dp[amount]
}

// coinChangeBFS uses BFS to find minimum coins (shortest path)
func coinChangeBFS(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}

	// BFS queue: amount and number of coins used
	type State struct {
		amount   int
		numCoins int
	}

	queue := []State{{0, 0}}
	visited := make(map[int]bool)
	visited[0] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// Try each coin denomination
		for _, coin := range coins {
			newAmount := current.amount + coin

			// Check if we reached target
			if newAmount == amount {
				return current.numCoins + 1
			}

			// Add to queue if within bounds and not visited
			if newAmount < amount && !visited[newAmount] {
				visited[newAmount] = true
				queue = append(queue, State{newAmount, current.numCoins + 1})
			}
		}
	}

	return -1 // Target amount not reachable
}

// coinChangeDFSMemo uses DFS with memoization
func coinChangeDFSMemo(coins []int, amount int) int {
	memo := make(map[int]int)

	var dfs func(remaining int) int
	dfs = func(remaining int) int {
		// Base cases
		if remaining == 0 {
			return 0
		}
		if remaining < 0 {
			return -1
		}

		// Check memoization
		if val, exists := memo[remaining]; exists {
			return val
		}

		minCoins := math.MaxInt32

		// Try each coin
		for _, coin := range coins {
			if coin <= remaining {
				result := dfs(remaining - coin)
				if result != -1 {
					minCoins = min(minCoins, result+1)
				}
			}
		}

		// Store result in memo
		if minCoins == math.MaxInt32 {
			memo[remaining] = -1
		} else {
			memo[remaining] = minCoins
		}

		return memo[remaining]
	}

	return dfs(amount)
}

// CoinSolution represents the result with both count and combination
type CoinSolution struct {
	MinCoins int
	Coins    []int
}

// coinChangeWithSolution returns both minimum coins and the actual combination
func coinChangeWithSolution(coins []int, amount int) CoinSolution {
	if amount == 0 {
		return CoinSolution{0, []int{}}
	}

	// dp[i] = (min_coins, coin_used_to_reach_i)
	type DPState struct {
		minCoins int
		coinUsed int
	}

	dp := make([]DPState, amount+1)
	for i := range dp {
		dp[i] = DPState{amount + 1, -1}
	}
	dp[0] = DPState{0, -1} // Base case

	for currentAmount := 1; currentAmount <= amount; currentAmount++ {
		for _, coin := range coins {
			if coin <= currentAmount {
				coinsNeeded := dp[currentAmount-coin].minCoins + 1
				if coinsNeeded < dp[currentAmount].minCoins {
					dp[currentAmount] = DPState{coinsNeeded, coin}
				}
			}
		}
	}

	// If no solution found
	if dp[amount].minCoins == amount+1 {
		return CoinSolution{-1, []int{}}
	}

	// Reconstruct solution
	var resultCoins []int
	current := amount
	for current > 0 {
		coinUsed := dp[current].coinUsed
		resultCoins = append(resultCoins, coinUsed)
		current -= coinUsed
	}

	return CoinSolution{dp[amount].minCoins, resultCoins}
}

// coinChangeAllCombinations finds all possible combinations
func coinChangeAllCombinations(coins []int, amount int) [][]int {
	if amount == 0 {
		return [][]int{{}}
	}

	var allCombinations [][]int
	var currentCombo []int

	var backtrack func(remaining, startIdx int)
	backtrack = func(remaining, startIdx int) {
		if remaining == 0 {
			// Make a copy of current combination
			combo := make([]int, len(currentCombo))
			copy(combo, currentCombo)
			allCombinations = append(allCombinations, combo)
			return
		}

		if remaining < 0 {
			return
		}

		for i := startIdx; i < len(coins); i++ {
			coin := coins[i]
			if coin <= remaining {
				currentCombo = append(currentCombo, coin)
				// Allow reusing same coin (startIdx = i)
				backtrack(remaining-coin, i)
				currentCombo = currentCombo[:len(currentCombo)-1] // Pop
			}
		}
	}

	backtrack(amount, 0)
	return allCombinations
}

// coinChangeSpaceOptimized demonstrates space optimization concept
func coinChangeSpaceOptimized(coins []int, amount int) int {
	if amount == 0 {
		return 0
	}

	// For coin change, we actually need all previous values
	// So this is equivalent to the standard DP approach
	prev := make([]int, amount+1)
	for i := range prev {
		prev[i] = amount + 1
	}
	prev[0] = 0

	// Process each coin type
	for _, coin := range coins {
		curr := make([]int, len(prev))
		copy(curr, prev)

		for currentAmount := coin; currentAmount <= amount; currentAmount++ {
			curr[currentAmount] = min(curr[currentAmount], prev[currentAmount-coin]+1)
		}
		prev = curr
	}

	if prev[amount] == amount+1 {
		return -1
	}
	return prev[amount]
}

// Helper function to find minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// Helper function to sum slice
func sum(arr []int) int {
	total := 0
	for _, v := range arr {
		total += v
	}
	return total
}

func main() {
	// Test cases
	testCases := []struct {
		coins    []int
		amount   int
		expected int
	}{
		{[]int{1, 2, 5}, 11, 3},      // 11 = 5 + 5 + 1
		{[]int{2}, 3, -1},            // Impossible
		{[]int{1}, 0, 0},             // No coins needed
		{[]int{1, 3, 4}, 6, 2},       // 6 = 3 + 3 (not 4 + 1 + 1)
		{[]int{2, 5, 10, 1}, 27, 4},  // 27 = 10 + 10 + 5 + 2
		{[]int{1, 5, 10, 25}, 30, 2}, // 30 = 25 + 5
		{[]int{5, 10, 25}, 30, 2},    // 30 = 25 + 5
		{[]int{2, 5, 10, 1}, 18, 4},  // 18 = 10 + 5 + 2 + 1
	}

	for _, tc := range testCases {
		result1 := coinChange(tc.coins, tc.amount)
		result2 := coinChangeBFS(tc.coins, tc.amount)
		result3 := coinChangeDFSMemo(tc.coins, tc.amount)
		result4 := coinChangeSpaceOptimized(tc.coins, tc.amount)

		fmt.Printf("Coins: %v, Amount: %d\n", tc.coins, tc.amount)
		fmt.Printf("DP: %d\n", result1)
		fmt.Printf("BFS: %d\n", result2)
		fmt.Printf("DFS+Memo: %d\n", result3)
		fmt.Printf("Space-optimized: %d\n", result4)
		fmt.Printf("Expected: %d\n", tc.expected)

		// Test with solution reconstruction
		solution := coinChangeWithSolution(tc.coins, tc.amount)
		fmt.Printf("Min coins: %d, Combination: %v\n", solution.MinCoins, solution.Coins)

		if solution.MinCoins != -1 {
			// Verify the combination sums to target amount
			if sum(solution.Coins) != tc.amount {
				panic("Combination doesn't sum to target amount")
			}
			if len(solution.Coins) != solution.MinCoins {
				panic("Combination length doesn't match min coins")
			}
		}

		if result1 != tc.expected || result2 != tc.expected ||
			result3 != tc.expected || result4 != tc.expected ||
			solution.MinCoins != tc.expected {
			panic("Test failed")
		}
		fmt.Println("✓ Passed")
	}

	// Test all combinations
	fmt.Println("Testing all combinations:")
	testCombos := []struct {
		coins  []int
		amount int
	}{
		{[]int{1, 2, 5}, 5},
		{[]int{2, 3}, 7},
	}

	for _, tc := range testCombos {
		combinations := coinChangeAllCombinations(tc.coins, tc.amount)
		fmt.Printf("Coins: %v, Amount: %d\n", tc.coins, tc.amount)
		fmt.Printf("All combinations: %v\n", combinations)

		// Verify each combination
		for _, combo := range combinations {
			if sum(combo) != tc.amount {
				panic("Invalid combination")
			}
		}

		fmt.Println("✓ All combinations valid")
	}
}
