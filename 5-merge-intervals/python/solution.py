from typing import List


def merge(intervals: List[List[int]]) -> List[List[int]]:
    """
    Merge all overlapping intervals.

    Args:
        intervals: List of intervals [start, end]

    Returns:
        List of merged non-overlapping intervals

    Time Complexity: O(n log n)
    Space Complexity: O(1) excluding output array
    """
    if not intervals:
        return []

    # Sort intervals by start time
    intervals.sort(key=lambda x: x[0])

    merged = [intervals[0]]

    for current in intervals[1:]:
        last_merged = merged[-1]

        # Check if current interval overlaps with the last merged interval
        if current[0] <= last_merged[1]:
            # Merge intervals by updating the end time
            last_merged[1] = max(last_merged[1], current[1])
        else:
            # No overlap, add current interval to result
            merged.append(current)

    return merged


def test_merge():
    """Test cases for merge function."""

    # Test case 1
    result1 = merge([[1, 3], [2, 6], [8, 10], [15, 18]])
    expected1 = [[1, 6], [8, 10], [15, 18]]
    assert result1 == expected1

    # Test case 2
    result2 = merge([[1, 4], [4, 5]])
    expected2 = [[1, 5]]
    assert result2 == expected2

    # Test case 3 - Single interval
    result3 = merge([[1, 4]])
    expected3 = [[1, 4]]
    assert result3 == expected3

    # Test case 4 - No overlaps
    result4 = merge([[1, 2], [3, 4], [5, 6]])
    expected4 = [[1, 2], [3, 4], [5, 6]]
    assert result4 == expected4

    print("All test cases passed!")


if __name__ == "__main__":
    test_merge()