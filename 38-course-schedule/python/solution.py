from typing import List


def can_finish(num_courses: int, prerequisites: List[List[int]]) -> bool:
    """
    Determine if you can finish all courses given prerequisites.

    Uses DFS with three-color approach to detect cycles in the dependency graph.

    Args:
        num_courses: Total number of courses (0 to num_courses-1)
        prerequisites: List of [course, prerequisite] pairs

    Returns:
        True if all courses can be finished, False if there's a cycle

    Time Complexity: O(V + E) where V = num_courses, E = len(prerequisites)
    Space Complexity: O(V + E) for adjacency list and recursion stack
    """
    # Build adjacency list
    graph = [[] for _ in range(num_courses)]
    for course, prereq in prerequisites:
        graph[prereq].append(course)

    # Three states: 0 = unvisited, 1 = visiting, 2 = visited
    state = [0] * num_courses

    def has_cycle(course):
        """Check if there's a cycle starting from the given course."""
        if state[course] == 1:  # Currently visiting - cycle found
            return True
        if state[course] == 2:  # Already visited - no cycle from here
            return False

        # Mark as visiting
        state[course] = 1

        # Check all dependent courses
        for dependent in graph[course]:
            if has_cycle(dependent):
                return True

        # Mark as visited
        state[course] = 2
        return False

    # Check each course for cycles
    for course in range(num_courses):
        if state[course] == 0 and has_cycle(course):
            return False

    return True


def can_finish_topological(num_courses: int, prerequisites: List[List[int]]) -> bool:
    """
    Alternative solution using Kahn's algorithm (topological sort).

    Args:
        num_courses: Total number of courses (0 to num_courses-1)
        prerequisites: List of [course, prerequisite] pairs

    Returns:
        True if all courses can be finished, False if there's a cycle

    Time Complexity: O(V + E)
    Space Complexity: O(V + E)
    """
    from collections import deque

    # Build adjacency list and in-degree array
    graph = [[] for _ in range(num_courses)]
    in_degree = [0] * num_courses

    for course, prereq in prerequisites:
        graph[prereq].append(course)
        in_degree[course] += 1

    # Start with courses that have no prerequisites
    queue = deque([i for i in range(num_courses) if in_degree[i] == 0])
    completed = 0

    while queue:
        course = queue.popleft()
        completed += 1

        # Remove this course's prerequisite requirement from dependent courses
        for dependent in graph[course]:
            in_degree[dependent] -= 1
            if in_degree[dependent] == 0:
                queue.append(dependent)

    return completed == num_courses


# Test cases
if __name__ == "__main__":
    test_cases = [
        (2, [[1, 0]], True),
        (2, [[1, 0], [0, 1]], False),
        (3, [[1, 0], [2, 1]], True),
        (4, [[1, 0], [2, 0], [3, 1], [3, 2]], True),
        (3, [[0, 1], [0, 2], [1, 2]], True)
    ]

    for num_courses, prerequisites, expected in test_cases:
        result1 = can_finish(num_courses, prerequisites)
        result2 = can_finish_topological(num_courses, prerequisites)
        print(f"Courses: {num_courses}, Prerequisites: {prerequisites}")
        print(f"DFS Result: {result1}, Topological Result: {result2}, Expected: {expected}")
        assert result1 == expected and result2 == expected
        print("✓ Passed\n")