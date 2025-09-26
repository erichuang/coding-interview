from typing import List


def max_subarray(nums: List[int]) -> int:
    """
    Find the maximum sum of any contiguous subarray using Kadane's algorithm.

    Args:
        nums: List of integers

    Returns:
        Maximum sum of contiguous subarray

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    max_sum = current_sum = nums[0]

    for i in range(1, len(nums)):
        # Either start new subarray or extend existing one
        current_sum = max(nums[i], current_sum + nums[i])
        # Update global maximum
        max_sum = max(max_sum, current_sum)

    return max_sum


def max_subarray_with_indices(nums: List[int]) -> tuple[int, int, int]:
    """
    Find maximum subarray sum and return sum along with start and end indices.

    Returns:
        Tuple of (max_sum, start_index, end_index)
    """
    max_sum = current_sum = nums[0]
    start = end = 0
    temp_start = 0

    for i in range(1, len(nums)):
        if nums[i] > current_sum + nums[i]:
            # Start new subarray
            current_sum = nums[i]
            temp_start = i
        else:
            # Extend existing subarray
            current_sum = current_sum + nums[i]

        if current_sum > max_sum:
            max_sum = current_sum
            start = temp_start
            end = i

    return max_sum, start, end


def max_subarray_divide_conquer(nums: List[int]) -> int:
    """
    Divide and conquer approach for finding maximum subarray.

    Time Complexity: O(n log n)
    Space Complexity: O(log n) - recursion stack
    """
    def max_crossing_sum(arr: List[int], left: int, mid: int, right: int) -> int:
        # Find maximum sum for left part ending at mid
        left_sum = float('-inf')
        current_sum = 0
        for i in range(mid, left - 1, -1):
            current_sum += arr[i]
            left_sum = max(left_sum, current_sum)
        
        # Find maximum sum for right part starting from mid+1
        right_sum = float('-inf')
        current_sum = 0
        for i in range(mid + 1, right + 1):
            current_sum += arr[i]
            right_sum = max(right_sum, current_sum)
        
        return int(left_sum + right_sum)
    
    def max_subarray_rec(arr: List[int], left: int, right: int) -> int:
        if left == right:
            return arr[left]

        mid = (left + right) // 2

        # Maximum sum in left half
        left_max = max_subarray_rec(arr, left, mid)

        # Maximum sum in right half
        right_max = max_subarray_rec(arr, mid + 1, right)

        # Maximum sum crossing the middle
        cross_max = max_crossing_sum(arr, left, mid, right)

        return max(left_max, right_max, cross_max)

    return max_subarray_rec(nums, 0, len(nums) - 1)


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([-2, 1, -3, 4, -1, 2, 1, -5, 4], 6),
        ([1], 1),
        ([5, 4, -1, 7, 8], 23),
        ([-1, -2, -3, -4], -1),
        ([1, 2, 3, 4, 5], 15),
        ([-5, -2, -8, -1], -1),
    ]

    for nums, expected in test_cases:
        result1 = max_subarray(nums)
        result2 = max_subarray_divide_conquer(nums)
        sum_val, start, end = max_subarray_with_indices(nums)

        print(f"Input: {nums}")
        print(f"Kadane's Algorithm: {result1}")
        print(f"Divide & Conquer: {result2}")
        print(f"With indices: sum={sum_val}, subarray={nums[start:end+1]}")
        print(f"Expected: {expected}")

        assert result1 == expected, f"Kadane's failed: expected {expected}, got {result1}"
        assert result2 == expected, f"D&C failed: expected {expected}, got {result2}"
        assert sum_val == expected, f"With indices failed: expected {expected}, got {sum_val}"
        print("✅ All approaches passed\n")