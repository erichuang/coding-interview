# Course Schedule

## Problem Statement

There are a total of `numCourses` courses you have to take, labeled from `0` to `numCourses - 1`. You are given an array `prerequisites` where `prerequisites[i] = [ai, bi]` indicates that you must take course `bi` first if you want to take course `ai`.

For example, the pair `[0, 1]`, indicates that to take course `0` you have to first take course `1`.

Return `true` if you can finish all courses. Otherwise, return `false`.

## Constraints

- 1 ≤ numCourses ≤ 2000
- 0 ≤ prerequisites.length ≤ 5000
- prerequisites[i].length == 2
- 0 ≤ ai, bi < numCourses
- All the pairs prerequisites[i] are unique.

## Examples

### Example 1

**Input:** numCourses = 2, prerequisites = [[1,0]]
**Output:** true
**Explanation:** There are a total of 2 courses to take. To take course 1 you should have finished course 0. So it is possible.

### Example 2

**Input:** numCourses = 2, prerequisites = [[1,0],[0,1]]
**Output:** false
**Explanation:** There are a total of 2 courses to take. To take course 1 you should have finished course 0, and to take course 0 you should also have finished course 1. So it is impossible.

### Example 3

**Input:** numCourses = 3, prerequisites = [[1,0],[2,1]]
**Output:** true
**Explanation:** There are a total of 3 courses to take. To take course 1 you should have finished course 0, and to take course 2 you should have finished course 1. So it is possible.

## Solution Approach

This is a classic cycle detection problem in a directed graph. We need to detect if there's a cycle in the course dependency graph. If there's a cycle, it means some courses have circular dependencies and cannot be completed.

We can solve this using DFS with three states for each node:

- **White (0)**: Unvisited
- **Gray (1)**: Currently being processed (in the current DFS path)
- **Black (2)**: Completely processed

If we encounter a gray node during DFS, it means we've found a cycle.

**Alternative approaches:**

1. **Topological Sort (Kahn's Algorithm)**: Use BFS with in-degree counting
2. **DFS with Recursion Stack**: Track nodes in current recursion path

**Time Complexity:** O(V + E) where V = numCourses, E = prerequisites.length
**Space Complexity:** O(V + E) for adjacency list and recursion stack
