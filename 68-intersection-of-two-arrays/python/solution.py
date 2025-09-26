from typing import List
import bisect


def intersection(nums1: List[int], nums2: List[int]) -> List[int]:
    """
    Find intersection of two arrays using hash set approach.

    Args:
        nums1: First integer array
        nums2: Second integer array

    Returns:
        Array containing unique intersection elements

    Time Complexity: O(n + m)
    Space Complexity: O(n + m)
    """
    set1 = set(nums1)
    set2 = set(nums2)
    return list(set1 & set2)


def intersection_two_sets(nums1: List[int], nums2: List[int]) -> List[int]:
    """
    Find intersection using two hash sets approach.

    Time Complexity: O(n + m)
    Space Complexity: O(n)
    """
    set1 = set(nums1)
    result = set()

    for num in nums2:
        if num in set1:
            result.add(num)

    return list(result)


def intersection_sorting(nums1: List[int], nums2: List[int]) -> List[int]:
    """
    Find intersection using sorting and two pointers approach.

    Time Complexity: O(n log n + m log m)
    Space Complexity: O(1) if in-place sorting
    """
    nums1.sort()
    nums2.sort()

    i = j = 0
    result = []

    while i < len(nums1) and j < len(nums2):
        if nums1[i] == nums2[j]:
            # Add to result if not already present
            if not result or result[-1] != nums1[i]:
                result.append(nums1[i])
            i += 1
            j += 1
        elif nums1[i] < nums2[j]:
            i += 1
        else:
            j += 1

    return result


def intersection_binary_search(nums1: List[int], nums2: List[int]) -> List[int]:
    """
    Find intersection using binary search approach.

    Time Complexity: O(min(n,m) * log(max(n,m)))
    Space Complexity: O(1)
    """
    # Make nums1 the smaller array
    if len(nums1) > len(nums2):
        nums1, nums2 = nums2, nums1

    nums2_sorted = sorted(nums2)
    result = set()

    for num in nums1:
        # Binary search for num in nums2
        pos = bisect.bisect_left(nums2_sorted, num)
        if pos < len(nums2_sorted) and nums2_sorted[pos] == num:
            result.add(num)

    return list(result)


def main():
    """Test the intersection functions with example cases."""
    test_cases = [
        ([1, 2, 2, 1], [2, 2], [2]),
        ([4, 9, 5], [9, 4, 9, 8, 4], [4, 9]),
        ([1, 2, 3], [4, 5, 6], []),
        ([1], [1], [1]),
        ([1, 2, 3, 4, 5], [1, 2], [1, 2]),
        ([], [1, 2, 3], []),
        ([1, 1, 1], [1], [1]),
    ]

    for i, (nums1, nums2, expected) in enumerate(test_cases):
        result1 = sorted(intersection(nums1.copy(), nums2.copy()))
        result2 = sorted(intersection_two_sets(nums1.copy(), nums2.copy()))
        result3 = sorted(intersection_sorting(nums1.copy(), nums2.copy()))
        result4 = sorted(intersection_binary_search(nums1.copy(), nums2.copy()))

        expected_sorted = sorted(expected)

        status1 = "✓" if result1 == expected_sorted else "✗"
        status2 = "✓" if result2 == expected_sorted else "✗"
        status3 = "✓" if result3 == expected_sorted else "✗"
        status4 = "✓" if result4 == expected_sorted else "✗"

        print(f"Test {i + 1}: {status1} set_intersection({nums1}, {nums2}) = {result1}")
        print(f"         {status2} two_sets({nums1}, {nums2}) = {result2}")
        print(f"         {status3} sorting({nums1}, {nums2}) = {result3}")
        print(f"         {status4} binary_search({nums1}, {nums2}) = {result4}, expected {expected_sorted}")


if __name__ == "__main__":
    main()