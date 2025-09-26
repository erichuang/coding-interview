from typing import List


class Solution:
    def largestRectangleArea(self, heights: List[int]) -> int:
        """
        Stack-based solution for finding largest rectangle in histogram.

        Time Complexity: O(n)
        Space Complexity: O(n)
        """
        stack = []  # Stack to store indices
        max_area = 0

        for i in range(len(heights)):
            # While stack is not empty and current height is smaller than stack top
            while stack and heights[i] < heights[stack[-1]]:
                # Pop the top and calculate area with popped height
                height = heights[stack.pop()]
                # Width is current index minus the index after the new top of stack
                width = i if not stack else i - stack[-1] - 1
                max_area = max(max_area, height * width)

            stack.append(i)

        # Process remaining bars in stack
        while stack:
            height = heights[stack.pop()]
            width = len(heights) if not stack else len(heights) - stack[-1] - 1
            max_area = max(max_area, height * width)

        return max_area

    def largestRectangleAreaBruteForce(self, heights: List[int]) -> int:
        """
        Brute force solution - for each bar, find maximum width with that height.

        Time Complexity: O(n²)
        Space Complexity: O(1)
        """
        max_area = 0
        n = len(heights)

        for i in range(n):
            # Find the leftmost and rightmost positions where height >= heights[i]
            left = i
            right = i

            # Expand left
            while left > 0 and heights[left - 1] >= heights[i]:
                left -= 1

            # Expand right
            while right < n - 1 and heights[right + 1] >= heights[i]:
                right += 1

            # Calculate area with heights[i] as the minimum height
            width = right - left + 1
            area = heights[i] * width
            max_area = max(max_area, area)

        return max_area

    def largestRectangleAreaDivideConquer(self, heights: List[int]) -> int:
        """
        Divide and conquer solution.

        Time Complexity: O(n log n) average, O(n²) worst case
        Space Complexity: O(log n)
        """
        def divide_conquer(left: int, right: int) -> int:
            if left > right:
                return 0

            # Find the index of minimum height
            min_idx = left
            for i in range(left + 1, right + 1):
                if heights[i] < heights[min_idx]:
                    min_idx = i

            # Calculate area with minimum height spanning the entire range
            area_with_min = heights[min_idx] * (right - left + 1)

            # Recursively find max area in left and right subarrays
            left_area = divide_conquer(left, min_idx - 1)
            right_area = divide_conquer(min_idx + 1, right)

            return max(area_with_min, left_area, right_area)

        return divide_conquer(0, len(heights) - 1)


def test_largest_rectangle():
    """Test the largest rectangle solutions."""
    solution = Solution()

    # Test cases
    test_cases = [
        ([2, 1, 5, 6, 2, 3], 10),
        ([2, 4], 4),
        ([1, 1], 2),
        ([6, 2, 5, 4, 5, 1, 6], 12),
        ([1], 1),
        ([0], 0),
        ([2, 1, 2], 3),
        ([5, 4, 1, 2], 8),
    ]

    for i, (heights, expected) in enumerate(test_cases):
        # Test stack-based solution
        result1 = solution.largestRectangleArea(heights)
        # Test brute force solution
        result2 = solution.largestRectangleAreaBruteForce(heights)
        # Test divide and conquer solution
        result3 = solution.largestRectangleAreaDivideConquer(heights)

        print(f"Test {i+1}: heights = {heights}")
        print(f"  Expected: {expected}")
        print(f"  Stack solution: {result1}")
        print(f"  Brute force: {result2}")
        print(f"  Divide & conquer: {result3}")
        print(f"  All correct: {result1 == expected and result2 == expected and result3 == expected}")
        print()


def test_edge_cases():
    """Test edge cases for largest rectangle."""
    solution = Solution()

    # Empty-like cases
    assert solution.largestRectangleArea([0, 0, 0]) == 0

    # Single element
    assert solution.largestRectangleArea([5]) == 5

    # All same height
    assert solution.largestRectangleArea([3, 3, 3, 3]) == 12

    # Decreasing heights
    assert solution.largestRectangleArea([5, 4, 3, 2, 1]) == 9

    # Increasing heights
    assert solution.largestRectangleArea([1, 2, 3, 4, 5]) == 9

    print("All edge cases passed!")


if __name__ == "__main__":
    test_largest_rectangle()
    test_edge_cases()