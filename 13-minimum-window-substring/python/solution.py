from collections import Counter, defaultdict


def min_window(s: str, t: str) -> str:
    """
    Find the minimum window substring containing all characters of t.

    Args:
        s: Source string
        t: Target string with required characters

    Returns:
        Minimum window substring or empty string if none exists

    Time Complexity: O(m + n)
    Space Complexity: O(m + n)
    """
    if not s or not t or len(s) < len(t):
        return ""

    # Count characters in t
    dict_t = Counter(t)
    required = len(dict_t)

    # Sliding window
    left = right = 0
    formed = 0  # Number of unique characters in current window with desired frequency

    window_counts = defaultdict(int)

    # Answer tuple (window length, left, right)
    ans = float("inf"), None, None

    while right < len(s):
        # Add character from the right to window
        character = s[right]
        window_counts[character] += 1

        # If frequency of current character added equals to the desired count in t then increment formed
        if character in dict_t and window_counts[character] == dict_t[character]:
            formed += 1

        # Try to contract the window till it ceases to be 'desirable'
        while left <= right and formed == required:
            character = s[left]

            # Save the smallest window
            if right - left + 1 < ans[0]:
                ans = (right - left + 1, left, right)

            # Character at position left is no longer part of the window
            window_counts[character] -= 1
            if character in dict_t and window_counts[character] < dict_t[character]:
                formed -= 1

            # Move left pointer ahead for next iteration
            left += 1

        # Keep expanding the window until all conditions are met
        right += 1

    return "" if ans[0] == float("inf") else s[ans[1]:ans[2] + 1]


def test_min_window():
    """Test cases for min_window function."""

    assert min_window("ADOBECODEBANC", "ABC") == "BANC"
    assert min_window("a", "a") == "a"
    assert min_window("a", "aa") == ""
    assert min_window("ab", "b") == "b"

    print("All test cases passed!")


if __name__ == "__main__":
    test_min_window()