# Minimum Spanning Tree

## Problem Statement

Given a connected, undirected graph with `n` vertices numbered from `0` to `n-1`, and an array of `edges` where `edges[i] = [u, v, weight]` represents a bidirectional edge between vertices `u` and `v` with weight `weight`, return the minimum spanning tree (MST) as a list of edges.

A minimum spanning tree is a subset of the graph's edges that connects all vertices together, without any cycles, and with the minimum possible total edge weight.

## Constraints

- 1 ≤ n ≤ 1000
- 1 ≤ edges.length ≤ 10^4
- edges[i].length == 3
- 0 ≤ u, v < n
- u ≠ v
- 1 ≤ weight ≤ 10^4
- The graph is connected.

## Examples

### Example 1

**Input:** n = 4, edges = [[0,1,10],[0,2,6],[0,3,5],[1,3,15],[2,3,4]]

**Output:** [[2,3,4],[0,3,5],[0,1,10]]

**Explanation:** The MST has total weight 4+5+10=19.

### Example 2

**Input:** n = 3, edges = [[0,1,1],[1,2,2],[0,2,3]]

**Output:** [[0,1,1],[1,2,2]]

**Explanation:** The MST has total weight 1+2=3.

## Solution Approach

Two classic algorithms for finding MST:

### Kruskal's Algorithm
1. Sort all edges by weight
2. Use Union-Find to detect cycles
3. Add edges one by one if they don't create a cycle

### Prim's Algorithm
1. Start with arbitrary vertex
2. Use priority queue to always pick minimum weight edge to unvisited vertex
3. Add vertex to MST and update available edges

**Time Complexity:**
- Kruskal's: O(E log E) for sorting + O(E × α(V)) for Union-Find
- Prim's: O(E log V) with binary heap

**Space Complexity:** O(V) for Union-Find or priority queue
