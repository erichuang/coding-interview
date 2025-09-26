from typing import List


def pacific_atlantic(heights: List[List[int]]) -> List[List[int]]:
    """
    Find cells where rainwater can flow to both Pacific and Atlantic oceans.

    Uses DFS from ocean borders to find all reachable cells, then finds intersection.

    Args:
        heights: 2D matrix representing height above sea level

    Returns:
        List of coordinates [row, col] that can reach both oceans

    Time Complexity: O(m × n) where m, n are matrix dimensions
    Space Complexity: O(m × n) for visited arrays and recursion stack
    """
    if not heights or not heights[0]:
        return []

    rows, cols = len(heights), len(heights[0])

    # Visited sets for each ocean
    pacific_visited = set()
    atlantic_visited = set()

    def dfs(r: int, c: int, visited: set, prev_height: int) -> None:
        """
        DFS to mark all cells reachable from an ocean.

        Args:
            r, c: Current position
            visited: Set to track visited cells for current ocean
            prev_height: Height of previous cell (water flows uphill from ocean)
        """
        # Check bounds and conditions
        if (r < 0 or r >= rows or c < 0 or c >= cols or
            (r, c) in visited or heights[r][c] < prev_height):
            return

        # Mark as visited for this ocean
        visited.add((r, c))

        # Explore all 4 directions
        current_height = heights[r][c]
        dfs(r + 1, c, visited, current_height)
        dfs(r - 1, c, visited, current_height)
        dfs(r, c + 1, visited, current_height)
        dfs(r, c - 1, visited, current_height)

    # DFS from Pacific Ocean (top and left borders)
    for c in range(cols):
        dfs(0, c, pacific_visited, 0)  # Top border
    for r in range(rows):
        dfs(r, 0, pacific_visited, 0)  # Left border

    # DFS from Atlantic Ocean (bottom and right borders)
    for c in range(cols):
        dfs(rows - 1, c, atlantic_visited, 0)  # Bottom border
    for r in range(rows):
        dfs(r, cols - 1, atlantic_visited, 0)  # Right border

    # Find intersection - cells reachable from both oceans
    result = []
    for r in range(rows):
        for c in range(cols):
            if (r, c) in pacific_visited and (r, c) in atlantic_visited:
                result.append([r, c])

    return result


def pacific_atlantic_optimized(heights: List[List[int]]) -> List[List[int]]:
    """
    Optimized version using boolean arrays instead of sets.

    Time Complexity: O(m × n)
    Space Complexity: O(m × n)
    """
    if not heights or not heights[0]:
        return []

    rows, cols = len(heights), len(heights[0])

    # Boolean arrays for tracking reachability
    pacific = [[False] * cols for _ in range(rows)]
    atlantic = [[False] * cols for _ in range(rows)]

    def dfs(r: int, c: int, ocean: List[List[bool]], prev_height: int) -> None:
        """DFS with boolean array tracking."""
        if (r < 0 or r >= rows or c < 0 or c >= cols or
            ocean[r][c] or heights[r][c] < prev_height):
            return

        ocean[r][c] = True
        current_height = heights[r][c]

        # Explore neighbors
        for dr, dc in [(0, 1), (0, -1), (1, 0), (-1, 0)]:
            dfs(r + dr, c + dc, ocean, current_height)

    # Start DFS from borders
    for i in range(rows):
        dfs(i, 0, pacific, 0)              # Left border -> Pacific
        dfs(i, cols - 1, atlantic, 0)      # Right border -> Atlantic

    for j in range(cols):
        dfs(0, j, pacific, 0)              # Top border -> Pacific
        dfs(rows - 1, j, atlantic, 0)      # Bottom border -> Atlantic

    # Collect results
    result = []
    for r in range(rows):
        for c in range(cols):
            if pacific[r][c] and atlantic[r][c]:
                result.append([r, c])

    return result


# Test cases
if __name__ == "__main__":
    test_cases = [
        (
            [[1, 2, 2, 3, 5],
             [3, 2, 3, 4, 4],
             [2, 4, 5, 3, 1],
             [6, 7, 1, 4, 5],
             [5, 1, 1, 2, 4]],
            [[0, 4], [1, 3], [1, 4], [2, 2], [3, 0], [3, 1], [4, 0]]
        ),
        (
            [[1]],
            [[0, 0]]
        ),
        (
            [[2, 1],
             [1, 2]],
            [[0, 0], [0, 1], [1, 0], [1, 1]]
        )
    ]

    for heights, expected in test_cases:
        result1 = pacific_atlantic(heights)
        result2 = pacific_atlantic_optimized(heights)

        # Sort results for comparison
        result1.sort()
        result2.sort()
        expected.sort()

        print(f"Heights: {heights}")
        print(f"Set Result: {result1}")
        print(f"Array Result: {result2}")
        print(f"Expected: {expected}")

        assert result1 == expected and result2 == expected
        print("✓ Passed\n")