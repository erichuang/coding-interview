package main

import "fmt"

// ListNode represents a node in a singly linked list
type ListNode struct {
	Val  int
	Next *ListNode
}

// isPalindrome checks if a linked list is a palindrome
func isPalindrome(head *ListNode) bool {
	if head == nil || head.Next == nil {
		return true
	}

	// Find the middle of the linked list
	slow, fast := head, head
	for fast.Next != nil && fast.Next.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	// Reverse the second half
	secondHalf := reverseList(slow.Next)

	// Compare first half with reversed second half
	firstHalf := head
	for secondHalf != nil {
		if firstHalf.Val != secondHalf.Val {
			return false
		}
		firstHalf = firstHalf.Next
		secondHalf = secondHalf.Next
	}

	return true
}

// reverseList reverses a linked list and returns the new head
func reverseList(head *ListNode) *ListNode {
	var prev *ListNode
	current := head

	for current != nil {
		nextTemp := current.Next
		current.Next = prev
		prev = current
		current = nextTemp
	}

	return prev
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

// Test function
func testIsPalindrome() {
	// Test case 1: Palindrome with even length
	head1 := createList([]int{1, 2, 2, 1})
	if !isPalindrome(head1) {
		fmt.Printf("Test 1 failed: expected true, got false\n")
		return
	}

	// Test case 2: Not a palindrome
	head2 := createList([]int{1, 2})
	if isPalindrome(head2) {
		fmt.Printf("Test 2 failed: expected false, got true\n")
		return
	}

	// Test case 3: Single node (palindrome)
	head3 := createList([]int{1})
	if !isPalindrome(head3) {
		fmt.Printf("Test 3 failed: expected true, got false\n")
		return
	}

	// Test case 4: Palindrome with odd length
	head4 := createList([]int{1, 2, 3, 2, 1})
	if !isPalindrome(head4) {
		fmt.Printf("Test 4 failed: expected true, got false\n")
		return
	}

	// Test case 5: Empty list
	if !isPalindrome(nil) {
		fmt.Printf("Test 5 failed: expected true, got false\n")
		return
	}

	// Test case 6: Palindrome with repeated values
	head6 := createList([]int{0, 0})
	if !isPalindrome(head6) {
		fmt.Printf("Test 6 failed: expected true, got false\n")
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testIsPalindrome()
}
