def longest_palindrome(s: str) -> str:
    """
    Find the longest palindromic substring.

    Args:
        s: Input string

    Returns:
        Longest palindromic substring

    Time Complexity: O(n²)
    Space Complexity: O(1)
    """
    if not s:
        return ""

    start = 0
    max_len = 1

    def expand_around_center(left: int, right: int) -> int:
        while left >= 0 and right < len(s) and s[left] == s[right]:
            left -= 1
            right += 1
        return right - left - 1

    for i in range(len(s)):
        # Check for odd-length palindromes (center is at i)
        len1 = expand_around_center(i, i)

        # Check for even-length palindromes (center is between i and i+1)
        len2 = expand_around_center(i, i + 1)

        # Get the maximum length from both cases
        curr_max = max(len1, len2)

        if curr_max > max_len:
            max_len = curr_max
            start = i - (curr_max - 1) // 2

    return s[start:start + max_len]


def test_longest_palindrome():
    """Test cases for longest_palindrome function."""

    assert longest_palindrome("babad") in ["bab", "aba"]
    assert longest_palindrome("cbbd") == "bb"
    assert longest_palindrome("a") == "a"
    assert longest_palindrome("ac") in ["a", "c"]

    print("All test cases passed!")


if __name__ == "__main__":
    test_longest_palindrome()