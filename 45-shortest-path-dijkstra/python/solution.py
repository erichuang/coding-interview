import heapq
from typing import List, Union


def dijkstra(n: int, graph: List[List[List[int]]], src: int) -> List[Union[int, float]]:
    """
    Find shortest paths from source to all vertices using Dijkstra's algorithm.

    Args:
        n: Number of vertices (0 to n-1)
        graph: Adjacency list where graph[i] = [[neighbor, weight], ...]
        src: Source vertex

    Returns:
        List of shortest distances from src to each vertex

    Time Complexity: O((V + E) log V) with binary heap
    Space Complexity: O(V) for distances array and priority queue
    """
    # Initialize distances
    distances = [float('inf')] * n
    distances[src] = 0

    # Priority queue: (distance, vertex)
    pq = [(0, src)]

    while pq:
        current_dist, u = heapq.heappop(pq)

        # Skip if we've already found a better path
        if current_dist > distances[u]:
            continue

        # Relax all outgoing edges
        for neighbor, weight in graph[u]:
            new_dist = current_dist + weight

            # If we found a shorter path, update it
            if new_dist < distances[neighbor]:
                distances[neighbor] = new_dist
                heapq.heappush(pq, (new_dist, neighbor))

    return distances


def dijkstra_with_path(n: int, graph: List[List[List[int]]], src: int) -> tuple:
    """
    Dijkstra's algorithm that also returns the shortest paths.

    Returns:
        Tuple of (distances, previous) where previous[i] gives the previous vertex
        in the shortest path to vertex i
    """
    distances = [float('inf')] * n
    previous = [-1] * n
    distances[src] = 0

    pq = [(0, src)]

    while pq:
        current_dist, u = heapq.heappop(pq)

        if current_dist > distances[u]:
            continue

        for neighbor, weight in graph[u]:
            new_dist = current_dist + weight

            if new_dist < distances[neighbor]:
                distances[neighbor] = new_dist
                previous[neighbor] = u
                heapq.heappush(pq, (new_dist, neighbor))

    return distances, previous


def reconstruct_path(previous: List[int], target: int) -> List[int]:
    """
    Reconstruct the shortest path to target vertex.

    Args:
        previous: Array from dijkstra_with_path
        target: Target vertex

    Returns:
        List representing the path from source to target
    """
    if previous[target] == -1 and target != 0:  # Assuming source is 0
        return []  # No path exists

    path = []
    current = target

    while current != -1:
        path.append(current)
        current = previous[current]

    return path[::-1]  # Reverse to get path from source to target


# Test cases
if __name__ == "__main__":
    test_cases = [
        # Test case 1
        (4, [[[1, 4], [2, 1]], [[3, 1]], [[1, 2], [3, 5]], []], 0, [0, 3, 1, 4]),

        # Test case 2
        (3, [[[1, 1]], [[2, 2]], []], 0, [0, 1, 3]),

        # Test case 3 - unreachable vertex
        (3, [[[1, 1]], [], []], 0, [0, 1, float('inf')]),

        # Test case 4 - single vertex
        (1, [[]], 0, [0]),

        # Test case 5 - cycle
        (3, [[[1, 2]], [[2, 3]], [[0, 1]]], 0, [0, 2, 5]),
    ]

    for n, graph, src, expected in test_cases:
        result = dijkstra(n, graph, src)
        print(f"Graph: {graph}, Source: {src}")
        print(f"Result: {result}")
        print(f"Expected: {expected}")

        # Compare results (handle infinity comparison)
        matches = True
        for i in range(len(result)):
            if result[i] != expected[i]:
                matches = False
                break

        if matches:
            print("✓ Passed")
        else:
            print("❌ Failed")

        # Test path reconstruction for reachable vertices
        if n > 1:
            distances, previous = dijkstra_with_path(n, graph, src)
            for target in range(n):
                if distances[target] != float('inf'):
                    path = reconstruct_path(previous, target)
                    print(f"Path to {target}: {path}")

        print()