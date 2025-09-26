from typing import List


def erase_overlap_intervals(intervals: List[List[int]]) -> int:
    """
    Find minimum number of intervals to remove to make rest non-overlapping.

    Args:
        intervals: List of intervals where each interval is [start, end]

    Returns:
        Minimum number of intervals to remove

    Time Complexity: O(n log n) - Sorting dominates
    Space Complexity: O(1) - Only using constant extra space
    """
    if not intervals:
        return 0

    # Sort intervals by their end time (greedy choice)
    intervals.sort(key=lambda x: x[1])

    removals = 0
    last_end = intervals[0][1]

    # Start from second interval since first is always kept
    for i in range(1, len(intervals)):
        start, end = intervals[i]

        # If current interval overlaps with previous kept interval
        if start < last_end:
            removals += 1
        else:
            # Keep this interval, update last_end
            last_end = end

    return removals


def erase_overlap_intervals_sort_start(intervals: List[List[int]]) -> int:
    """
    Alternative approach: sort by start time and use greedy selection.

    Time Complexity: O(n log n)
    Space Complexity: O(1)
    """
    if not intervals:
        return 0

    # Sort intervals by start time
    intervals.sort(key=lambda x: x[0])

    removals = 0
    i = 0

    while i < len(intervals) - 1:
        # If current interval overlaps with next
        if intervals[i][1] > intervals[i + 1][0]:
            removals += 1
            # Remove the interval with later end time
            if intervals[i][1] > intervals[i + 1][1]:
                # Remove current interval (keep next)
                intervals[i] = intervals[i + 1]
            # Skip the next interval (it's been considered)
            i += 2
        else:
            i += 1

    return removals


def main():
    """Test the erase_overlap_intervals functions with example cases."""
    test_cases = [
        [[1,2],[2,3],[3,4],[1,3]],
        [[1,2],[1,2],[1,2]],
        [[1,2],[2,3]],
        [[1,100],[11,22],[1,11],[2,12]],
        [[-52,31],[-73,-26],[82,97],[-65,-11],[-62,-49],[95,99],[58,95],[-31,49],[66,98],[-63,2],[30,47],[-40,-26]],
    ]

    expected = [1, 2, 0, 2, 7]

    for i, intervals in enumerate(test_cases):
        # Make copies to avoid modifying original
        intervals1 = [interval[:] for interval in intervals]
        intervals2 = [interval[:] for interval in intervals]

        result1 = erase_overlap_intervals(intervals1)
        result2 = erase_overlap_intervals_sort_start(intervals2)

        status1 = "✓" if result1 == expected[i] else "✗"
        status2 = "✓" if result2 == expected[i] else "✗"

        print(f"Test {i+1}:")
        print(f"  Intervals:    {intervals}")
        print(f"  Sort by end:  {result1} {status1}")
        print(f"  Sort by start: {result2} {status2}")
        print(f"  Expected:     {expected[i]}")
        print()


if __name__ == "__main__":
    main()