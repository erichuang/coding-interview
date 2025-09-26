from typing import List


def search_matrix(matrix: List[List[int]], target: int) -> bool:
    """
    Search for a target value in a 2D matrix with sorted properties.

    Args:
        matrix: 2D matrix where each row is sorted and first element of each row
                is greater than last element of previous row
        target: Target value to search for

    Returns:
        True if target is found, False otherwise

    Time Complexity: O(log(m*n))
    Space Complexity: O(1)
    """
    if not matrix or not matrix[0]:
        return False

    m, n = len(matrix), len(matrix[0])
    left, right = 0, m * n - 1

    while left <= right:
        mid = (left + right) // 2

        # Convert 1D index to 2D coordinates
        row = mid // n
        col = mid % n
        mid_val = matrix[row][col]

        if mid_val == target:
            return True
        elif mid_val < target:
            left = mid + 1
        else:
            right = mid - 1

    return False


def main():
    """Test the search_matrix function with example cases."""
    test_cases = [
        ([[1, 3, 5, 7], [10, 11, 16, 20], [23, 30, 34, 60]], 3, True),
        ([[1, 3, 5, 7], [10, 11, 16, 20], [23, 30, 34, 60]], 13, False),
        ([[1]], 1, True),
        ([[1]], 0, False),
        ([[1, 3]], 1, True),
        ([[1, 3]], 3, True),
        ([[1, 3]], 2, False),
        ([[1], [3]], 3, True),
    ]

    for i, (matrix, target, expected) in enumerate(test_cases):
        result = search_matrix(matrix, target)
        status = "✓" if result == expected else "✗"
        print(f"Test {i + 1}: {status} search_matrix({matrix}, {target}) = {result}, expected {expected}")


if __name__ == "__main__":
    main()