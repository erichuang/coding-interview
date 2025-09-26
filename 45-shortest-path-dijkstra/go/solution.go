package main

import (
	"container/heap"
	"fmt"
	"math"
)

// Edge represents a weighted edge
type Edge struct {
	to     int
	weight int
}

// PriorityQueue for Dijkstra's algorithm
type Item struct {
	vertex   int
	distance int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int           { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool { return pq[i].distance < pq[j].distance }
func (pq PriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Item))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// dijkstra finds shortest paths from source to all vertices using Dijkstra's algorithm.
// Time Complexity: O((V + E) log V) with binary heap
// Space Complexity: O(V) for distances array and priority queue
func dijkstra(n int, graph [][][2]int, src int) []int {
	// Initialize distances
	distances := make([]int, n)
	for i := 0; i < n; i++ {
		distances[i] = math.MaxInt32
	}
	distances[src] = 0

	// Priority queue: (distance, vertex)
	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &Item{src, 0})

	for pq.Len() > 0 {
		item := heap.Pop(pq).(*Item)
		u := item.vertex
		currentDist := item.distance

		// Skip if we've already found a better path
		if currentDist > distances[u] {
			continue
		}

		// Relax all outgoing edges
		for _, edge := range graph[u] {
			neighbor, weight := edge[0], edge[1]
			newDist := currentDist + weight

			// If we found a shorter path, update it
			if newDist < distances[neighbor] {
				distances[neighbor] = newDist
				heap.Push(pq, &Item{neighbor, newDist})
			}
		}
	}

	return distances
}

// dijkstraWithPath returns both distances and previous vertices for path reconstruction
func dijkstraWithPath(n int, graph [][][2]int, src int) ([]int, []int) {
	distances := make([]int, n)
	previous := make([]int, n)

	for i := 0; i < n; i++ {
		distances[i] = math.MaxInt32
		previous[i] = -1
	}
	distances[src] = 0

	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &Item{src, 0})

	for pq.Len() > 0 {
		item := heap.Pop(pq).(*Item)
		u := item.vertex
		currentDist := item.distance

		if currentDist > distances[u] {
			continue
		}

		for _, edge := range graph[u] {
			neighbor, weight := edge[0], edge[1]
			newDist := currentDist + weight

			if newDist < distances[neighbor] {
				distances[neighbor] = newDist
				previous[neighbor] = u
				heap.Push(pq, &Item{neighbor, newDist})
			}
		}
	}

	return distances, previous
}

// reconstructPath rebuilds the shortest path to target vertex
func reconstructPath(previous []int, target int) []int {
	if previous[target] == -1 && target != 0 { // Assuming source is 0
		return []int{} // No path exists
	}

	var path []int
	current := target

	for current != -1 {
		path = append(path, current)
		current = previous[current]
	}

	// Reverse to get path from source to target
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	return path
}

// Helper to convert input format to internal graph representation
func buildGraph(n int, adjList [][][]int) [][][2]int {
	graph := make([][][2]int, n)
	for i, neighbors := range adjList {
		for _, neighbor := range neighbors {
			graph[i] = append(graph[i], [2]int{neighbor[0], neighbor[1]})
		}
	}
	return graph
}

func main() {
	testCases := []struct {
		n        int
		adjList  [][][]int
		src      int
		expected []int
	}{
		// Test case 1
		{4, [][][]int{{{1, 4}, {2, 1}}, {{3, 1}}, {{1, 2}, {3, 5}}, {}}, 0, []int{0, 3, 1, 4}},

		// Test case 2
		{3, [][][]int{{{1, 1}}, {{2, 2}}, {}}, 0, []int{0, 1, 3}},

		// Test case 3 - unreachable vertex
		{3, [][][]int{{{1, 1}}, {}, {}}, 0, []int{0, 1, math.MaxInt32}},

		// Test case 4 - single vertex
		{1, [][][]int{{}}, 0, []int{0}},

		// Test case 5 - cycle
		{3, [][][]int{{{1, 2}}, {{2, 3}}, {{0, 1}}}, 0, []int{0, 2, 5}},
	}

	for i, tc := range testCases {
		graph := buildGraph(tc.n, tc.adjList)
		result := dijkstra(tc.n, graph, tc.src)

		fmt.Printf("Test %d: Source: %d\n", i+1, tc.src)
		fmt.Printf("Result: %v\n", result)
		fmt.Printf("Expected: %v\n", tc.expected)

		// Compare results
		matches := true
		for j := 0; j < len(result); j++ {
			if result[j] != tc.expected[j] {
				matches = false
				break
			}
		}

		if matches {
			fmt.Println("✓ Passed")
		} else {
			fmt.Println("❌ Failed")
		}

		// Test path reconstruction for reachable vertices
		if tc.n > 1 {
			distances, previous := dijkstraWithPath(tc.n, graph, tc.src)
			for target := 0; target < tc.n; target++ {
				if distances[target] != math.MaxInt32 {
					path := reconstructPath(previous, target)
					fmt.Printf("Path to %d: %v\n", target, path)
				}
			}
		}

		fmt.Println()
	}
}
