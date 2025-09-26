from typing import List
from collections import deque


def coinChange(coins: List[int], amount: int) -> int:
    """
    Find minimum number of coins needed to make up the amount using DP.

    Dynamic Programming approach - build solution bottom-up.

    Args:
        coins: Array of coin denominations
        amount: Target amount to make

    Returns:
        Minimum number of coins needed, or -1 if impossible

    Time Complexity: O(amount * len(coins))
    Space Complexity: O(amount)
    """
    if amount == 0:
        return 0

    # dp[i] represents minimum coins needed to make amount i
    # Initialize with amount + 1 (impossible value)
    dp = [amount + 1] * (amount + 1)
    dp[0] = 0  # Base case: 0 coins needed for amount 0

    # For each amount from 1 to target
    for current_amount in range(1, amount + 1):
        # Try each coin denomination
        for coin in coins:
            if coin <= current_amount:
                # Update if using this coin gives better result
                dp[current_amount] = min(
                    dp[current_amount],
                    dp[current_amount - coin] + 1
                )

    # Return result if possible, otherwise -1
    return dp[amount] if dp[amount] != amount + 1 else -1


def coinChange_bfs(coins: List[int], amount: int) -> int:
    """
    BFS approach to find minimum coins (shortest path).

    Treats coin change as graph traversal where each state is an amount,
    and edges are coin denominations.

    Time Complexity: O(amount * len(coins))
    Space Complexity: O(amount)
    """
    if amount == 0:
        return 0

    # BFS queue: (current_amount, num_coins_used)
    queue = deque([(0, 0)])
    visited = {0}  # Track visited amounts to avoid cycles

    while queue:
        current_amount, num_coins = queue.popleft()

        # Try each coin denomination
        for coin in coins:
            new_amount = current_amount + coin

            # Check if we reached target
            if new_amount == amount:
                return num_coins + 1

            # Add to queue if within bounds and not visited
            if new_amount < amount and new_amount not in visited:
                visited.add(new_amount)
                queue.append((new_amount, num_coins + 1))

    return -1  # Target amount not reachable


def coinChange_dfs_memo(coins: List[int], amount: int) -> int:
    """
    DFS with memoization (top-down DP).

    Time Complexity: O(amount * len(coins))
    Space Complexity: O(amount)
    """
    memo = {}

    def dfs(remaining: int) -> int:
        """
        Calculate minimum coins needed for remaining amount.

        Args:
            remaining: Amount left to make

        Returns:
            Minimum coins needed, or -1 if impossible
        """
        # Base cases
        if remaining == 0:
            return 0
        if remaining < 0:
            return -1

        # Check memoization
        if remaining in memo:
            return memo[remaining]

        min_coins = float('inf')

        # Try each coin
        for coin in coins:
            if coin <= remaining:
                result = dfs(remaining - coin)
                if result != -1:
                    min_coins = min(min_coins, result + 1)

        # Store result in memo
        memo[remaining] = min_coins if min_coins != float('inf') else -1
        return memo[remaining]

    return dfs(amount)


def coinChange_optimized_space(coins: List[int], amount: int) -> int:
    """
    Space-optimized version for large amounts.

    Uses rolling array technique when only previous states matter.
    For coin change, we need all previous states, so this is mainly
    for demonstration of the concept.
    """
    if amount == 0:
        return 0

    # For coin change, we actually need all previous values
    # So this is equivalent to the standard DP approach
    prev = [amount + 1] * (amount + 1)
    prev[0] = 0

    # Process each coin type
    for coin in coins:
        curr = prev[:]  # Copy previous state
        for current_amount in range(coin, amount + 1):
            curr[current_amount] = min(
                curr[current_amount],
                prev[current_amount - coin] + 1
            )
        prev = curr

    return prev[amount] if prev[amount] != amount + 1 else -1


def coinChange_with_solution(coins: List[int], amount: int) -> tuple:
    """
    Return both minimum coins and the actual coin combination.

    Returns:
        Tuple of (min_coins, list_of_coins_used)
    """
    if amount == 0:
        return 0, []

    # dp[i] = (min_coins, coin_used_to_reach_i)
    dp = [(amount + 1, -1)] * (amount + 1)
    dp[0] = (0, -1)  # Base case

    for current_amount in range(1, amount + 1):
        for coin in coins:
            if coin <= current_amount:
                coins_needed = dp[current_amount - coin][0] + 1
                if coins_needed < dp[current_amount][0]:
                    dp[current_amount] = (coins_needed, coin)

    # If no solution found
    if dp[amount][0] == amount + 1:
        return -1, []

    # Reconstruct solution
    result_coins = []
    current = amount
    while current > 0:
        coin_used = dp[current][1]
        result_coins.append(coin_used)
        current -= coin_used

    return dp[amount][0], result_coins


def coinChange_all_combinations(coins: List[int], amount: int) -> List[List[int]]:
    """
    Find all possible combinations that make the target amount.

    Returns:
        List of all valid coin combinations
    """
    if amount == 0:
        return [[]]

    all_combinations = []

    def backtrack(remaining: int, current_combo: List[int], start_idx: int):
        if remaining == 0:
            all_combinations.append(current_combo[:])
            return

        if remaining < 0:
            return

        for i in range(start_idx, len(coins)):
            coin = coins[i]
            if coin <= remaining:
                current_combo.append(coin)
                # Allow reusing same coin (start_idx = i)
                backtrack(remaining - coin, current_combo, i)
                current_combo.pop()

    backtrack(amount, [], 0)
    return all_combinations


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([1, 2, 5], 11, 3),     # 11 = 5 + 5 + 1
        ([2], 3, -1),           # Impossible
        ([1], 0, 0),            # No coins needed
        ([1, 3, 4], 6, 2),      # 6 = 3 + 3 (not 4 + 1 + 1)
        ([2, 5, 10, 1], 27, 4), # 27 = 10 + 10 + 5 + 2
        ([1, 5, 10, 25], 30, 2), # 30 = 25 + 5
        ([5, 10, 25], 30, 2),   # 30 = 25 + 5
        ([2, 5, 10, 1], 18, 4), # 18 = 10 + 5 + 2 + 1
    ]

    for coins, amount, expected in test_cases:
        result1 = coinChange(coins, amount)
        result2 = coinChange_bfs(coins, amount)
        result3 = coinChange_dfs_memo(coins, amount)
        result4 = coinChange_optimized_space(coins, amount)

        print(f"Coins: {coins}, Amount: {amount}")
        print(f"DP: {result1}")
        print(f"BFS: {result2}")
        print(f"DFS+Memo: {result3}")
        print(f"Space-optimized: {result4}")
        print(f"Expected: {expected}")

        # Test with solution reconstruction
        min_coins, coin_combination = coinChange_with_solution(coins, amount)
        print(f"Min coins: {min_coins}, Combination: {coin_combination}")

        if min_coins != -1:
            # Verify the combination sums to target amount
            assert sum(coin_combination) == amount
            assert len(coin_combination) == min_coins

        assert (result1 == expected and result2 == expected and
                result3 == expected and result4 == expected and
                min_coins == expected)
        print("✓ Passed\n")

    # Test all combinations
    print("Testing all combinations:")
    test_combos = [
        ([1, 2, 5], 5),
        ([2, 3], 7),
    ]

    for coins, amount in test_combos:
        combinations = coinChange_all_combinations(coins, amount)
        print(f"Coins: {coins}, Amount: {amount}")
        print(f"All combinations: {combinations}")

        # Verify each combination
        for combo in combinations:
            assert sum(combo) == amount

        print("✓ All combinations valid\n")