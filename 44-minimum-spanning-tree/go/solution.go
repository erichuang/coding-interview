package main

import (
	"container/heap"
	"fmt"
	"sort"
)

// Edge represents an edge in the graph
type Edge struct {
	u, v, weight int
}

// UnionFind for Kruskal's algorithm
type UnionFind struct {
	parent []int
	rank   []int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	rank := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
	}
	return &UnionFind{parent, rank}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	rootX, rootY := uf.Find(x), uf.Find(y)
	if rootX == rootY {
		return false
	}

	if uf.rank[rootX] < uf.rank[rootY] {
		uf.parent[rootX] = rootY
	} else if uf.rank[rootX] > uf.rank[rootY] {
		uf.parent[rootY] = rootX
	} else {
		uf.parent[rootY] = rootX
		uf.rank[rootX]++
	}
	return true
}

// minimumSpanningTreeKruskal finds MST using Kruskal's algorithm with Union-Find.
// Time Complexity: O(E log E) for sorting + O(E × α(V)) for Union-Find
// Space Complexity: O(V) for Union-Find structure
func minimumSpanningTreeKruskal(n int, edges [][]int) [][]int {
	// Convert to Edge structs and sort by weight
	edgeList := make([]Edge, len(edges))
	for i, edge := range edges {
		edgeList[i] = Edge{edge[0], edge[1], edge[2]}
	}

	sort.Slice(edgeList, func(i, j int) bool {
		return edgeList[i].weight < edgeList[j].weight
	})

	uf := NewUnionFind(n)
	var mst [][]int
	edgesAdded := 0

	for _, edge := range edgeList {
		if uf.Union(edge.u, edge.v) {
			mst = append(mst, []int{edge.u, edge.v, edge.weight})
			edgesAdded++
			if edgesAdded == n-1 { // MST complete
				break
			}
		}
	}

	return mst
}

// PriorityQueue for Prim's algorithm
type PrimEdge struct {
	weight, vertex, parent int
}

type PriorityQueue []*PrimEdge

func (pq PriorityQueue) Len() int           { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool { return pq[i].weight < pq[j].weight }
func (pq PriorityQueue) Swap(i, j int)      { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*PrimEdge))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

// minimumSpanningTreePrim finds MST using Prim's algorithm with priority queue.
// Time Complexity: O(E log V) with binary heap
// Space Complexity: O(V + E) for adjacency list and heap
func minimumSpanningTreePrim(n int, edges [][]int) [][]int {
	// Build adjacency list
	graph := make([][][2]int, n)
	for _, edge := range edges {
		u, v, weight := edge[0], edge[1], edge[2]
		graph[u] = append(graph[u], [2]int{v, weight})
		graph[v] = append(graph[v], [2]int{u, weight})
	}

	// Prim's algorithm
	visited := make([]bool, n)
	pq := &PriorityQueue{}
	heap.Init(pq)

	// Start from vertex 0
	heap.Push(pq, &PrimEdge{0, 0, -1})

	var mst [][]int

	for pq.Len() > 0 {
		edge := heap.Pop(pq).(*PrimEdge)
		u := edge.vertex

		if visited[u] {
			continue
		}

		visited[u] = true

		// Add edge to MST (except for starting vertex)
		if edge.parent != -1 {
			mst = append(mst, []int{edge.parent, u, edge.weight})
		}

		// Add all adjacent edges to heap
		for _, neighbor := range graph[u] {
			v, weight := neighbor[0], neighbor[1]
			if !visited[v] {
				heap.Push(pq, &PrimEdge{weight, v, u})
			}
		}
	}

	return mst
}

// minimumSpanningTreePrimOptimized uses key array to avoid duplicate heap entries.
func minimumSpanningTreePrimOptimized(n int, edges [][]int) [][]int {
	// Build adjacency list
	graph := make([][][2]int, n)
	for _, edge := range edges {
		u, v, weight := edge[0], edge[1], edge[2]
		graph[u] = append(graph[u], [2]int{v, weight})
		graph[v] = append(graph[v], [2]int{u, weight})
	}

	// Initialize key values and parent tracking
	const INF = 1<<31 - 1
	key := make([]int, n)
	parent := make([]int, n)
	visited := make([]bool, n)

	for i := 0; i < n; i++ {
		key[i] = INF
		parent[i] = -1
	}

	key[0] = 0
	pq := &PriorityQueue{}
	heap.Init(pq)
	heap.Push(pq, &PrimEdge{0, 0, -1})

	var mst [][]int

	for pq.Len() > 0 {
		edge := heap.Pop(pq).(*PrimEdge)
		u := edge.vertex

		if visited[u] {
			continue
		}

		visited[u] = true

		// Add edge to MST (except for starting vertex)
		if parent[u] != -1 {
			mst = append(mst, []int{parent[u], u, edge.weight})
		}

		// Update keys of adjacent vertices
		for _, neighbor := range graph[u] {
			v, weight := neighbor[0], neighbor[1]
			if !visited[v] && weight < key[v] {
				key[v] = weight
				parent[v] = u
				heap.Push(pq, &PrimEdge{weight, v, u})
			}
		}
	}

	return mst
}

func mstWeight(mst [][]int) int {
	weight := 0
	for _, edge := range mst {
		weight += edge[2]
	}
	return weight
}

func main() {
	testCases := []struct {
		n              int
		edges          [][]int
		expectedWeight int
	}{
		{4, [][]int{{0, 1, 10}, {0, 2, 6}, {0, 3, 5}, {1, 3, 15}, {2, 3, 4}}, 19},
		{3, [][]int{{0, 1, 1}, {1, 2, 2}, {0, 2, 3}}, 3},
		{5, [][]int{{0, 1, 2}, {0, 3, 6}, {1, 2, 3}, {1, 3, 8}, {1, 4, 5}, {2, 4, 7}}, 16},
	}

	for i, tc := range testCases {
		// Test all three implementations
		mst1 := minimumSpanningTreeKruskal(tc.n, tc.edges)
		mst2 := minimumSpanningTreePrim(tc.n, tc.edges)
		mst3 := minimumSpanningTreePrimOptimized(tc.n, tc.edges)

		weight1 := mstWeight(mst1)
		weight2 := mstWeight(mst2)
		weight3 := mstWeight(mst3)

		fmt.Printf("Test %d: n=%d\n", i+1, tc.n)
		fmt.Printf("Kruskal MST Weight: %d\n", weight1)
		fmt.Printf("Prim MST Weight: %d\n", weight2)
		fmt.Printf("Prim Opt MST Weight: %d\n", weight3)
		fmt.Printf("Expected Weight: %d\n", tc.expectedWeight)

		if weight1 != tc.expectedWeight || weight2 != tc.expectedWeight || weight3 != tc.expectedWeight {
			fmt.Println("❌ Failed")
		} else if len(mst1) != tc.n-1 || len(mst2) != tc.n-1 || len(mst3) != tc.n-1 {
			fmt.Println("❌ Wrong number of edges")
		} else {
			fmt.Println("✓ Passed")
		}
		fmt.Println()
	}
}
