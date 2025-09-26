from typing import List


def word_break(s: str, word_dict: List[str]) -> bool:
    """
    Check if string can be segmented using dictionary words.
    
    Time Complexity: O(n² + m × k)
    Space Complexity: O(n + m × k)
    """
    word_set = set(word_dict)  # O(1) lookup
    n = len(s)
    dp = [False] * (n + 1)
    dp[0] = True  # Empty string can always be segmented
    
    for i in range(1, n + 1):
        for j in range(i):
            if dp[j] and s[j:i] in word_set:
                dp[i] = True
                break
    
    return dp[n]


# Test cases
if __name__ == "__main__":
    test_cases = [
        ("leetcode", ["leet", "code"], True),
        ("applepenapple", ["apple", "pen"], True),
        ("catsandog", ["cats", "dog", "sand", "and", "cat"], False),
        ("", [], True),
        ("a", ["a"], True),
    ]
    
    for s, word_dict, expected in test_cases:
        result = word_break(s, word_dict)
        print(f"word_break('{s}', {word_dict}) = {result}, expected = {expected}")
        assert result == expected
        print("✓ Passed")