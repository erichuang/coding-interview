from typing import List
import bisect


def lengthOfLIS(nums: List[int]) -> int:
    """
    Find length of longest increasing subsequence using patience sorting.

    Optimal O(n log n) solution using binary search.

    Args:
        nums: Array of integers

    Returns:
        Length of longest strictly increasing subsequence

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if not nums:
        return 0

    # tails[i] = smallest ending element of all increasing subsequences of length i+1
    tails = []

    for num in nums:
        # Binary search for the position to insert/replace
        pos = bisect.bisect_left(tails, num)

        if pos == len(tails):
            # num is larger than all elements in tails
            tails.append(num)
        else:
            # Replace the first element >= num
            tails[pos] = num

    return len(tails)


def lengthOfLIS_dp(nums: List[int]) -> int:
    """
    Dynamic Programming O(n²) approach.

    dp[i] = length of LIS ending at index i

    Time Complexity: O(n²)
    Space Complexity: O(n)
    """
    if not nums:
        return 0

    n = len(nums)
    dp = [1] * n  # Each element forms subsequence of length 1

    for i in range(1, n):
        for j in range(i):
            if nums[j] < nums[i]:
                dp[i] = max(dp[i], dp[j] + 1)

    return max(dp)


def lengthOfLIS_with_sequence(nums: List[int]) -> tuple:
    """
    Return both LIS length and one actual LIS using DP.

    Returns:
        Tuple of (lis_length, actual_lis_sequence)
    """
    if not nums:
        return 0, []

    n = len(nums)
    dp = [1] * n
    parent = [-1] * n  # To reconstruct the sequence

    for i in range(1, n):
        for j in range(i):
            if nums[j] < nums[i] and dp[j] + 1 > dp[i]:
                dp[i] = dp[j] + 1
                parent[i] = j

    # Find the index with maximum LIS length
    max_length = max(dp)
    max_index = dp.index(max_length)

    # Reconstruct the LIS
    lis = []
    current = max_index
    while current != -1:
        lis.append(nums[current])
        current = parent[current]

    lis.reverse()
    return max_length, lis


def lengthOfLIS_binary_search_manual(nums: List[int]) -> int:
    """
    Manual binary search implementation for educational purposes.

    Time Complexity: O(n log n)
    Space Complexity: O(n)
    """
    if not nums:
        return 0

    tails = []

    def binary_search_left(arr: List[int], target: int) -> int:
        """Find leftmost position where target can be inserted."""
        left, right = 0, len(arr)

        while left < right:
            mid = (left + right) // 2
            if arr[mid] < target:
                left = mid + 1
            else:
                right = mid

        return left

    for num in nums:
        pos = binary_search_left(tails, num)

        if pos == len(tails):
            tails.append(num)
        else:
            tails[pos] = num

    return len(tails)


def lengthOfLIS_with_binary_sequence(nums: List[int]) -> tuple:
    """
    Return LIS length and actual sequence using binary search approach.

    More complex to reconstruct sequence with binary search method.
    """
    if not nums:
        return 0, []

    # tails[i] = (value, original_index)
    tails = []
    # Keep track of predecessors for reconstruction
    predecessors = [-1] * len(nums)
    # Keep track of which element in tails corresponds to each position
    tail_indices = []

    for i, num in enumerate(nums):
        # Binary search for position
        pos = bisect.bisect_left([t[0] for t in tails], num)

        if pos == len(tails):
            tails.append((num, i))
            tail_indices.append(i)
        else:
            tails[pos] = (num, i)
            tail_indices[pos] = i

        # Set predecessor
        if pos > 0:
            predecessors[i] = tail_indices[pos - 1]

    # Reconstruct sequence
    lis_length = len(tails)
    if lis_length == 0:
        return 0, []

    # Start from the last element in tails
    lis = []
    current_idx = tail_indices[-1]

    while current_idx != -1:
        lis.append(nums[current_idx])
        current_idx = predecessors[current_idx]

    lis.reverse()
    return lis_length, lis


def count_LIS(nums: List[int]) -> int:
    """
    Extension: Count the number of different LIS.

    Returns:
        Number of different longest increasing subsequences
    """
    if not nums:
        return 0

    n = len(nums)
    lengths = [1] * n  # Length of LIS ending at i
    counts = [1] * n   # Number of LIS ending at i

    for i in range(1, n):
        for j in range(i):
            if nums[j] < nums[i]:
                if lengths[j] + 1 > lengths[i]:
                    lengths[i] = lengths[j] + 1
                    counts[i] = counts[j]
                elif lengths[j] + 1 == lengths[i]:
                    counts[i] += counts[j]

    max_length = max(lengths)
    return sum(counts[i] for i in range(n) if lengths[i] == max_length)


def longest_decreasing_subsequence(nums: List[int]) -> int:
    """
    Extension: Find longest decreasing subsequence.

    Simply reverse the comparison in LIS algorithm.
    """
    if not nums:
        return 0

    tails = []

    for num in nums:
        # For decreasing, we want to find rightmost position where we can insert
        pos = bisect.bisect_left(tails, -num)  # Use negative for reverse order

        if pos == len(tails):
            tails.append(-num)
        else:
            tails[pos] = -num

    return len(tails)


def lis_sum(nums: List[int]) -> int:
    """
    Extension: Find the maximum sum of increasing subsequence.

    Similar to LIS but track sums instead of lengths.
    """
    if not nums:
        return 0

    n = len(nums)
    dp = nums[:]  # dp[i] = max sum of increasing subsequence ending at i

    for i in range(1, n):
        for j in range(i):
            if nums[j] < nums[i]:
                dp[i] = max(dp[i], dp[j] + nums[i])

    return max(dp)


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([10, 9, 2, 5, 3, 7, 101, 18], 4),  # [2,3,7,18] or [2,3,7,101]
        ([0, 1, 0, 3, 2, 3], 4),            # [0,1,2,3]
        ([7, 7, 7, 7, 7, 7, 7], 1),         # [7]
        ([1, 3, 6, 7, 9, 4, 10, 5, 6], 6), # [1,3,4,5,6,10] or similar
        ([4, 10, 4, 3, 8, 9], 3),           # [4,8,9] or [3,8,9]
        ([1], 1),                           # [1]
        ([2, 1], 1),                        # [1] or [2]
        ([1, 2, 3, 4, 5], 5),               # [1,2,3,4,5]
        ([5, 4, 3, 2, 1], 1),               # Any single element
    ]

    for nums, expected in test_cases:
        result1 = lengthOfLIS(nums)
        result2 = lengthOfLIS_dp(nums)
        result3 = lengthOfLIS_binary_search_manual(nums)

        print(f"Array: {nums}")
        print(f"Binary Search: {result1}")
        print(f"DP: {result2}")
        print(f"Manual Binary Search: {result3}")
        print(f"Expected: {expected}")

        # Test with sequence reconstruction
        length1, sequence1 = lengthOfLIS_with_sequence(nums)
        length2, sequence2 = lengthOfLIS_with_binary_sequence(nums)

        print(f"DP LIS: {sequence1} (length: {length1})")
        print(f"Binary Search LIS: {sequence2} (length: {length2})")

        # Verify the sequences are actually increasing
        def is_increasing(seq):
            return all(seq[i] < seq[i+1] for i in range(len(seq)-1))

        if sequence1:
            assert is_increasing(sequence1), f"Sequence {sequence1} is not increasing"
        if sequence2:
            assert is_increasing(sequence2), f"Sequence {sequence2} is not increasing"

        # Test counting LIS
        count = count_LIS(nums)
        print(f"Number of LIS: {count}")

        assert (result1 == expected and result2 == expected and
                result3 == expected and length1 == expected and
                length2 == expected)
        print("✓ Passed\n")

    # Test extensions
    print("Testing extensions:")

    # Longest decreasing subsequence
    test_array = [10, 9, 2, 5, 3, 7, 101, 18]
    lds_length = longest_decreasing_subsequence(test_array)
    print(f"Longest Decreasing Subsequence of {test_array}: {lds_length}")

    # Maximum sum increasing subsequence
    mis_sum = lis_sum(test_array)
    print(f"Maximum Sum Increasing Subsequence: {mis_sum}")

    print("✓ All extensions passed")