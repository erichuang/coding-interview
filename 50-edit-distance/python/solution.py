def min_distance(word1: str, word2: str) -> int:
    """
    Calculate the minimum edit distance between two strings.

    Args:
        word1: First string
        word2: Second string

    Returns:
        Minimum number of operations to convert word1 to word2

    Time Complexity: O(m * n)
    Space Complexity: O(m * n)
    """
    m, n = len(word1), len(word2)

    # Create DP table
    dp = [[0] * (n + 1) for _ in range(m + 1)]

    # Initialize base cases
    for i in range(m + 1):
        dp[i][0] = i  # Delete i characters
    for j in range(n + 1):
        dp[0][j] = j  # Insert j characters

    # Fill DP table
    for i in range(1, m + 1):
        for j in range(1, n + 1):
            if word1[i - 1] == word2[j - 1]:
                # Characters match, no operation needed
                dp[i][j] = dp[i - 1][j - 1]
            else:
                # Take minimum of three operations
                dp[i][j] = 1 + min(
                    dp[i - 1][j],      # Delete
                    dp[i][j - 1],      # Insert
                    dp[i - 1][j - 1]   # Replace
                )

    return dp[m][n]


def min_distance_optimized(word1: str, word2: str) -> int:
    """
    Space-optimized version using only two rows.

    Time Complexity: O(m * n)
    Space Complexity: O(min(m, n))
    """
    m, n = len(word1), len(word2)

    # Ensure word2 is the shorter string for space optimization
    if m < n:
        word1, word2 = word2, word1
        m, n = n, m

    # Use only two rows
    prev = list(range(n + 1))
    curr = [0] * (n + 1)

    for i in range(1, m + 1):
        curr[0] = i
        for j in range(1, n + 1):
            if word1[i - 1] == word2[j - 1]:
                curr[j] = prev[j - 1]
            else:
                curr[j] = 1 + min(prev[j], curr[j - 1], prev[j - 1])
        prev, curr = curr, prev

    return prev[n]


# Test cases
if __name__ == "__main__":
    test_cases = [
        ("horse", "ros", 3),
        ("intention", "execution", 5),
        ("", "abc", 3),
        ("abc", "", 3),
        ("", "", 0),
        ("same", "same", 0),
    ]

    for word1, word2, expected in test_cases:
        result = min_distance(word1, word2)
        result_opt = min_distance_optimized(word1, word2)
        print(f"min_distance('{word1}', '{word2}') = {result}, expected = {expected}")
        print(f"min_distance_optimized('{word1}', '{word2}') = {result_opt}")
        assert result == expected, f"Expected {expected}, got {result}"
        assert result_opt == expected, f"Expected {expected}, got {result_opt}"
        print("✓ Passed\n")