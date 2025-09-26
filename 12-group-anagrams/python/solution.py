from typing import List
from collections import defaultdict


def group_anagrams(strs: List[str]) -> List[List[str]]:
    """
    Group anagrams together.

    Args:
        strs: List of strings

    Returns:
        List of lists where each inner list contains anagrams

    Time Complexity: O(n * k log k)
    Space Complexity: O(n * k)
    """
    anagram_map = defaultdict(list)

    for s in strs:
        # Sort the string to create a canonical key for anagrams
        sorted_str = ''.join(sorted(s))
        anagram_map[sorted_str].append(s)

    return list(anagram_map.values())


def test_group_anagrams():
    """Test cases for group_anagrams function."""

    # Test case 1
    result1 = group_anagrams(["eat", "tea", "tan", "ate", "nat", "bat"])
    # Sort each group and the result for comparison
    result1_sorted = [sorted(group) for group in result1]
    result1_sorted.sort()
    expected1_sorted = [["bat"], ["nat", "tan"], ["ate", "eat", "tea"]]
    expected1_sorted = [sorted(group) for group in expected1_sorted]
    expected1_sorted.sort()
    assert result1_sorted == expected1_sorted

    # Test case 2
    result2 = group_anagrams([""])
    assert result2 == [[""]]

    # Test case 3
    result3 = group_anagrams(["a"])
    assert result3 == [["a"]]

    print("All test cases passed!")


if __name__ == "__main__":
    test_group_anagrams()