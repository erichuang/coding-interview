# Number of Islands

## Problem Description

Given an `m x n` 2D binary grid `grid` which represents a map of `'1'`s (land) and `'0'`s (water), return the number of islands.

An **island** is surrounded by water and is formed by connecting adjacent lands horizontally or vertically. You may assume all four edges of the grid are all surrounded by water.

## Examples

### Example 1

```text
Input: grid = [
  ["1","1","1","1","0"],
  ["1","1","0","1","0"],
  ["1","1","0","0","0"],
  ["0","0","0","0","0"]
]
Output: 1
```

### Example 2

```text
Input: grid = [
  ["1","1","0","0","0"],
  ["1","1","0","0","0"],
  ["0","0","1","0","0"],
  ["0","0","0","1","1"]
]
Output: 3
```

## Constraints

- `m == grid.length`
- `n == grid[i].length`
- `1 <= m, n <= 300`
- `grid[i][j]` is `'0'` or `'1'`

## Approaches

### Approach 1: Depth-First Search (DFS)

- Use DFS to explore connected land cells
- Mark visited cells to avoid counting twice
- Time: O(m × n), Space: O(m × n) for recursion stack

### Approach 2: Breadth-First Search (BFS)

- Use BFS with queue to explore islands level by level
- More memory efficient than DFS for deep recursion
- Time: O(m × n), Space: O(min(m, n)) for queue

### Approach 3: Union-Find (Disjoint Set)

- Connect adjacent land cells using union-find
- Count number of distinct connected components
- Time: O(m × n × α(m × n)), Space: O(m × n)

### Approach 4: Iterative DFS with Stack

- Use explicit stack instead of recursion
- Avoids stack overflow for large grids
- Time: O(m × n), Space: O(m × n) for stack
