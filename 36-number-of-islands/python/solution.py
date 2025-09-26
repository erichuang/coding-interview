"""
Number of Islands - LeetCode Problem

Given an m x n 2D binary grid which represents a map of '1's (land) and '0's (water),
return the number of islands.

An island is surrounded by water and is formed by connecting adjacent lands horizontally
or vertically. You may assume all four edges of the grid are all surrounded by water.

Time Complexities:
- DFS/BFS/Iterative DFS: O(m × n) where m, n are grid dimensions
- Union-Find: O(m × n × α(m × n)) where α is inverse Ackermann function

Space Complexities:
- DFS: O(m × n) for recursion stack in worst case
- BFS: O(min(m, n)) for queue
- Union-Find: O(m × n) for parent and rank arrays
- Iterative DFS: O(m × n) for explicit stack
"""

from typing import List
from collections import deque


class Solution:
    def numIslands(self, grid: List[List[str]]) -> int:
        """
        Approach 1: Depth-First Search (DFS)

        Use DFS to explore and mark all connected land cells.
        Each DFS call explores one complete island.

        Time: O(m × n), Space: O(m × n)
        """
        if not grid or not grid[0]:
            return 0

        m, n = len(grid), len(grid[0])
        count = 0

        def dfs(i: int, j: int) -> None:
            # Base case: out of bounds or water/visited
            if i < 0 or i >= m or j < 0 or j >= n or grid[i][j] != '1':
                return

            # Mark as visited by changing to '0'
            grid[i][j] = '0'

            # Explore all 4 directions
            dfs(i + 1, j)  # down
            dfs(i - 1, j)  # up
            dfs(i, j + 1)  # right
            dfs(i, j - 1)  # left

        # Iterate through each cell
        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1':
                    count += 1
                    dfs(i, j)  # Explore the entire island

        return count

    def numIslandsBFS(self, grid: List[List[str]]) -> int:
        """
        Approach 2: Breadth-First Search (BFS)

        Use BFS with queue to explore islands level by level.
        More memory efficient for deep recursions.

        Time: O(m × n), Space: O(min(m, n))
        """
        if not grid or not grid[0]:
            return 0

        m, n = len(grid), len(grid[0])
        count = 0
        directions = [(0, 1), (1, 0), (0, -1), (-1, 0)]

        def bfs(start_i: int, start_j: int) -> None:
            queue = deque([(start_i, start_j)])
            grid[start_i][start_j] = '0'  # Mark as visited

            while queue:
                i, j = queue.popleft()

                # Explore all 4 directions
                for di, dj in directions:
                    ni, nj = i + di, j + dj

                    if (0 <= ni < m and 0 <= nj < n and
                        grid[ni][nj] == '1'):
                        grid[ni][nj] = '0'  # Mark as visited
                        queue.append((ni, nj))

        # Iterate through each cell
        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1':
                    count += 1
                    bfs(i, j)  # Explore the entire island

        return count

    def numIslandsIterativeDFS(self, grid: List[List[str]]) -> int:
        """
        Approach 3: Iterative DFS with Stack

        Use explicit stack instead of recursion to avoid stack overflow.

        Time: O(m × n), Space: O(m × n)
        """
        if not grid or not grid[0]:
            return 0

        m, n = len(grid), len(grid[0])
        count = 0
        directions = [(0, 1), (1, 0), (0, -1), (-1, 0)]

        def iterative_dfs(start_i: int, start_j: int) -> None:
            stack = [(start_i, start_j)]

            while stack:
                i, j = stack.pop()

                # Check bounds and if it's land
                if (i < 0 or i >= m or j < 0 or j >= n or
                    grid[i][j] != '1'):
                    continue

                # Mark as visited
                grid[i][j] = '0'

                # Add all 4 directions to stack
                for di, dj in directions:
                    stack.append((i + di, j + dj))

        # Iterate through each cell
        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1':
                    count += 1
                    iterative_dfs(i, j)

        return count

    def numIslandsUnionFind(self, grid: List[List[str]]) -> int:
        """
        Approach 4: Union-Find (Disjoint Set)

        Connect adjacent land cells and count connected components.

        Time: O(m × n × α(m × n)), Space: O(m × n)
        """
        if not grid or not grid[0]:
            return 0

        m, n = len(grid), len(grid[0])

        class UnionFind:
            def __init__(self, size):
                self.parent = list(range(size))
                self.rank = [0] * size
                self.count = 0

            def find(self, x):
                if self.parent[x] != x:
                    self.parent[x] = self.find(self.parent[x])  # Path compression
                return self.parent[x]

            def union(self, x, y):
                px, py = self.find(x), self.find(y)
                if px == py:
                    return

                # Union by rank
                if self.rank[px] < self.rank[py]:
                    px, py = py, px
                self.parent[py] = px
                if self.rank[px] == self.rank[py]:
                    self.rank[px] += 1

                self.count -= 1

            def add(self):
                self.count += 1

        uf = UnionFind(m * n)
        directions = [(0, 1), (1, 0)]  # Only right and down to avoid duplicates

        # First pass: add all land cells and count them
        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1':
                    uf.add()

        # Second pass: union adjacent land cells
        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1':
                    current = i * n + j

                    for di, dj in directions:
                        ni, nj = i + di, j + dj

                        if (0 <= ni < m and 0 <= nj < n and
                            grid[ni][nj] == '1'):
                            neighbor = ni * n + nj
                            uf.union(current, neighbor)

        return uf.count

    def numIslandsPreserveGrid(self, grid: List[List[str]]) -> int:
        """
        Approach 5: DFS without modifying original grid

        Use a separate visited set to track explored cells.
        Preserves the original grid.

        Time: O(m × n), Space: O(m × n)
        """
        if not grid or not grid[0]:
            return 0

        m, n = len(grid), len(grid[0])
        visited = set()
        count = 0

        def dfs(i: int, j: int) -> None:
            if (i < 0 or i >= m or j < 0 or j >= n or
                (i, j) in visited or grid[i][j] != '1'):
                return

            visited.add((i, j))

            # Explore all 4 directions
            dfs(i + 1, j)
            dfs(i - 1, j)
            dfs(i, j + 1)
            dfs(i, j - 1)

        for i in range(m):
            for j in range(n):
                if grid[i][j] == '1' and (i, j) not in visited:
                    count += 1
                    dfs(i, j)

        return count


