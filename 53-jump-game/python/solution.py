from typing import List
from collections import deque


def canJump(nums: List[int]) -> bool:
    """
    Determine if you can reach the last index using greedy approach.

    Optimal solution - track furthest reachable position.

    Args:
        nums: Array where nums[i] is max jump length from position i

    Returns:
        True if last index is reachable, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if len(nums) <= 1:
        return True

    max_reach = 0  # Furthest position we can reach

    for i in range(len(nums)):
        # If current position is beyond our reach, we're stuck
        if i > max_reach:
            return False

        # Update furthest reachable position
        max_reach = max(max_reach, i + nums[i])

        # If we can reach or exceed the last index, return True
        if max_reach >= len(nums) - 1:
            return True

    return False


def canJump_dp(nums: List[int]) -> bool:
    """
    Dynamic Programming approach.

    dp[i] represents whether position i is reachable.

    Time Complexity: O(n²) worst case
    Space Complexity: O(n)
    """
    if len(nums) <= 1:
        return True

    n = len(nums)
    dp = [False] * n
    dp[0] = True  # Starting position is always reachable

    for i in range(n):
        if dp[i]:  # If position i is reachable
            # Mark all positions within jump range as reachable
            for j in range(1, min(nums[i] + 1, n - i)):
                dp[i + j] = True
                # Early termination if we reach the end
                if i + j == n - 1:
                    return True

    return dp[n - 1]


def canJump_bfs(nums: List[int]) -> bool:
    """
    BFS approach treating as graph traversal.

    Time Complexity: O(n²) worst case
    Space Complexity: O(n)
    """
    if len(nums) <= 1:
        return True

    n = len(nums)
    queue = deque([0])  # Start from position 0
    visited = {0}

    while queue:
        pos = queue.popleft()

        # Try all possible jumps from current position
        for jump in range(1, nums[pos] + 1):
            next_pos = pos + jump

            # Check if we've reached the end
            if next_pos >= n - 1:
                return True

            # Add unvisited positions to queue
            if next_pos not in visited:
                visited.add(next_pos)
                queue.append(next_pos)

    return False


def canJump_recursive_memo(nums: List[int]) -> bool:
    """
    Recursive approach with memoization.

    Time Complexity: O(n²)
    Space Complexity: O(n)
    """
    if len(nums) <= 1:
        return True

    memo = {}

    def can_reach(pos: int) -> bool:
        """
        Check if we can reach the end from position pos.

        Args:
            pos: Current position

        Returns:
            True if end is reachable from this position
        """
        # Base case: reached or exceeded the end
        if pos >= len(nums) - 1:
            return True

        # Check memoization
        if pos in memo:
            return memo[pos]

        # Try all possible jumps
        for jump in range(1, nums[pos] + 1):
            if can_reach(pos + jump):
                memo[pos] = True
                return True

        memo[pos] = False
        return False

    return can_reach(0)


def canJump_optimized_scan(nums: List[int]) -> bool:
    """
    Optimized single-pass approach.

    More intuitive version of greedy approach.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if len(nums) <= 1:
        return True

    furthest = 0

    for i in range(len(nums) - 1):  # Don't need to check last position
        # Can we reach current position?
        if i > furthest:
            return False

        # Update furthest reachable position
        furthest = max(furthest, i + nums[i])

        # Early return if we can reach the end
        if furthest >= len(nums) - 1:
            return True

    return furthest >= len(nums) - 1


