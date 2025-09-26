package main

import (
	"fmt"
)

// canFinish determines if you can finish all courses given prerequisites.
// Uses DFS with three-color approach to detect cycles in the dependency graph.
// Time Complexity: O(V + E) where V = numCourses, E = len(prerequisites)
// Space Complexity: O(V + E) for adjacency list and recursion stack
func canFinish(numCourses int, prerequisites [][]int) bool {
	// Build adjacency list
	graph := make([][]int, numCourses)
	for _, prereq := range prerequisites {
		course, dependency := prereq[0], prereq[1]
		graph[dependency] = append(graph[dependency], course)
	}

	// Three states: 0 = unvisited, 1 = visiting, 2 = visited
	state := make([]int, numCourses)

	var hasCycle func(int) bool
	hasCycle = func(course int) bool {
		if state[course] == 1 { // Currently visiting - cycle found
			return true
		}
		if state[course] == 2 { // Already visited - no cycle from here
			return false
		}

		// Mark as visiting
		state[course] = 1

		// Check all dependent courses
		for _, dependent := range graph[course] {
			if hasCycle(dependent) {
				return true
			}
		}

		// Mark as visited
		state[course] = 2
		return false
	}

	// Check each course for cycles
	for course := 0; course < numCourses; course++ {
		if state[course] == 0 && hasCycle(course) {
			return false
		}
	}

	return true
}

// canFinishTopological uses Kahn's algorithm (topological sort) approach.
// Time Complexity: O(V + E)
// Space Complexity: O(V + E)
func canFinishTopological(numCourses int, prerequisites [][]int) bool {
	// Build adjacency list and in-degree array
	graph := make([][]int, numCourses)
	inDegree := make([]int, numCourses)

	for _, prereq := range prerequisites {
		course, dependency := prereq[0], prereq[1]
		graph[dependency] = append(graph[dependency], course)
		inDegree[course]++
	}

	// Start with courses that have no prerequisites
	var queue []int
	for i := 0; i < numCourses; i++ {
		if inDegree[i] == 0 {
			queue = append(queue, i)
		}
	}

	completed := 0
	for len(queue) > 0 {
		course := queue[0]
		queue = queue[1:]
		completed++

		// Remove this course's prerequisite requirement from dependent courses
		for _, dependent := range graph[course] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	return completed == numCourses
}

func main() {
	// Test cases
	testCases := []struct {
		numCourses    int
		prerequisites [][]int
		expected      bool
	}{
		{2, [][]int{{1, 0}}, true},
		{2, [][]int{{1, 0}, {0, 1}}, false},
		{3, [][]int{{1, 0}, {2, 1}}, true},
		{4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}, true},
		{3, [][]int{{0, 1}, {0, 2}, {1, 2}}, true},
	}

	for _, tc := range testCases {
		result1 := canFinish(tc.numCourses, tc.prerequisites)
		result2 := canFinishTopological(tc.numCourses, tc.prerequisites)
		fmt.Printf("Courses: %d, Prerequisites: %v\n", tc.numCourses, tc.prerequisites)
		fmt.Printf("DFS Result: %t, Topological Result: %t, Expected: %t\n", result1, result2, tc.expected)

		if result1 != tc.expected || result2 != tc.expected {
			fmt.Println("❌ Failed")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
