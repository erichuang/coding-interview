"""
Partition Labels - Greedy Algorithm

Problem: Partition a string into as many parts as possible so that each letter
appears in at most one part.

Approach:
1. Find the last occurrence of each character
2. Use greedy approach to extend partitions as needed
3. When we reach the end of current partition, start a new one

Time Complexity: O(n) - Two passes through the string
Space Complexity: O(1) - Fixed size array for lowercase letters
"""

from typing import List


def partition_labels(s: str) -> List[int]:
    """
    Partition string into maximum number of parts where each letter
    appears in at most one part.

    Args:
        s: Input string containing only lowercase English letters

    Returns:
        List of integers representing the size of each part
    """
    # Find last occurrence of each character
    last_occurrence = {}
    for i, char in enumerate(s):
        last_occurrence[char] = i

    result = []
    start = 0
    end = 0

    for i, char in enumerate(s):
        # Extend current partition to include last occurrence of current character
        end = max(end, last_occurrence[char])

        # If we've reached the end of current partition, finalize it
        if i == end:
            result.append(end - start + 1)
            start = i + 1

    return result


def partition_labels_optimized(s: str) -> List[int]:
    """
    Optimized version using array instead of dictionary for character mapping.

    Args:
        s: Input string containing only lowercase English letters

    Returns:
        List of integers representing the size of each part
    """
    # Use array for last occurrence (26 lowercase letters)
    last_occurrence = [0] * 26

    # Find last occurrence of each character
    for i, char in enumerate(s):
        last_occurrence[ord(char) - ord('a')] = i

    result = []
    start = 0
    end = 0

    for i, char in enumerate(s):
        # Extend current partition to include last occurrence of current character
        end = max(end, last_occurrence[ord(char) - ord('a')])

        # If we've reached the end of current partition, finalize it
        if i == end:
            result.append(end - start + 1)
            start = i + 1

    return result


# Test cases
def test_partition_labels():
    """Test the partition_labels functions with various test cases."""

    test_cases = [
        ("ababcbacadefegdehijhklij", [9, 7, 8]),
        ("eccbbbbdec", [10]),
        ("a", [1]),
        ("ab", [1, 1]),
        ("abcabc", [6]),
        ("abcdef", [1, 1, 1, 1, 1, 1]),
    ]

    for s, expected in test_cases:
        result1 = partition_labels(s)
        result2 = partition_labels_optimized(s)

        print(f"Input: '{s}'")
        print(f"Expected: {expected}")
        print(f"Got (dict): {result1}")
        print(f"Got (array): {result2}")
        print(f"Pass: {result1 == expected and result2 == expected}")
        print()


if __name__ == "__main__":
    test_partition_labels()