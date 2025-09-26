from typing import List


def spiral_order(matrix: List[List[int]]) -> List[int]:
    """
    Return all elements of matrix in spiral order.

    Args:
        matrix: 2D matrix of integers

    Returns:
        List of matrix elements in spiral order

    Time Complexity: O(m × n)
    Space Complexity: O(1) excluding output array
    """
    if not matrix or not matrix[0]:
        return []

    result = []
    top, bottom = 0, len(matrix) - 1
    left, right = 0, len(matrix[0]) - 1

    while top <= bottom and left <= right:
        # Traverse right
        for j in range(left, right + 1):
            result.append(matrix[top][j])
        top += 1

        # Traverse down
        for i in range(top, bottom + 1):
            result.append(matrix[i][right])
        right -= 1

        # Traverse left (if we still have rows)
        if top <= bottom:
            for j in range(right, left - 1, -1):
                result.append(matrix[bottom][j])
            bottom -= 1

        # Traverse up (if we still have columns)
        if left <= right:
            for i in range(bottom, top - 1, -1):
                result.append(matrix[i][left])
            left += 1

    return result


def test_spiral_order():
    """Test cases for spiral_order function."""

    # Test case 1
    matrix1 = [[1, 2, 3], [4, 5, 6], [7, 8, 9]]
    expected1 = [1, 2, 3, 6, 9, 8, 7, 4, 5]
    assert spiral_order(matrix1) == expected1

    # Test case 2
    matrix2 = [[1, 2, 3, 4], [5, 6, 7, 8], [9, 10, 11, 12]]
    expected2 = [1, 2, 3, 4, 8, 12, 11, 10, 9, 5, 6, 7]
    assert spiral_order(matrix2) == expected2

    # Test case 3 - Single row
    matrix3 = [[1, 2, 3]]
    expected3 = [1, 2, 3]
    assert spiral_order(matrix3) == expected3

    # Test case 4 - Single column
    matrix4 = [[1], [2], [3]]
    expected4 = [1, 2, 3]
    assert spiral_order(matrix4) == expected4

    print("All test cases passed!")


if __name__ == "__main__":
    test_spiral_order()