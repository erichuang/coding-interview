# Pacific Atlantic Water Flow

## Problem Statement

There is an `m x n` rectangular island that borders both the Pacific Ocean and Atlantic Ocean. The Pacific Ocean touches the island's left and top edges, and the Atlantic Ocean touches the island's right and bottom edges.

The island is partitioned into a grid of square cells. You are given an `m x n` integer matrix `heights` where `heights[r][c]` represents the height above sea level of the cell at coordinate `(r, c)`.

The island receives a lot of rain, and the rain water can flow to neighboring cells directly north, south, east, and west if the neighboring cell's height is less than or equal to the current cell's height. Water can flow from any cell adjacent to an ocean into that ocean.

Return a 2D list of grid coordinates `result` where `result[i] = [ri, ci]` denotes that rain water can flow from cell `(ri, ci)` to both the Pacific and Atlantic oceans.

## Constraints

- m == heights.length
- n == heights[r].length
- 1 ≤ m, n ≤ 200
- 0 ≤ heights[r][c] ≤ 10^5

## Examples

### Example 1

**Input:** heights = [[1,2,2,3,5],[3,2,3,4,4],[2,4,5,3,1],[6,7,1,4,5],[5,1,1,2,4]]

**Output:** [[0,4],[1,3],[1,4],[2,2],[3,0],[3,1],[4,0]]

**Explanation:** The following cells can flow to the Pacific and Atlantic oceans, as shown below:

```
Pacific Ocean ~   ~   ~   ~   ~
         ~ [1] [2] [2] [3] [5] *
         ~ [3] [2] [3] [4] [4] *
         ~ [2] [4] [5] [3] [1] *
         ~ [6] [7] [1] [4] [5] *
         ~ [5] [1] [1] [2] [4] *
           *   *   *   *   * Atlantic Ocean
```

### Example 2

**Input:** heights = [[1]]

**Output:** [[0,0]]

**Explanation:** The only cell in the grid can flow to both oceans.

## Solution Approach

The key insight is to work backwards from the oceans. Instead of checking if water can flow from each cell to both oceans, we determine which cells can be reached from each ocean.

**Algorithm:**

1. **Pacific Ocean:** Water can flow from Pacific if it starts from top/left borders and flows to cells with equal or greater height
2. **Atlantic Ocean:** Water can flow from Atlantic if it starts from bottom/right borders and flows to cells with equal or greater height
3. Use DFS from all border cells to mark reachable cells
4. Find intersection of cells reachable from both oceans

**Why this works:** If water can reach a cell from an ocean (flowing uphill), then water from that cell can flow back to that ocean (flowing downhill).

**Time Complexity:** O(m × n) - each cell visited at most twice
**Space Complexity:** O(m × n) for visited arrays and recursion stack
