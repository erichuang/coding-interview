# Graph Valid Tree

## Problem Statement

You have a graph of `n` nodes labeled from `0` to `n - 1`. You are given an integer `n` and a list of `edges` where `edges[i] = [ai, bi]` indicates that there is an undirected edge between nodes `ai` and `bi` in the graph.

Return `true` if the edges of the given graph make up a valid tree and `false` otherwise.

## Constraints

- 1 ≤ n ≤ 2000
- 0 ≤ edges.length ≤ 5000
- edges[i].length == 2
- 0 ≤ ai, bi < n
- ai ≠ bi
- There are no self-loops or repeated edges.

## Examples

### Example 1

**Input:** n = 5, edges = [[0,1],[0,2],[0,3],[1,4]]

**Output:** true

### Example 2

**Input:** n = 5, edges = [[0,1],[1,2],[2,3],[1,3],[1,4]]

**Output:** false

### Example 3

**Input:** n = 1, edges = []

**Output:** true

### Example 4

**Input:** n = 2, edges = [[0,1],[0,1]]

**Output:** false

**Note:** This case is invalid due to constraint "no repeated edges", but shows the concept.

## Solution Approach

A valid tree must satisfy two conditions:
1. **Connected:** All nodes must be reachable from any other node
2. **Acyclic:** There must be no cycles in the graph

For a tree with `n` nodes:
- Must have exactly `n-1` edges (necessary but not sufficient)
- Must be connected (can verify using DFS/BFS or Union-Find)

**Three approaches:**

### Approach 1: DFS + Cycle Detection
- Build adjacency list and use DFS to detect cycles
- Check if all nodes are visited (connectivity)

### Approach 2: Union-Find
- Use Union-Find data structure to detect cycles during edge addition
- Check if final component count equals 1

### Approach 3: Edge Count + Connectivity
- Check if edges count equals n-1
- Use DFS/BFS to verify connectivity

**Time Complexity:** O(n + edges) for all approaches
**Space Complexity:** O(n + edges) for adjacency list or O(n) for Union-Find
