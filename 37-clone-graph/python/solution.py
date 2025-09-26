"""
Clone Graph - LeetCode Problem

Given a reference of a node in a connected undirected graph, return a deep copy (clone) of the graph.

Each node in the graph contains a value (int) and a list (List[Node]) of its neighbors.

Time Complexities:
- All approaches: O(V + E) where V is vertices and E is edges

Space Complexities:
- DFS: O(V) for hash map + O(V) recursion stack in worst case
- BFS: O(V) for hash map + O(V) queue space
- Iterative DFS: O(V) for hash map + O(V) stack space
"""

from typing import Optional, List, Dict
from collections import deque


class Node:
    def __init__(self, val=0, neighbors=None):
        self.val = val
        self.neighbors = neighbors if neighbors is not None else []


class Solution:
    def cloneGraph(self, node: Optional['Node']) -> Optional['Node']:
        """
        Approach 1: Depth-First Search (DFS) with Recursion

        Use DFS to traverse the graph and create a deep copy.
        Hash map stores mapping from original node to cloned node.

        Time: O(V + E), Space: O(V)
        """
        if not node:
            return None

        # Hash map to store mapping from original node to cloned node
        cloned: Dict['Node', 'Node'] = {}

        def dfs(original: 'Node') -> 'Node':
            # If already cloned, return the cloned version
            if original in cloned:
                return cloned[original]

            # Create new node with same value
            clone = Node(original.val)
            cloned[original] = clone

            # Recursively clone all neighbors
            for neighbor in original.neighbors:
                clone.neighbors.append(dfs(neighbor))

            return clone

        return dfs(node)

    def cloneGraphBFS(self, node: Optional['Node']) -> Optional['Node']:
        """
        Approach 2: Breadth-First Search (BFS)

        Use BFS with queue for iterative traversal and cloning.
        Process nodes level by level.

        Time: O(V + E), Space: O(V)
        """
        if not node:
            return None

        # Hash map to store mapping from original to cloned nodes
        cloned: Dict['Node', 'Node'] = {}

        # Start with the given node
        queue = deque([node])
        cloned[node] = Node(node.val)

        while queue:
            current = queue.popleft()

            # Process all neighbors of current node
            for neighbor in current.neighbors:
                if neighbor not in cloned:
                    # Clone the neighbor and add to queue for processing
                    cloned[neighbor] = Node(neighbor.val)
                    queue.append(neighbor)

                # Add the cloned neighbor to current cloned node's neighbors
                cloned[current].neighbors.append(cloned[neighbor])

        return cloned[node]

    def cloneGraphIterativeDFS(self, node: Optional['Node']) -> Optional['Node']:
        """
        Approach 3: Iterative DFS with Stack

        Use explicit stack instead of recursion for DFS traversal.
        Prevents stack overflow for very deep graphs.

        Time: O(V + E), Space: O(V)
        """
        if not node:
            return None

        # Hash map to store mapping from original to cloned nodes
        cloned: Dict['Node', 'Node'] = {}

        # Stack for DFS traversal
        stack = [node]
        cloned[node] = Node(node.val)

        while stack:
            current = stack.pop()

            # Process all neighbors of current node
            for neighbor in current.neighbors:
                if neighbor not in cloned:
                    # Clone the neighbor and add to stack for processing
                    cloned[neighbor] = Node(neighbor.val)
                    stack.append(neighbor)

                # Add the cloned neighbor to current cloned node's neighbors
                cloned[current].neighbors.append(cloned[neighbor])

        return cloned[node]

    def cloneGraphOptimized(self, node: Optional['Node']) -> Optional['Node']:
        """
        Approach 4: Optimized DFS with Single Pass

        Combines node creation and neighbor linking in single traversal.
        Uses a slightly different approach for efficiency.

        Time: O(V + E), Space: O(V)
        """
        if not node:
            return None

        visited: Dict['Node', 'Node'] = {}

        def clone(original: 'Node') -> 'Node':
            if original in visited:
                return visited[original]

            # Create clone and mark as visited immediately
            cloned_node = Node(original.val)
            visited[original] = cloned_node

            # Clone neighbors
            cloned_node.neighbors = [clone(neighbor) for neighbor in original.neighbors]

            return cloned_node

        return clone(node)


def build_graph_from_adjacency_list(adj_list: List[List[int]]) -> Optional['Node']:
    """
    Helper function to build graph from adjacency list representation.
    """
    if not adj_list:
        return None

    # Create all nodes first
    nodes = {}
    for i in range(len(adj_list)):
        nodes[i + 1] = Node(i + 1)  # 1-indexed

    # Connect neighbors
    for i, neighbors in enumerate(adj_list):
        node_val = i + 1
        for neighbor_val in neighbors:
            nodes[node_val].neighbors.append(nodes[neighbor_val])

    return nodes[1] if nodes else None


def graph_to_adjacency_list(node: Optional['Node']) -> List[List[int]]:
    """
    Helper function to convert graph back to adjacency list for comparison.
    """
    if not node:
        return []

    visited = set()
    adj_list = {}

    def dfs(current: 'Node'):
        if current.val in visited:
            return

        visited.add(current.val)
        adj_list[current.val] = [neighbor.val for neighbor in current.neighbors]

        for neighbor in current.neighbors:
            dfs(neighbor)

    dfs(node)

    # Convert to list format (1-indexed)
    max_val = max(adj_list.keys()) if adj_list else 0
    result = []
    for i in range(1, max_val + 1):
        result.append(sorted(adj_list.get(i, [])))

    return result


