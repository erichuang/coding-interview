# Best Time to Buy and Sell Stock

## Problem Statement

You are given an array `prices` where `prices[i]` is the price of a given stock on the ith day.

You want to maximize your profit by choosing a single day to buy one stock and choosing a different day in the future to sell that stock.

Return the maximum profit you can achieve from this transaction. If you cannot achieve any profit, return 0.

## Constraints

- 1 ≤ prices.length ≤ 10^5
- 0 ≤ prices[i] ≤ 10^4

## Examples

### Example 1

**Input:** prices = [7,1,5,3,6,4]
**Output:** 5
**Explanation:** Buy on day 2 (price = 1) and sell on day 5 (price = 6), profit = 6-1 = 5.
Note that buying on day 2 and selling on day 1 is not allowed because you must buy before you sell.

### Example 2

**Input:** prices = [7,6,4,3,2,1]
**Output:** 0
**Explanation:** In this case, no transactions are done and the max profit = 0.

### Example 3

**Input:** prices = [1,2,3,4,5]
**Output:** 4
**Explanation:** Buy on day 1 (price = 1) and sell on day 5 (price = 5), profit = 5-1 = 4.

## Solution Approach

This problem can be solved efficiently with a single pass through the array by keeping track of:

1. The minimum price seen so far (best buying opportunity)
2. The maximum profit achievable so far

### Algorithm

- Initialize `min_price` to first price and `max_profit` to 0
- For each price:
  - If current price < `min_price`, update `min_price` (better buying opportunity)
  - Calculate profit if we sell at current price: `current_price - min_price`
  - Update `max_profit` if this profit is better

### Key Insight

We need to find the maximum difference between two elements where the larger element appears after the smaller element. This is similar to finding the maximum subarray sum.

**Time Complexity:** O(n) - Single pass through array
**Space Complexity:** O(1) - Only constant extra space
