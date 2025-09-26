# Coin Change

## Problem Description

You are given an integer array `coins` representing coins of different denominations and an integer `amount` representing a total amount of money.

Return the fewest number of coins that you need to make up that amount. If that amount of money cannot be made up by any combination of the coins, return `-1`.

You may assume that you have an infinite number of each kind of coin.

## Constraints

- `1 <= coins.length <= 12`
- `1 <= coins[i] <= 2^31 - 1`
- `0 <= amount <= 10^4`

## Examples

### Example 1

```text
Input: coins = [1,2,5], amount = 11
Output: 3
Explanation: 11 = 5 + 5 + 1
```

### Example 2

```text
Input: coins = [2], amount = 3
Output: -1
Explanation: Cannot make amount 3 with only coin of denomination 2
```

### Example 3

```text
Input: coins = [1], amount = 0
Output: 0
Explanation: No coins needed to make amount 0
```

## Solution Approaches

### Approach 1: Dynamic Programming (Bottom-Up)

Use DP where `dp[i]` represents the minimum number of coins needed to make amount `i`.

**Algorithm:**

1. Initialize `dp` array with size `amount + 1` filled with `amount + 1` (impossible value)
2. Set `dp[0] = 0` (base case: 0 coins needed for amount 0)
3. For each amount from 1 to target amount:
   - For each coin denomination:
     - If coin <= current amount, update `dp[amount] = min(dp[amount], dp[amount - coin] + 1)`
4. Return `dp[amount]` if it's not the initial impossible value, else `-1`

**Time Complexity:** O(amount × coins.length)
**Space Complexity:** O(amount)

### Approach 2: BFS (Level-Order)

Use BFS to find the minimum number of "steps" (coins) to reach the target amount.

**Algorithm:**

1. Use queue starting with amount 0 and level 0
2. For each level, try all possible coin additions
3. Use visited set to avoid redundant calculations
4. Return level when target amount is reached
5. Return -1 if queue is empty without reaching target

**Time Complexity:** O(amount × coins.length)
**Space Complexity:** O(amount) for visited set and queue

### Approach 3: DFS with Memoization (Top-Down)

Recursive approach with memoization to avoid redundant calculations.

**Algorithm:**

1. Define recursive function that calculates minimum coins for remaining amount
2. Base cases: amount = 0 (return 0), amount < 0 (return -1)
3. Try each coin and recursively solve for remaining amount
4. Memoize results to avoid recalculation
5. Return minimum result among all coin choices

**Time Complexity:** O(amount × coins.length)
**Space Complexity:** O(amount) for memoization

### Key Insights

- This is a classic unbounded knapsack problem variation
- DP approach builds solution bottom-up from smaller amounts
- BFS approach finds shortest path in terms of number of coins
- Greedy approach doesn't work (e.g., coins=[1,3,4], amount=6)
- Memoization prevents exponential time complexity in recursive approach
