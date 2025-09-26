package main

import "fmt"

// ListNode represents a node in a singly linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// getIntersectionNode finds the intersection node of two linked lists
func getIntersectionNode(headA, headB *ListNode) *ListNode {
	if headA == nil || headB == nil {
		return nil
	}

	// Initialize two pointers
	pA, pB := headA, headB

	// Traverse both lists
	for pA != pB {
		// When pA reaches end, redirect to headB
		// When pB reaches end, redirect to headA
		if pA == nil {
			pA = headB
		} else {
			pA = pA.Next
		}

		if pB == nil {
			pB = headA
		} else {
			pB = pB.Next
		}
	}

	return pA // Either intersection node or nil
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

// Helper function to create intersected lists for testing
func createIntersectedLists(listAVals, listBVals []int, skipA, skipB int, intersectVal int) (*ListNode, *ListNode, *ListNode) {
	// Create intersection part if it exists
	var intersection *ListNode
	if intersectVal != 0 {
		intersection = &ListNode{Val: intersectVal}
		current := intersection
		// Add remaining nodes after intersection (using listA as reference)
		if skipA < len(listAVals)-1 {
			remainingA := listAVals[skipA+1:]
			for _, val := range remainingA {
				current.Next = &ListNode{Val: val}
				current = current.Next
			}
		}
	}

	// Create listA
	var headA *ListNode
	if skipA > 0 {
		headA = &ListNode{Val: listAVals[0]}
		current := headA
		for i := 1; i < skipA; i++ {
			current.Next = &ListNode{Val: listAVals[i]}
			current = current.Next
		}
		if intersection != nil {
			current.Next = intersection
		}
	} else {
		headA = intersection
	}

	// Create listB
	var headB *ListNode
	if skipB > 0 {
		headB = &ListNode{Val: listBVals[0]}
		current := headB
		for i := 1; i < skipB; i++ {
			current.Next = &ListNode{Val: listBVals[i]}
			current = current.Next
		}
		if intersection != nil {
			current.Next = intersection
		}
	} else {
		headB = intersection
	}

	return headA, headB, intersection
}

// Test function
func testGetIntersectionNode() {
	// Test case 1: Intersection at value 8
	headA1, headB1, expected1 := createIntersectedLists([]int{4, 1, 8, 4, 5}, []int{5, 6, 1, 8, 4, 5}, 2, 3, 8)
	result1 := getIntersectionNode(headA1, headB1)
	if result1 != expected1 || (result1 != nil && result1.Val != 8) {
		fmt.Printf("Test 1 failed: expected intersection at 8, got %v\n", result1)
		return
	}

	// Test case 2: No intersection
	headA2, headB2, expected2 := createIntersectedLists([]int{2, 6, 4}, []int{1, 5}, 3, 2, 0)
	result2 := getIntersectionNode(headA2, headB2)
	if result2 != expected2 {
		fmt.Printf("Test 2 failed: expected nil, got %v\n", result2)
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testGetIntersectionNode()
}