def test_num_islands():
    """Test function with various test cases."""
    solution = Solution()

    # Test case 1: Single large island
    grid1 = [
        ["1","1","1","1","0"],
        ["1","1","0","1","0"],
        ["1","1","0","0","0"],
        ["0","0","0","0","0"]
    ]
    expected1 = 1

    # Test case 2: Multiple islands
    grid2 = [
        ["1","1","0","0","0"],
        ["1","1","0","0","0"],
        ["0","0","1","0","0"],
        ["0","0","0","1","1"]
    ]
    expected2 = 3

    # Test case 3: No islands (all water)
    grid3 = [
        ["0","0","0"],
        ["0","0","0"]
    ]
    expected3 = 0

    # Test case 4: Single cell island
    grid4 = [["1"]]
    expected4 = 1

    # Test case 5: All land
    grid5 = [
        ["1","1"],
        ["1","1"]
    ]
    expected5 = 1

    # Test case 6: Diagonal islands (should not connect)
    grid6 = [
        ["1","0","1"],
        ["0","1","0"],
        ["1","0","1"]
    ]
    expected6 = 5

    # Test case 7: Complex pattern
    grid7 = [
        ["1","1","1"],
        ["0","1","0"],
        ["1","1","1"]
    ]
    expected7 = 1

    test_cases = [
        (grid1, expected1, "Single large island"),
        (grid2, expected2, "Multiple islands"),
        (grid3, expected3, "No islands"),
        (grid4, expected4, "Single cell"),
        (grid5, expected5, "All land"),
        (grid6, expected6, "Diagonal pattern"),
        (grid7, expected7, "Complex connected island"),
    ]

    methods = [
        ("DFS (Modifying)", lambda g: solution.numIslands([row[:] for row in g])),
        ("BFS", lambda g: solution.numIslandsBFS([row[:] for row in g])),
        ("Iterative DFS", lambda g: solution.numIslandsIterativeDFS([row[:] for row in g])),
        ("Union Find", lambda g: solution.numIslandsUnionFind([row[:] for row in g])),
        ("DFS (Preserving)", lambda g: solution.numIslandsPreserveGrid(g)),
    ]

    for i, (grid, expected, description) in enumerate(test_cases, 1):
        print(f"\nTest case {i}: {description}")
        print(f"Grid:")
        for row in grid:
            print(f"  {row}")
        print(f"Expected: {expected}")

        for method_name, method_func in methods:
            result = method_func(grid)
            status = "PASSED" if result == expected else "FAILED"
            print(f"  {method_name}: {result} [{status}]")

    # Performance test with larger grid
    print("\nPerformance test with larger grid (20x20):")

    # Create checkerboard pattern
    large_grid = []
    for i in range(20):
        row = []
        for j in range(20):
            # Create pattern with several islands
            if (i + j) % 4 == 0 or (i + j) % 4 == 1:
                row.append("1")
            else:
                row.append("0")
        large_grid.append(row)

    print("Testing with 20x20 checkerboard-like pattern:")
    for method_name, method_func in methods[:3]:  # Test first 3 for performance
        result = method_func(large_grid)
        print(f"  {method_name}: {result} islands found")

    # Edge case: Very large single island
    print("\nEdge case: Large single connected island (10x10):")
    single_island = [["1"] * 10 for _ in range(10)]

    for method_name, method_func in methods:
        result = method_func(single_island)
        expected_single = 1
        status = "PASSED" if result == expected_single else "FAILED"
        print(f"  {method_name}: {result} [{status}]")

    print("\nAll number of islands tests completed!")


if __name__ == "__main__":
    test_num_islands()