# Shortest Path - Dijkstra's Algorithm

## Problem Statement

Given a weighted, directed graph represented as an adjacency list, and a source vertex `src`, find the shortest distances from the source to all other vertices in the graph using Dijkstra's algorithm.

The graph is represented as `graph[i]` containing a list of `[neighbor, weight]` pairs for vertex `i`.

Return an array `distances` where `distances[i]` is the shortest distance from `src` to vertex `i`. If a vertex is not reachable, return `float('inf')` for Python or `math.MaxInt` for Go.

## Constraints

- 1 ≤ n ≤ 1000 (number of vertices)
- 0 ≤ graph[i].length ≤ 1000
- 0 ≤ neighbor < n
- 1 ≤ weight ≤ 100
- 0 ≤ src < n
- All edge weights are non-negative

## Examples

### Example 1

**Input:** n = 4, graph = [[[1,4],[2,1]], [[3,1]], [[1,2],[3,5]], []], src = 0

**Output:** [0, 3, 1, 4]

**Explanation:**

- Distance to vertex 0: 0
- Distance to vertex 1: min(4, 1+2) = 3 (via 0→2→1)
- Distance to vertex 2: 1 (direct)
- Distance to vertex 3: min(∞, 3+1) = 4 (via 0→2→1→3)

### Example 2

**Input:** n = 3, graph = [[[1,1]], [[2,2]], []], src = 0

**Output:** [0, 1, 3]

### Example 3

**Input:** n = 3, graph = [[[1,1]], [], []], src = 0

**Output:** [0, 1, inf]

**Explanation:** Vertex 2 is not reachable from vertex 0.

## Solution Approach

Dijkstra's algorithm is a greedy algorithm that finds shortest paths from a source vertex to all other vertices in a weighted graph with non-negative edge weights.

**Algorithm:**

1. Initialize distances to all vertices as infinity, except source (distance 0)
2. Use a min-heap (priority queue) to always process the vertex with minimum distance
3. For each vertex, relax all its outgoing edges
4. Continue until all reachable vertices are processed

**Key insight:** Once a vertex is processed (removed from priority queue), its shortest distance is finalized.

**Time Complexity:** O((V + E) log V) with binary heap
**Space Complexity:** O(V) for distances array and priority queue