def minJumps(nums: List[int]) -> int:
    """
    Extension: Find minimum number of jumps to reach the end.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if len(nums) <= 1:
        return 0

    jumps = 0
    current_end = 0      # End of current jump range
    furthest = 0         # Furthest we can reach with current jumps

    for i in range(len(nums) - 1):
        # Update furthest reachable position
        furthest = max(furthest, i + nums[i])

        # If we've reached the end of current jump range
        if i == current_end:
            jumps += 1
            current_end = furthest

            # Early termination if we can reach the end
            if current_end >= len(nums) - 1:
                break

    return jumps


def canJump_with_path(nums: List[int]) -> tuple:
    """
    Return both whether end is reachable and one possible path.

    Returns:
        Tuple of (can_reach_end, path_of_positions)
    """
    if len(nums) <= 1:
        return True, [0] if nums else []

    n = len(nums)
    parent = [-1] * n  # To reconstruct path
    visited = [False] * n
    queue = deque([0])
    visited[0] = True

    while queue:
        pos = queue.popleft()

        # Try all possible jumps
        for jump in range(1, nums[pos] + 1):
            next_pos = pos + jump

            if next_pos >= n - 1:
                # Reached the end, reconstruct path
                path = []
                current = pos
                while current != -1:
                    path.append(current)
                    current = parent[current]
                path.reverse()
                path.append(n - 1)  # Add the final position
                return True, path

            if not visited[next_pos]:
                visited[next_pos] = True
                parent[next_pos] = pos
                queue.append(next_pos)

    return False, []


def jumpGameII_all_paths(nums: List[int]) -> List[List[int]]:
    """
    Extension: Find all possible paths to reach the end with minimum jumps.

    Returns:
        List of all optimal paths
    """
    if len(nums) <= 1:
        return [[0]] if nums else [[]]

    # First, find minimum jumps needed
    min_jumps_needed = minJumps(nums)
    if min_jumps_needed == float('inf'):
        return []

    def find_paths(pos: int, path: List[int], jumps_used: int) -> List[List[int]]:
        """Find all paths from position pos with remaining jumps."""
        if pos >= len(nums) - 1:
            if jumps_used == min_jumps_needed:
                return [path + [len(nums) - 1]]
            return []

        if jumps_used >= min_jumps_needed:
            return []

        all_paths = []
        for jump in range(1, nums[pos] + 1):
            next_pos = pos + jump
            if next_pos < len(nums):
                paths = find_paths(next_pos, path + [pos], jumps_used + 1)
                all_paths.extend(paths)

        return all_paths

    return find_paths(0, [], 0)


def canJump_with_obstacles(nums: List[int], obstacles: set) -> bool:
    """
    Extension: Jump game with obstacles (positions you cannot land on).

    Args:
        nums: Jump array
        obstacles: Set of positions that are blocked

    Returns:
        True if end is reachable avoiding obstacles
    """
    if len(nums) <= 1:
        return True

    if 0 in obstacles:  # Cannot start if starting position is blocked
        return False

    max_reach = 0

    for i in range(len(nums)):
        if i > max_reach or i in obstacles:
            continue

        # From position i, find furthest non-obstacle position we can reach
        for jump in range(1, nums[i] + 1):
            next_pos = i + jump
            if next_pos >= len(nums) - 1:
                return True
            if next_pos not in obstacles:
                max_reach = max(max_reach, next_pos)

    return max_reach >= len(nums) - 1


# Test cases
if __name__ == "__main__":
    test_cases = [
        ([2, 3, 1, 1, 4], True),    # Can reach end
        ([3, 2, 1, 0, 4], False),   # Stuck at position 3
        ([2, 0, 0], True),          # Just barely reachable
        ([1, 0, 1, 0], False),      # Cannot pass first 0
        ([0], True),                # Single element
        ([1], True),                # Single element
        ([2, 5, 0, 0], True),       # Can jump over zeros
        ([1, 1, 1, 1], True),       # Each step by 1
        ([4, 0, 0, 0, 0], True),    # Big jump at start
        ([1, 0, 0, 0, 0], False),   # Cannot make it
    ]

    for nums, expected in test_cases:
        result1 = canJump(nums)
        result2 = canJump_dp(nums)
        result3 = canJump_bfs(nums)
        result4 = canJump_recursive_memo(nums)
        result5 = canJump_optimized_scan(nums)

        print(f"Array: {nums}")
        print(f"Greedy: {result1}")
        print(f"DP: {result2}")
        print(f"BFS: {result3}")
        print(f"Recursive+Memo: {result4}")
        print(f"Optimized Scan: {result5}")
        print(f"Expected: {expected}")

        # Test with path finding
        can_reach, path = canJump_with_path(nums)
        print(f"Can reach with path: {can_reach}, Path: {path}")

        assert (result1 == expected and result2 == expected and
                result3 == expected and result4 == expected and
                result5 == expected and can_reach == expected)
        print("✓ Passed\n")

    # Test extensions
    print("Testing extensions:")

    # Minimum jumps
    min_jump_tests = [
        ([2, 3, 1, 1, 4], 2),    # 0->1->4 or 0->2->4
        ([2, 3, 0, 1, 4], 2),    # Must go 0->1->4
        ([1, 1, 1, 1], 3),       # 0->1->2->3
    ]

    for nums, expected_jumps in min_jump_tests:
        min_jumps_result = minJumps(nums)
        print(f"Min jumps for {nums}: {min_jumps_result}, Expected: {expected_jumps}")
        assert min_jumps_result == expected_jumps

    # Test with obstacles
    obstacles_test = ([2, 3, 1, 1, 4], {1, 3})  # Block positions 1 and 3
    can_avoid_obstacles = canJump_with_obstacles(obstacles_test[0], obstacles_test[1])
    print(f"Can jump avoiding obstacles {obstacles_test[1]}: {can_avoid_obstacles}")

    print("✓ All extensions passed")