def longest_common_subsequence(text1: str, text2: str) -> int:
    """
    Find length of longest common subsequence between two strings.
    
    Time Complexity: O(m * n)
    Space Complexity: O(m * n)
    """
    m, n = len(text1), len(text2)
    
    # Create DP table
    dp = [[0] * (n + 1) for _ in range(m + 1)]
    
    # Fill DP table
    for i in range(1, m + 1):
        for j in range(1, n + 1):
            if text1[i - 1] == text2[j - 1]:
                dp[i][j] = 1 + dp[i - 1][j - 1]
            else:
                dp[i][j] = max(dp[i - 1][j], dp[i][j - 1])
    
    return dp[m][n]


def lcs_optimized(text1: str, text2: str) -> int:
    """
    Space-optimized version using only two rows.
    
    Time Complexity: O(m * n)
    Space Complexity: O(min(m, n))
    """
    # Ensure text1 is the shorter string
    if len(text1) > len(text2):
        text1, text2 = text2, text1
    
    m, n = len(text1), len(text2)
    prev = [0] * (m + 1)
    curr = [0] * (m + 1)
    
    for i in range(1, n + 1):
        for j in range(1, m + 1):
            if text2[i - 1] == text1[j - 1]:
                curr[j] = 1 + prev[j - 1]
            else:
                curr[j] = max(prev[j], curr[j - 1])
        prev, curr = curr, prev
    
    return prev[m]


# Test cases
if __name__ == "__main__":
    test_cases = [
        ("abcde", "ace", 3),
        ("abc", "abc", 3),
        ("abc", "def", 0),
        ("", "", 0),
        ("a", "a", 1),
        ("abcd", "acbd", 3),
    ]
    
    for text1, text2, expected in test_cases:
        result1 = longest_common_subsequence(text1, text2)
        result2 = lcs_optimized(text1, text2)
        
        print(f"LCS('{text1}', '{text2}') = {result1}, optimized = {result2}, expected = {expected}")
        assert result1 == expected
        assert result2 == expected
        print("✓ Passed")