from typing import List
import heapq


def minimum_spanning_tree_kruskal(n: int, edges: List[List[int]]) -> List[List[int]]:
    """
    Find MST using Kruskal's algorithm with Union-Find.

    Time Complexity: O(E log E) for sorting + O(E × α(V)) for Union-Find
    Space Complexity: O(V) for Union-Find structure
    """
    # Union-Find data structure
    parent = list(range(n))
    rank = [0] * n

    def find(x):
        if parent[x] != x:
            parent[x] = find(parent[x])
        return parent[x]

    def union(x, y):
        root_x, root_y = find(x), find(y)
        if root_x == root_y:
            return False

        if rank[root_x] < rank[root_y]:
            parent[root_x] = root_y
        elif rank[root_x] > rank[root_y]:
            parent[root_y] = root_x
        else:
            parent[root_y] = root_x
            rank[root_x] += 1
        return True

    # Sort edges by weight
    edges.sort(key=lambda x: x[2])

    mst = []
    edges_added = 0

    for u, v, weight in edges:
        if union(u, v):
            mst.append([u, v, weight])
            edges_added += 1
            if edges_added == n - 1:  # MST complete
                break

    return mst


def minimum_spanning_tree_prim(n: int, edges: List[List[int]]) -> List[List[int]]:
    """
    Find MST using Prim's algorithm with priority queue.

    Time Complexity: O(E log V) with binary heap
    Space Complexity: O(V + E) for adjacency list and heap
    """
    # Build adjacency list
    graph = [[] for _ in range(n)]
    for u, v, weight in edges:
        graph[u].append((v, weight))
        graph[v].append((u, weight))

    # Prim's algorithm
    visited = [False] * n
    min_heap = [(0, 0, -1)]  # (weight, vertex, parent)
    mst = []

    while min_heap:
        weight, u, parent = heapq.heappop(min_heap)

        if visited[u]:
            continue

        visited[u] = True

        # Add edge to MST (except for the starting vertex)
        if parent != -1:
            mst.append([parent, u, weight])

        # Add all adjacent edges to heap
        for v, edge_weight in graph[u]:
            if not visited[v]:
                heapq.heappush(min_heap, (edge_weight, v, u))

    return mst


def minimum_spanning_tree_prim_optimized(n: int, edges: List[List[int]]) -> List[List[int]]:
    """
    Optimized Prim's using key array to avoid duplicate heap entries.
    """
    # Build adjacency list
    graph = [[] for _ in range(n)]
    for u, v, weight in edges:
        graph[u].append((v, weight))
        graph[v].append((u, weight))

    # Initialize key values and parent tracking
    key = [float('inf')] * n
    parent = [-1] * n
    visited = [False] * n

    # Start from vertex 0
    key[0] = 0
    min_heap = [(0, 0)]

    mst = []

    while min_heap:
        current_key, u = heapq.heappop(min_heap)

        if visited[u]:
            continue

        visited[u] = True

        # Add edge to MST (except for starting vertex)
        if parent[u] != -1:
            mst.append([parent[u], u, current_key])

        # Update keys of adjacent vertices
        for v, weight in graph[u]:
            if not visited[v] and weight < key[v]:
                key[v] = weight
                parent[v] = u
                heapq.heappush(min_heap, (weight, v))

    return mst


# Test cases
if __name__ == "__main__":
    def mst_weight(mst):
        return sum(edge[2] for edge in mst)

    test_cases = [
        (4, [[0, 1, 10], [0, 2, 6], [0, 3, 5], [1, 3, 15], [2, 3, 4]], 19),
        (3, [[0, 1, 1], [1, 2, 2], [0, 2, 3]], 3),
        (5, [[0, 1, 2], [0, 3, 6], [1, 2, 3], [1, 3, 8], [1, 4, 5], [2, 4, 7]], 16),
    ]

    for n, edges, expected_weight in test_cases:
        # Test all three implementations
        mst1 = minimum_spanning_tree_kruskal(n, edges.copy())
        mst2 = minimum_spanning_tree_prim(n, edges.copy())
        mst3 = minimum_spanning_tree_prim_optimized(n, edges.copy())

        weight1 = mst_weight(mst1)
        weight2 = mst_weight(mst2)
        weight3 = mst_weight(mst3)

        print(f"n={n}, edges={edges}")
        print(f"Kruskal MST: {mst1}, Weight: {weight1}")
        print(f"Prim MST: {mst2}, Weight: {weight2}")
        print(f"Prim Opt MST: {mst3}, Weight: {weight3}")
        print(f"Expected Weight: {expected_weight}")

        assert weight1 == expected_weight and weight2 == expected_weight and weight3 == expected_weight
        assert len(mst1) == n - 1 and len(mst2) == n - 1 and len(mst3) == n - 1

        print("✓ Passed\n")