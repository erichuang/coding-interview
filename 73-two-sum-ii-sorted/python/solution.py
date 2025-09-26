from typing import List


def two_sum(numbers: List[int], target: int) -> List[int]:
    """
    Find two numbers that add up to target using two pointers approach.

    Args:
        numbers: 1-indexed sorted array of integers
        target: Target sum

    Returns:
        1-indexed positions of the two numbers

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    left, right = 0, len(numbers) - 1

    while left < right:
        current_sum = numbers[left] + numbers[right]

        if current_sum == target:
            return [left + 1, right + 1]  # Convert to 1-indexed
        elif current_sum < target:
            left += 1
        else:
            right -= 1

    return [-1, -1]  # Should never reach here based on problem constraints


def two_sum_binary_search(numbers: List[int], target: int) -> List[int]:
    """
    Find two numbers that add up to target using binary search approach.

    Args:
        numbers: 1-indexed sorted array of integers
        target: Target sum

    Returns:
        1-indexed positions of the two numbers

    Time Complexity: O(n log n)
    Space Complexity: O(1)
    """
    def binary_search(arr: List[int], start: int, end: int, target: int) -> int:
        """Binary search for target in arr[start:end+1]."""
        while start <= end:
            mid = start + (end - start) // 2
            if arr[mid] == target:
                return mid
            elif arr[mid] < target:
                start = mid + 1
            else:
                end = mid - 1
        return -1

    for i in range(len(numbers) - 1):
        complement = target - numbers[i]
        # Search for complement in the rest of the array
        found_index = binary_search(numbers, i + 1, len(numbers) - 1, complement)

        if found_index != -1:
            return [i + 1, found_index + 1]  # Convert to 1-indexed

    return [-1, -1]  # Should never reach here


def two_sum_hash_map(numbers: List[int], target: int) -> List[int]:
    """
    Find two numbers that add up to target using hash map approach.

    Args:
        numbers: 1-indexed sorted array of integers
        target: Target sum

    Returns:
        1-indexed positions of the two numbers

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    num_to_index = {}

    for i, num in enumerate(numbers):
        complement = target - num

        if complement in num_to_index:
            return [num_to_index[complement] + 1, i + 1]  # Convert to 1-indexed

        num_to_index[num] = i

    return [-1, -1]  # Should never reach here


def main():
    """Test the two_sum functions with example cases."""
    test_cases = [
        ([2, 7, 11, 15], 9, [1, 2]),
        ([2, 3, 4], 6, [1, 3]),
        ([-1, 0], -1, [1, 2]),
        ([1, 2, 3, 4, 4, 9, 56, 90], 8, [4, 5]),
        ([5, 25, 75], 100, [2, 3]),
        ([-3, -1, 0, 2, 4, 6], 0, [2, 3]),
        ([1, 3, 4, 5, 7, 10, 11], 9, [3, 4]),
    ]

    for i, (numbers, target, expected) in enumerate(test_cases):
        result1 = two_sum(numbers.copy(), target)
        result2 = two_sum_binary_search(numbers.copy(), target)
        result3 = two_sum_hash_map(numbers.copy(), target)

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"
        status3 = "✓" if result3 == expected else "✗"

        print(f"Test {i + 1}: {status1} two_pointers({numbers}, {target}) = {result1}")
        print(f"         {status2} binary_search({numbers}, {target}) = {result2}")
        print(f"         {status3} hash_map({numbers}, {target}) = {result3}, expected {expected}")


if __name__ == "__main__":
    main()