def unique_paths(m: int, n: int) -> int:
    """
    Calculate number of unique paths from top-left to bottom-right in m x n grid.
    Robot can only move down or right.

    Args:
        m: Number of rows
        n: Number of columns

    Returns:
        Number of unique paths

    Time Complexity: O(m * n)
    Space Complexity: O(m * n)
    """
    # Create DP table
    dp = [[1] * n for _ in range(m)]

    # Fill the DP table
    for i in range(1, m):
        for j in range(1, n):
            dp[i][j] = dp[i-1][j] + dp[i][j-1]

    return dp[m-1][n-1]


def unique_paths_optimized(m: int, n: int) -> int:
    """
    Space-optimized version using 1D array.

    Time Complexity: O(m * n)
    Space Complexity: O(n)
    """
    # Use 1D array to store current row
    dp = [1] * n

    for i in range(1, m):
        for j in range(1, n):
            dp[j] += dp[j-1]

    return dp[n-1]


def unique_paths_math(m: int, n: int) -> int:
    """
    Mathematical solution using combinatorics.
    We need to make (m-1) down moves and (n-1) right moves.
    Total moves = (m-1) + (n-1) = m + n - 2
    Choose (m-1) positions for down moves = C(m+n-2, m-1)

    Time Complexity: O(min(m, n))
    Space Complexity: O(1)
    """
    # Calculate C(m+n-2, min(m-1, n-1)) to minimize multiplications
    total_moves = m + n - 2
    moves_down = m - 1
    moves_right = n - 1

    # Choose the smaller one to minimize calculations
    k = min(moves_down, moves_right)

    result = 1
    # Calculate C(total_moves, k) = total_moves! / (k! * (total_moves-k)!)
    # We calculate it as: (total_moves * (total_moves-1) * ... * (total_moves-k+1)) / (k!)
    for i in range(k):
        result = result * (total_moves - i) // (i + 1)

    return result


# Test cases
if __name__ == "__main__":
    test_cases = [
        (3, 7, 28),
        (3, 2, 3),
        (1, 1, 1),
        (1, 10, 1),
        (10, 1, 1),
        (3, 3, 6),
    ]

    for m, n, expected in test_cases:
        result1 = unique_paths(m, n)
        result2 = unique_paths_optimized(m, n)
        result3 = unique_paths_math(m, n)

        print(f"unique_paths({m}, {n})")
        print(f"  DP 2D: {result1}")
        print(f"  DP 1D: {result2}")
        print(f"  Math:  {result3}")
        print(f"  Expected: {expected}")

        assert result1 == expected, f"DP 2D failed: expected {expected}, got {result1}"
        assert result2 == expected, f"DP 1D failed: expected {expected}, got {result2}"
        assert result3 == expected, f"Math failed: expected {expected}, got {result3}"
        print("✓ All approaches passed\n")