def length_of_longest_substring(s: str) -> int:
    """
    Find the length of the longest substring without repeating characters.

    Args:
        s: Input string

    Returns:
        Length of longest substring without repeating characters

    Time Complexity: O(n)
    Space Complexity: O(min(m,n)) where m is character set size
    """
    char_index = {}
    left = 0
    max_length = 0

    for right, char in enumerate(s):
        if char in char_index and char_index[char] >= left:
            # Move left pointer to skip the duplicate
            left = char_index[char] + 1

        # Update character position
        char_index[char] = right

        # Update maximum length
        max_length = max(max_length, right - left + 1)

    return max_length


def test_length_of_longest_substring():
    """Test cases for length_of_longest_substring function."""

    assert length_of_longest_substring("abcabcbb") == 3
    assert length_of_longest_substring("bbbbb") == 1
    assert length_of_longest_substring("pwwkew") == 3
    assert length_of_longest_substring("") == 0
    assert length_of_longest_substring("au") == 2
    assert length_of_longest_substring("dvdf") == 3

    print("All test cases passed!")


if __name__ == "__main__":
    test_length_of_longest_substring()