from typing import List


def search(nums: List[int], target: int) -> int:
    """
    Binary search in sorted array.
    
    Time Complexity: O(log n)
    Space Complexity: O(1)
    """
    left, right = 0, len(nums) - 1
    
    while left <= right:
        mid = left + (right - left) // 2
        
        if nums[mid] == target:
            return mid
        elif nums[mid] < target:
            left = mid + 1
        else:
            right = mid - 1
    
    return -1


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([-1, 0, 3, 5, 9, 12], 9, 4),
        ([-1, 0, 3, 5, 9, 12], 2, -1),
        ([5], 5, 0),
        ([1, 3, 5], 2, -1),
    ]
    
    for nums, target, expected in test_cases:
        result = search(nums, target)
        print(f"search({nums}, {target}) = {result}, expected = {expected}")
        assert result == expected
        print("✓ Passed")