def verify_clone_correctness(original: Optional['Node'], clone: Optional['Node']) -> bool:
    """
    Verify that the clone is correct by checking:
    1. Same structure (adjacency lists match)
    2. Different object references (deep copy)
    """
    if not original and not clone:
        return True
    if not original or not clone:
        return False

    # Check structure
    original_adj = graph_to_adjacency_list(original)
    clone_adj = graph_to_adjacency_list(clone)

    if original_adj != clone_adj:
        return False

    # Check that nodes are different objects
    visited_original = set()
    visited_clone = set()

    def collect_nodes(node, visited):
        if not node or id(node) in visited:
            return
        visited.add(id(node))
        for neighbor in node.neighbors:
            collect_nodes(neighbor, visited)

    collect_nodes(original, visited_original)
    collect_nodes(clone, visited_clone)

    # Should have no overlapping object IDs
    return len(visited_original & visited_clone) == 0


def test_clone_graph():
    """Test function with various test cases."""
    solution = Solution()

    # Test case 1: Standard 4-node graph [[2,4],[1,3],[2,4],[1,3]]
    adj_list1 = [[2,4],[1,3],[2,4],[1,3]]
    graph1 = build_graph_from_adjacency_list(adj_list1)

    print("Test case 1: Standard 4-node graph")
    print(f"  Input: {adj_list1}")

    methods = [
        ("DFS Recursive", solution.cloneGraph),
        ("BFS", solution.cloneGraphBFS),
        ("Iterative DFS", solution.cloneGraphIterativeDFS),
        ("Optimized DFS", solution.cloneGraphOptimized),
    ]

    for method_name, method_func in methods:
        cloned = method_func(graph1)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph1, cloned)

        status = "PASSED" if result_adj == adj_list1 and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Test case 2: Single node with no neighbors [[]]
    adj_list2 = [[]]
    graph2 = build_graph_from_adjacency_list(adj_list2)

    print("\nTest case 2: Single node with no neighbors")
    print(f"  Input: {adj_list2}")

    for method_name, method_func in methods:
        cloned = method_func(graph2)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph2, cloned)

        status = "PASSED" if result_adj == adj_list2 and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Test case 3: Empty graph []
    graph3 = None

    print("\nTest case 3: Empty graph")
    print("  Input: []")

    for method_name, method_func in methods:
        cloned = method_func(graph3)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph3, cloned)

        status = "PASSED" if result_adj == [] and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Test case 4: Two connected nodes [[2],[1]]
    adj_list4 = [[2],[1]]
    graph4 = build_graph_from_adjacency_list(adj_list4)

    print("\nTest case 4: Two connected nodes")
    print(f"  Input: {adj_list4}")

    for method_name, method_func in methods:
        cloned = method_func(graph4)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph4, cloned)

        status = "PASSED" if result_adj == adj_list4 and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Test case 5: Triangle graph [[2,3],[1,3],[1,2]]
    adj_list5 = [[2,3],[1,3],[1,2]]
    graph5 = build_graph_from_adjacency_list(adj_list5)

    print("\nTest case 5: Triangle graph")
    print(f"  Input: {adj_list5}")

    for method_name, method_func in methods:
        cloned = method_func(graph5)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph5, cloned)

        status = "PASSED" if result_adj == adj_list5 and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Test case 6: Linear chain [[2],[1,3],[2,4],[3]]
    adj_list6 = [[2],[1,3],[2,4],[3]]
    graph6 = build_graph_from_adjacency_list(adj_list6)

    print("\nTest case 6: Linear chain")
    print(f"  Input: {adj_list6}")

    for method_name, method_func in methods:
        cloned = method_func(graph6)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph6, cloned)

        status = "PASSED" if result_adj == adj_list6 and is_correct else "FAILED"
        print(f"  {method_name}: {result_adj} [Deep Copy: {is_correct}] [{status}]")

    # Performance test with larger graph
    print("\nPerformance test: Complete graph with 10 nodes")
    # Create complete graph where every node connects to every other node
    adj_list_large = []
    for i in range(1, 11):  # 10 nodes
        neighbors = [j for j in range(1, 11) if j != i]
        adj_list_large.append(neighbors)

    graph_large = build_graph_from_adjacency_list(adj_list_large)

    print(f"  Graph has 10 nodes, each connected to 9 others (90 total edges)")

    for method_name, method_func in methods:
        cloned = method_func(graph_large)
        result_adj = graph_to_adjacency_list(cloned)
        is_correct = verify_clone_correctness(graph_large, cloned)

        nodes_count = len(result_adj)
        edges_count = sum(len(neighbors) for neighbors in result_adj) // 2

        status = "PASSED" if result_adj == adj_list_large and is_correct else "FAILED"
        print(f"  {method_name}: {nodes_count} nodes, {edges_count} edges [Deep Copy: {is_correct}] [{status}]")

    print("\nAll clone graph tests completed!")


if __name__ == "__main__":
    test_clone_graph()