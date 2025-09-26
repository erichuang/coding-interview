package main

import (
	"fmt"
	"reflect"
)

// ListNode definition for singly-linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// removeNthFromEnd removes nth node from end of linked list.
// Time Complexity: O(L) where L is list length
// Space Complexity: O(1)
func removeNthFromEnd(head *ListNode, n int) *ListNode {
	// Create dummy head to handle edge case where we remove the first node
	dummy := &ListNode{Val: 0}
	dummy.Next = head

	// Initialize two pointers
	fast := dummy
	slow := dummy

	// Move fast pointer n+1 steps ahead
	for i := 0; i <= n; i++ {
		fast = fast.Next
	}

	// Move both pointers until fast reaches the end
	for fast != nil {
		fast = fast.Next
		slow = slow.Next
	}

	// Remove the nth node from end
	slow.Next = slow.Next.Next

	return dummy.Next
}

// Helper functions for testing
func listToArray(head *ListNode) []int {
	var result []int
	current := head
	for current != nil {
		result = append(result, current.Val)
		current = current.Next
	}
	return result
}

func arrayToList(arr []int) *ListNode {
	if len(arr) == 0 {
		return nil
	}

	head := &ListNode{Val: arr[0]}
	current := head
	for i := 1; i < len(arr); i++ {
		current.Next = &ListNode{Val: arr[i]}
		current = current.Next
	}

	return head
}

func main() {
	// Test cases
	testCases := []struct {
		input    []int
		n        int
		expected []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{1, 2, 3, 5}},
		{[]int{1}, 1, []int{}},
		{[]int{1, 2}, 1, []int{1}},
		{[]int{1, 2}, 2, []int{2}},
	}

	for i, tc := range testCases {
		head := arrayToList(tc.input)
		result := removeNthFromEnd(head, tc.n)
		resultArray := listToArray(result)

		if !reflect.DeepEqual(resultArray, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, resultArray)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
