package main

import "fmt"

// maxProfit finds maximum profit from buying and selling stock once.
// Time Complexity: O(n)
// Space Complexity: O(1)
func maxProfit(prices []int) int {
	if len(prices) < 2 {
		return 0
	}

	minPrice := prices[0]
	maxProfitVal := 0

	for i := 1; i < len(prices); i++ {
		// Update minimum price if we found a better buying opportunity
		if prices[i] < minPrice {
			minPrice = prices[i]
		}

		// Calculate profit if we sell at current price
		currentProfit := prices[i] - minPrice

		// Update maximum profit
		if currentProfit > maxProfitVal {
			maxProfitVal = currentProfit
		}
	}

	return maxProfitVal
}

// maxProfitWithDays finds maximum profit and returns the buy/sell days along with profit.
func maxProfitWithDays(prices []int) (int, int, int) {
	if len(prices) < 2 {
		return 0, -1, -1
	}

	minPrice := prices[0]
	maxProfitVal := 0
	buyDay := 0
	sellDay := 0
	bestBuyDay := 0

	for i := 1; i < len(prices); i++ {
		if prices[i] < minPrice {
			minPrice = prices[i]
			bestBuyDay = i
		}

		currentProfit := prices[i] - minPrice
		if currentProfit > maxProfitVal {
			maxProfitVal = currentProfit
			buyDay = bestBuyDay
			sellDay = i
		}
	}

	if maxProfitVal == 0 {
		return 0, -1, -1
	}
	return maxProfitVal, buyDay, sellDay
}

// maxProfitKadane uses Kadane's algorithm approach.
// Transform the problem to finding maximum subarray sum of price differences.
// Time Complexity: O(n)
// Space Complexity: O(1)
func maxProfitKadane(prices []int) int {
	if len(prices) < 2 {
		return 0
	}

	maxProfitVal := 0
	currentProfit := 0

	for i := 1; i < len(prices); i++ {
		// Daily profit/loss
		dailyChange := prices[i] - prices[i-1]

		// Either start fresh or accumulate
		currentProfit = max(0, currentProfit+dailyChange)

		// Update maximum profit
		maxProfitVal = max(maxProfitVal, currentProfit)
	}

	return maxProfitVal
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func main() {
	testCases := []struct {
		prices   []int
		expected int
	}{
		{[]int{7, 1, 5, 3, 6, 4}, 5},
		{[]int{7, 6, 4, 3, 2, 1}, 0},
		{[]int{1, 2, 3, 4, 5}, 4},
		{[]int{1}, 0},
		{[]int{1, 2}, 1},
		{[]int{2, 1}, 0},
		{[]int{3, 3, 5, 0, 0, 3, 1, 4}, 4},
	}

	for _, tc := range testCases {
		result1 := maxProfit(tc.prices)
		result2 := maxProfitKadane(tc.prices)
		profit, buyDay, sellDay := maxProfitWithDays(tc.prices)

		fmt.Printf("Prices: %v\n", tc.prices)
		fmt.Printf("Max profit (greedy): %d\n", result1)
		fmt.Printf("Max profit (Kadane): %d\n", result2)
		if profit > 0 {
			fmt.Printf("Buy on day %d (price=%d), sell on day %d (price=%d)\n",
				buyDay, tc.prices[buyDay], sellDay, tc.prices[sellDay])
		}
		fmt.Printf("Expected: %d\n", tc.expected)

		if result1 != tc.expected {
			fmt.Printf("❌ Greedy failed: expected %d, got %d\n", tc.expected, result1)
			return
		}
		if result2 != tc.expected {
			fmt.Printf("❌ Kadane failed: expected %d, got %d\n", tc.expected, result2)
			return
		}
		if profit != tc.expected {
			fmt.Printf("❌ With days failed: expected %d, got %d\n", tc.expected, profit)
			return
		}
		fmt.Println("✅ All approaches passed")
	}

	fmt.Println("All test cases passed!")
}
