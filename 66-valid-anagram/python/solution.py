from collections import Counter


def is_anagram(s: str, t: str) -> bool:
    """
    Check if two strings are anagrams using character frequency count.

    Args:
        s: First string
        t: Second string

    Returns:
        True if strings are anagrams, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(k) where k is number of unique characters
    """
    if len(s) != len(t):
        return False

    return Counter(s) == Counter(t)


def is_anagram_sorting(s: str, t: str) -> bool:
    """
    Check if two strings are anagrams using sorting approach.

    Time Complexity: O(n log n)
    Space Complexity: O(1) or O(n) depending on sorting algorithm
    """
    if len(s) != len(t):
        return False

    return sorted(s) == sorted(t)


def is_anagram_array(s: str, t: str) -> bool:
    """
    Check if two strings are anagrams using character array approach.

    Time Complexity: O(n)
    Space Complexity: O(1) - Fixed size array for 26 letters
    """
    if len(s) != len(t):
        return False

    # Count frequency of each character (a-z)
    char_count = [0] * 26

    for i in range(len(s)):
        char_count[ord(s[i]) - ord('a')] += 1
        char_count[ord(t[i]) - ord('a')] -= 1

    # All counts should be zero if strings are anagrams
    return all(count == 0 for count in char_count)


def is_anagram_manual_count(s: str, t: str) -> bool:
    """
    Check if two strings are anagrams using manual character counting.

    Time Complexity: O(n)
    Space Complexity: O(k) where k is number of unique characters
    """
    if len(s) != len(t):
        return False

    char_count = {}

    # Count characters in s
    for char in s:
        char_count[char] = char_count.get(char, 0) + 1

    # Subtract characters in t
    for char in t:
        if char not in char_count:
            return False
        char_count[char] -= 1
        if char_count[char] == 0:
            del char_count[char]

    # Dictionary should be empty if strings are anagrams
    return len(char_count) == 0


def main():
    """Test the is_anagram functions with example cases."""
    test_cases = [
        ("anagram", "nagaram", True),
        ("rat", "car", False),
        ("listen", "silent", True),
        ("hello", "bello", False),
        ("", "", True),
        ("a", "b", False),
        ("ab", "ba", True),
        ("abc", "def", False),
    ]

    for i, (s, t, expected) in enumerate(test_cases):
        result1 = is_anagram(s, t)
        result2 = is_anagram_sorting(s, t)
        result3 = is_anagram_array(s, t)
        result4 = is_anagram_manual_count(s, t)

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"
        status4 = "✓" if result4 == expected else "✗"

        print(f"Test {i + 1}: {status1} counter('{s}', '{t}') = {result1}")
        print(f"         {status2} sorting('{s}', '{t}') = {result2}")
        print(f"         {status3} array('{s}', '{t}') = {result3}")
        print(f"         {status4} manual('{s}', '{t}') = {result4}, expected {expected}")


if __name__ == "__main__":
    main()