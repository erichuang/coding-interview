from typing import List


def rob(nums: List[int]) -> int:
    """
    Find maximum money that can be robbed without robbing adjacent houses.

    Space-optimized dynamic programming approach.

    Args:
        nums: Array representing money in each house

    Returns:
        Maximum money that can be robbed

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not nums:
        return 0
    if len(nums) == 1:
        return nums[0]

    # Only need to track previous two values
    prev2 = nums[0]              # Max money up to house i-2
    prev1 = max(nums[0], nums[1]) # Max money up to house i-1

    for i in range(2, len(nums)):
        current = max(prev1, nums[i] + prev2)
        prev2 = prev1
        prev1 = current

    return prev1


def rob_dp_array(nums: List[int]) -> int:
    """
    Dynamic programming approach using array.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not nums:
        return 0
    if len(nums) == 1:
        return nums[0]

    n = len(nums)
    dp = [0] * n

    # Base cases
    dp[0] = nums[0]
    dp[1] = max(nums[0], nums[1])

    # Fill dp array
    for i in range(2, n):
        dp[i] = max(dp[i-1], nums[i] + dp[i-2])

    return dp[n-1]


def rob_memoization(nums: List[int]) -> int:
    """
    Top-down recursive approach with memoization.

    Time Complexity: O(n)
    Space Complexity: O(n) for memoization and recursion stack
    """
    if not nums:
        return 0

    memo = {}

    def rob_from(index: int) -> int:
        """
        Calculate max money that can be robbed from house 'index' onwards.

        Args:
            index: Starting house index

        Returns:
            Maximum money from this index onwards
        """
        if index >= len(nums):
            return 0

        if index in memo:
            return memo[index]

        # Choice: rob current house or skip it
        rob_current = nums[index] + rob_from(index + 2)
        skip_current = rob_from(index + 1)

        memo[index] = max(rob_current, skip_current)
        return memo[index]

    return rob_from(0)


def rob_with_houses_robbed(nums: List[int]) -> tuple:
    """
    Return both maximum money and which houses were robbed.

    Returns:
        Tuple of (max_money, list_of_robbed_house_indices)
    """
    if not nums:
        return 0, []
    if len(nums) == 1:
        return nums[0], [0]

    n = len(nums)

    # dp[i] = (max_money, list_of_houses)
    dp = [(0, [])] * n

    # Base cases
    dp[0] = (nums[0], [0])
    if nums[0] > nums[1]:
        dp[1] = (nums[0], [0])
    else:
        dp[1] = (nums[1], [1])

    # Fill dp array
    for i in range(2, n):
        # Option 1: don't rob house i
        dont_rob = dp[i-1]

        # Option 2: rob house i
        rob_money = nums[i] + dp[i-2][0]
        rob_houses = dp[i-2][1] + [i]

        if rob_money > dont_rob[0]:
            dp[i] = (rob_money, rob_houses)
        else:
            dp[i] = dont_rob

    return dp[n-1]


def rob_circular(nums: List[int]) -> int:
    """
    Extension: House Robber II where houses are arranged in a circle.

    Since houses are in a circle, first and last house are adjacent.
    Solution: Run rob() twice - once excluding first house, once excluding last house.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not nums:
        return 0
    if len(nums) == 1:
        return nums[0]
    if len(nums) == 2:
        return max(nums)

    # Case 1: Rob houses 0 to n-2 (exclude last house)
    max1 = rob(nums[:-1])

    # Case 2: Rob houses 1 to n-1 (exclude first house)
    max2 = rob(nums[1:])

    return max(max1, max2)


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([1, 2, 3, 1], 4),
        ([2, 7, 9, 3, 1], 12),
        ([2, 1, 1, 2], 4),
        ([5], 5),
        ([2, 7, 9], 9),
        ([1, 3, 1, 3, 100], 103),
        ([2, 1, 1, 9, 9], 11),
        ([1, 2, 9, 9, 1], 11),
    ]

    for nums, expected in test_cases:
        result1 = rob(nums)
        result2 = rob_dp_array(nums)
        result3 = rob_memoization(nums)

        print(f"Houses: {nums}")
        print(f"Space-optimized: {result1}")
        print(f"DP Array: {result2}")
        print(f"Memoization: {result3}")
        print(f"Expected: {expected}")

        # Test with house tracking
        max_money, robbed_houses = rob_with_houses_robbed(nums)
        print(f"Max money: {max_money}, Houses robbed: {robbed_houses}")

        # Verify no adjacent houses were robbed
        if len(robbed_houses) > 1:
            for i in range(len(robbed_houses) - 1):
                assert robbed_houses[i+1] - robbed_houses[i] >= 2, "Adjacent houses robbed!"

        assert (result1 == expected and result2 == expected and
                result3 == expected and max_money == expected)
        print("✓ Passed\n")

    # Test circular house robber
    print("Testing Circular House Robber:")
    circular_test_cases = [
        ([2, 3, 2], 3),  # Can't rob first and last together
        ([1, 2, 3, 1], 4),  # Same as linear case
        ([1, 2, 3], 3),  # Rob middle house
    ]

    for nums, expected in circular_test_cases:
        result = rob_circular(nums)
        print(f"Circular houses: {nums}, Result: {result}, Expected: {expected}")
        assert result == expected
        print("✓ Passed")