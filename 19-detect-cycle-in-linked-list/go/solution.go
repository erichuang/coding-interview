package main

import "fmt"

// ListNode definition for singly-linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// hasCycle detects if linked list has a cycle using Floyd's algorithm.
// Time Complexity: O(n)
// Space Complexity: O(1)
func hasCycle(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}

	// Initialize slow and fast pointers
	slow := head
	fast := head.Next

	// Move pointers at different speeds
	for slow != fast {
		if fast == nil || fast.Next == nil {
			return false
		}
		slow = slow.Next
		fast = fast.Next.Next
	}

	return true
}

// Helper function to create a linked list with cycle for testing
func createCycleList(vals []int, pos int) *ListNode {
	if len(vals) == 0 {
		return nil
	}

	head := &ListNode{Val: vals[0]}
	current := head
	nodes := []*ListNode{head}

	// Create the list
	for i := 1; i < len(vals); i++ {
		current.Next = &ListNode{Val: vals[i]}
		current = current.Next
		nodes = append(nodes, current)
	}

	// Create cycle if pos is valid
	if pos >= 0 && pos < len(nodes) {
		current.Next = nodes[pos]
	}

	return head
}

func main() {
	// Test cases
	testCases := []struct {
		vals     []int
		pos      int
		expected bool
	}{
		{[]int{3, 2, 0, -4}, 1, true}, // Cycle at position 1
		{[]int{1, 2}, 0, true},        // Cycle at position 0
		{[]int{1}, -1, false},         // No cycle
		{[]int{}, -1, false},          // Empty list
		{[]int{1, 2, 3}, -1, false},   // No cycle
	}

	for i, tc := range testCases {
		head := createCycleList(tc.vals, tc.pos)
		result := hasCycle(head)

		if result != tc.expected {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
