"""
Candy - Greedy Algorithm

Problem: Distribute minimum candies to children based on ratings with constraints:
- Each child gets at least 1 candy
- Children with higher rating get more candies than neighbors

Approach:
1. Left-to-right pass: Handle left neighbor constraint
2. Right-to-left pass: Handle right neighbor constraint
3. Take maximum of both requirements for each position

Time Complexity: O(n) - Two passes through array
Space Complexity: O(n) - Array to store candy distribution
"""

from typing import List


def candy(ratings: List[int]) -> int:
    """
    Calculate minimum candies needed to satisfy rating constraints.

    Args:
        ratings: List of children's ratings

    Returns:
        Minimum number of candies needed
    """
    if not ratings:
        return 0

    n = len(ratings)
    candies = [1] * n  # Each child gets at least 1 candy

    # Left to right pass - handle left neighbor constraint
    for i in range(1, n):
        if ratings[i] > ratings[i - 1]:
            candies[i] = candies[i - 1] + 1

    # Right to left pass - handle right neighbor constraint
    for i in range(n - 2, -1, -1):
        if ratings[i] > ratings[i + 1]:
            candies[i] = max(candies[i], candies[i + 1] + 1)

    return sum(candies)


def candy_optimized(ratings: List[int]) -> int:
    """
    Space-optimized version that calculates total without storing all candies.
    Still uses O(n) space but with better constants.

    Args:
        ratings: List of children's ratings

    Returns:
        Minimum number of candies needed
    """
    if not ratings:
        return 0

    n = len(ratings)
    left_candies = [1] * n

    # Left to right pass
    for i in range(1, n):
        if ratings[i] > ratings[i - 1]:
            left_candies[i] = left_candies[i - 1] + 1

    # Right to left pass - calculate on the fly
    total = left_candies[n - 1]
    right_candy = 1

    for i in range(n - 2, -1, -1):
        if ratings[i] > ratings[i + 1]:
            right_candy += 1
        else:
            right_candy = 1

        # Take maximum of left and right requirements
        total += max(left_candies[i], right_candy)

    return total


def candy_single_pass(ratings: List[int]) -> int:
    """
    Advanced O(1) space solution using peak and valley detection.
    More complex but space-optimal.

    Args:
        ratings: List of children's ratings

    Returns:
        Minimum number of candies needed
    """
    if not ratings:
        return 0

    n = len(ratings)
    if n == 1:
        return 1

    total = 0
    i = 0

    while i < n:
        # Handle flat regions (equal ratings)
        if i == n - 1 or ratings[i] == ratings[i + 1]:
            total += 1
            i += 1
            continue

        # Handle increasing sequence
        peak = 1
        while i < n - 1 and ratings[i] < ratings[i + 1]:
            peak += 1
            total += peak
            i += 1

        # Handle decreasing sequence
        valley = 1
        start_i = i
        while i < n - 1 and ratings[i] > ratings[i + 1]:
            valley += 1
            total += valley
            i += 1

        # Adjust peak if it was part of decreasing sequence
        if start_i < i:  # We had a decreasing sequence
            total += max(0, valley - peak)

    return total


# Test cases
def test_candy():
    """Test the candy functions with various test cases."""

    test_cases = [
        ([1, 0, 2], 5),
        ([1, 2, 2], 4),
        ([1], 1),
        ([1, 2, 3, 4, 5], 15),  # Strictly increasing
        ([5, 4, 3, 2, 1], 15),  # Strictly decreasing
        ([1, 3, 2, 2, 1], 7),   # Peak in middle
        ([1, 2, 87, 87, 87, 2, 1], 13),  # Plateau
        ([1, 6, 10, 8, 7, 3, 2], 18),   # Peak then decrease
    ]

    for ratings, expected in test_cases:
        result1 = candy(ratings)
        result2 = candy_optimized(ratings)
        result3 = candy_single_pass(ratings)

        print(f"Input: {ratings}")
        print(f"Expected: {expected}")
        print(f"Got (basic): {result1}")
        print(f"Got (optimized): {result2}")
        print(f"Got (single pass): {result3}")
        print(f"Pass: {result1 == expected and result2 == expected and result3 == expected}")
        print()


if __name__ == "__main__":
    test_candy()