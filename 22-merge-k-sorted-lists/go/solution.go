package main

import (
	"container/heap"
	"fmt"
)

// ListNode represents a node in a singly linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// mergeKLists merges k sorted linked lists using divide and conquer
func mergeKLists(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}

	return mergeKListsHelper(lists, 0, len(lists)-1)
}

// mergeKListsHelper is a helper function for divide and conquer approach
func mergeKListsHelper(lists []*ListNode, start, end int) *ListNode {
	if start == end {
		return lists[start]
	}

	if start > end {
		return nil
	}

	mid := (start + end) / 2
	left := mergeKListsHelper(lists, start, mid)
	right := mergeKListsHelper(lists, mid+1, end)

	return mergeTwoLists(left, right)
}

// mergeTwoLists merges two sorted linked lists
func mergeTwoLists(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	current := dummy

	for l1 != nil && l2 != nil {
		if l1.Val <= l2.Val {
			current.Next = l1
			l1 = l1.Next
		} else {
			current.Next = l2
			l2 = l2.Next
		}
		current = current.Next
	}

	// Append remaining nodes
	if l1 != nil {
		current.Next = l1
	} else {
		current.Next = l2
	}

	return dummy.Next
}

// NodeHeap implements a min heap for ListNode pointers
type NodeHeap []*ListNode

func (h NodeHeap) Len() int           { return len(h) }
func (h NodeHeap) Less(i, j int) bool { return h[i].Val < h[j].Val }
func (h NodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *NodeHeap) Push(x interface{}) {
	*h = append(*h, x.(*ListNode))
}

func (h *NodeHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// mergeKListsHeap merges k sorted linked lists using a min heap
func mergeKListsHeap(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}

	// Initialize heap with head of each non-empty list
	h := &NodeHeap{}
	heap.Init(h)

	for _, head := range lists {
		if head != nil {
			heap.Push(h, head)
		}
	}

	dummy := &ListNode{}
	current := dummy

	for h.Len() > 0 {
		// Get the node with minimum value
		node := heap.Pop(h).(*ListNode)

		current.Next = node
		current = current.Next

		// If this node has a next node, add it to heap
		if node.Next != nil {
			heap.Push(h, node.Next)
		}
	}

	return dummy.Next
}

// Helper function to create a linked list from values
func createList(vals []int) *ListNode {
	if len(vals) == 0 {
		return nil
	}

	head := &ListNode{Val: vals[0]}
	current := head
	for i := 1; i < len(vals); i++ {
		current.Next = &ListNode{Val: vals[i]}
		current = current.Next
	}

	return head
}

// Helper function to convert linked list to slice for testing
func listToSlice(head *ListNode) []int {
	var result []int
	current := head
	for current != nil {
		result = append(result, current.Val)
		current = current.Next
	}
	return result
}

// Test function
func testMergeKLists() {
	// Test case 1: Multiple non-empty lists
	lists1 := []*ListNode{
		createList([]int{1, 4, 5}),
		createList([]int{1, 3, 4}),
		createList([]int{2, 6}),
	}
	result1 := mergeKLists(lists1)
	expected1 := []int{1, 1, 2, 3, 4, 4, 5, 6}
	actual1 := listToSlice(result1)
	if !slicesEqual(actual1, expected1) {
		fmt.Printf("Test 1 failed: expected %v, got %v\n", expected1, actual1)
		return
	}

	// Test case 2: Empty lists array
	lists2 := []*ListNode{}
	result2 := mergeKLists(lists2)
	if result2 != nil {
		fmt.Printf("Test 2 failed: expected nil, got %v\n", result2)
		return
	}

	// Test case 3: Single list
	lists3 := []*ListNode{createList([]int{1, 2, 3})}
	result3 := mergeKLists(lists3)
	expected3 := []int{1, 2, 3}
	actual3 := listToSlice(result3)
	if !slicesEqual(actual3, expected3) {
		fmt.Printf("Test 3 failed: expected %v, got %v\n", expected3, actual3)
		return
	}

	// Test heap-based solution
	lists4 := []*ListNode{
		createList([]int{1, 4, 5}),
		createList([]int{1, 3, 4}),
		createList([]int{2, 6}),
	}
	result4 := mergeKListsHeap(lists4)
	expected4 := []int{1, 1, 2, 3, 4, 4, 5, 6}
	actual4 := listToSlice(result4)
	if !slicesEqual(actual4, expected4) {
		fmt.Printf("Test 4 failed: expected %v, got %v\n", expected4, actual4)
		return
	}

	fmt.Println("All test cases passed!")
}

// Helper function to compare slices
func slicesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	testMergeKLists()
}
