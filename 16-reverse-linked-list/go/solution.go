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

// reverseList reverses a singly linked list.
// Time Complexity: O(n)
// Space Complexity: O(1)
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	current := head

	for current != nil {
		nextTemp := current.Next // Store next node
		current.Next = prev      // Reverse the link
		prev = current           // Move prev forward
		current = nextTemp       // Move current forward
	}

	return prev // prev is now the new head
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
		expected []int
	}{
		{[]int{1, 2, 3, 4, 5}, []int{5, 4, 3, 2, 1}},
		{[]int{1, 2}, []int{2, 1}},
		{[]int{}, []int{}},
		{[]int{1}, []int{1}},
	}

	for i, tc := range testCases {
		head := arrayToList(tc.input)
		reversed := reverseList(head)
		result := listToArray(reversed)

		if !reflect.DeepEqual(result, tc.expected) {
			fmt.Printf("Test case %d failed: expected %v, got %v\n", i+1, tc.expected, result)
			return
		}
	}

	fmt.Println("All test cases passed!")
}
