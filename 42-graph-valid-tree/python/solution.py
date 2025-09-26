from typing import List


def valid_tree(n: int, edges: List[List[int]]) -> bool:
    """
    Determine if the given edges form a valid tree.

    Uses DFS with cycle detection approach.

    Args:
        n: Number of nodes (0 to n-1)
        edges: List of undirected edges [u, v]

    Returns:
        True if edges form a valid tree, False otherwise

    Time Complexity: O(n + E) where E = number of edges
    Space Complexity: O(n + E) for adjacency list and recursion stack
    """
    # A tree with n nodes must have exactly n-1 edges
    if len(edges) != n - 1:
        return False

    # Build adjacency list
    graph = [[] for _ in range(n)]
    for u, v in edges:
        graph[u].append(v)
        graph[v].append(u)

    # DFS to check connectivity and cycle detection
    visited = [False] * n

    def dfs(node: int, parent: int) -> bool:
        """
        DFS to detect cycles and mark visited nodes.

        Args:
            node: Current node
            parent: Parent node (-1 if root)

        Returns:
            False if cycle detected, True otherwise
        """
        visited[node] = True

        for neighbor in graph[node]:
            if neighbor == parent:
                continue  # Skip back edge to parent

            if visited[neighbor]:
                return False  # Cycle detected

            if not dfs(neighbor, node):
                return False

        return True

    # Check if graph is connected and acyclic
    if not dfs(0, -1):
        return False

    # Check if all nodes are visited (connected)
    return all(visited)


def valid_tree_union_find(n: int, edges: List[List[int]]) -> bool:
    """
    Union-Find approach for detecting cycles and connectivity.

    Time Complexity: O(n + E × α(n)) where α is inverse Ackermann
    Space Complexity: O(n) for Union-Find structure
    """
    # A tree with n nodes must have exactly n-1 edges
    if len(edges) != n - 1:
        return False

    # Union-Find data structure
    parent = list(range(n))
    rank = [0] * n

    def find(x: int) -> int:
        """Find root with path compression."""
        if parent[x] != x:
            parent[x] = find(parent[x])
        return parent[x]

    def union(x: int, y: int) -> bool:
        """
        Union two sets by rank.

        Returns:
            False if x and y are already in same set (cycle), True otherwise
        """
        root_x, root_y = find(x), find(y)

        if root_x == root_y:
            return False  # Already connected - would create cycle

        # Union by rank
        if rank[root_x] < rank[root_y]:
            parent[root_x] = root_y
        elif rank[root_x] > rank[root_y]:
            parent[root_y] = root_x
        else:
            parent[root_y] = root_x
            rank[root_x] += 1

        return True

    # Process all edges
    for u, v in edges:
        if not union(u, v):
            return False  # Cycle detected

    return True  # No cycles and exactly n-1 edges means valid tree


def valid_tree_bfs(n: int, edges: List[List[int]]) -> bool:
    """
    BFS approach for connectivity check with edge count validation.

    Time Complexity: O(n + E)
    Space Complexity: O(n + E)
    """
    # A tree with n nodes must have exactly n-1 edges
    if len(edges) != n - 1:
        return False

    # Special case: single node
    if n == 1:
        return True

    # Build adjacency list
    graph = [[] for _ in range(n)]
    for u, v in edges:
        graph[u].append(v)
        graph[v].append(u)

    # BFS to check connectivity
    from collections import deque

    visited = [False] * n
    queue = deque([0])
    visited[0] = True
    count = 1

    while queue:
        node = queue.popleft()

        for neighbor in graph[node]:
            if not visited[neighbor]:
                visited[neighbor] = True
                queue.append(neighbor)
                count += 1

    # Check if all nodes are reachable
    return count == n


# Test cases
if __name__ == "__main__":
    test_cases = [
        (5, [[0, 1], [0, 2], [0, 3], [1, 4]], True),
        (5, [[0, 1], [1, 2], [2, 3], [1, 3], [1, 4]], False),
        (1, [], True),
        (2, [[0, 1]], True),
        (2, [], False),
        (4, [[0, 1], [2, 3]], False),  # Disconnected
        (3, [[0, 1], [1, 2], [2, 0]], False),  # Cycle
    ]

    for n, edges, expected in test_cases:
        result1 = valid_tree(n, edges)
        result2 = valid_tree_union_find(n, edges)
        result3 = valid_tree_bfs(n, edges)

        print(f"n={n}, edges={edges}")
        print(f"DFS: {result1}, Union-Find: {result2}, BFS: {result3}, Expected: {expected}")

        assert result1 == expected and result2 == expected and result3 == expected
        print("✓ Passed\n")