from typing import List


def max_profit(prices: List[int]) -> int:
    """
    Find maximum profit from buying and selling stock once.
    
    Args:
        prices: List of stock prices where prices[i] is price on day i
    
    Returns:
        Maximum profit achievable, or 0 if no profit possible
    
    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not prices or len(prices) < 2:
        return 0
    
    min_price = prices[0]
    max_profit = 0
    
    for price in prices[1:]:
        # Update minimum price if we found a better buying opportunity
        min_price = min(min_price, price)
        
        # Calculate profit if we sell at current price
        current_profit = price - min_price
        
        # Update maximum profit
        max_profit = max(max_profit, current_profit)
    
    return max_profit


def max_profit_with_days(prices: List[int]) -> tuple[int, int, int]:
    """
    Find maximum profit and return the buy/sell days along with profit.
    
    Returns:
        Tuple of (max_profit, buy_day, sell_day)
        If no profit possible, returns (0, -1, -1)
    """
    if not prices or len(prices) < 2:
        return 0, -1, -1
    
    min_price = prices[0]
    max_profit = 0
    buy_day = 0
    sell_day = 0
    best_buy_day = 0
    
    for i, price in enumerate(prices[1:], 1):
        if price < min_price:
            min_price = price
            best_buy_day = i
        
        current_profit = price - min_price
        if current_profit > max_profit:
            max_profit = current_profit
            buy_day = best_buy_day
            sell_day = i
    
    if max_profit == 0:
        return 0, -1, -1
    return max_profit, buy_day, sell_day


def max_profit_kadane_style(prices: List[int]) -> int:
    """
    Alternative solution using Kadane's algorithm approach.
    Transform the problem to finding maximum subarray sum of price differences.
    
    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not prices or len(prices) < 2:
        return 0
    
    max_profit = 0
    current_profit = 0
    
    for i in range(1, len(prices)):
        # Daily profit/loss
        daily_change = prices[i] - prices[i-1]
        
        # Either start fresh or accumulate
        current_profit = max(0, current_profit + daily_change)
        
        # Update maximum profit
        max_profit = max(max_profit, current_profit)
    
    return max_profit


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([7, 1, 5, 3, 6, 4], 5),
        ([7, 6, 4, 3, 2, 1], 0),
        ([1, 2, 3, 4, 5], 4),
        ([1], 0),
        ([1, 2], 1),
        ([2, 1], 0),
        ([3, 3, 5, 0, 0, 3, 1, 4], 4),
    ]
    
    for prices, expected in test_cases:
        result1 = max_profit(prices)
        result2 = max_profit_kadane_style(prices)
        profit, buy_day, sell_day = max_profit_with_days(prices)
        
        print(f"Prices: {prices}")
        print(f"Max profit (greedy): {result1}")
        print(f"Max profit (Kadane): {result2}")
        if profit > 0:
            print(f"Buy on day {buy_day} (price={prices[buy_day]}), " +
                  f"sell on day {sell_day} (price={prices[sell_day]})")
        print(f"Expected: {expected}")
        
        assert result1 == expected, f"Greedy failed: expected {expected}, got {result1}"
        assert result2 == expected, f"Kadane failed: expected {expected}, got {result2}"
        assert profit == expected, f"With days failed: expected {expected}, got {profit}"
        print("✅ All approaches passed\n")