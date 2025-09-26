package main

import "fmt"

// Node represents a node with next and random pointers
type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

// copyRandomList creates a deep copy of linked list with random pointers using HashMap
func copyRandomList(head *Node) *Node {
	if head == nil {
		return nil
	}

	// Map old nodes to new nodes
	oldToNew := make(map[*Node]*Node)

	// First pass: create all new nodes
	current := head
	for current != nil {
		oldToNew[current] = &Node{Val: current.Val}
		current = current.Next
	}

	// Second pass: set next and random pointers
	current = head
	for current != nil {
		newNode := oldToNew[current]
		if current.Next != nil {
			newNode.Next = oldToNew[current.Next]
		}
		if current.Random != nil {
			newNode.Random = oldToNew[current.Random]
		}
		current = current.Next
	}

	return oldToNew[head]
}

// copyRandomListInterweaving creates a deep copy using interweaving approach (O(1) extra space)
func copyRandomListInterweaving(head *Node) *Node {
	if head == nil {
		return nil
	}

	// Step 1: Create new nodes and interweave them
	current := head
	for current != nil {
		newNode := &Node{Val: current.Val}
		newNode.Next = current.Next
		current.Next = newNode
		current = newNode.Next
	}

	// Step 2: Set random pointers for new nodes
	current = head
	for current != nil {
		if current.Random != nil {
			current.Next.Random = current.Random.Next
		}
		current = current.Next.Next
	}

	// Step 3: Extract the copied list
	dummy := &Node{}
	copiedCurrent := dummy
	current = head

	for current != nil {
		// Extract the copied node
		copiedNode := current.Next
		copiedCurrent.Next = copiedNode
		copiedCurrent = copiedNode

		// Restore original list
		current.Next = copiedNode.Next
		current = current.Next
	}

	return dummy.Next
}

// Helper function to create a linked list with random pointers
func createListWithRandom(values []int, randomIndices []int) *Node {
	if len(values) == 0 {
		return nil
	}

	// Create all nodes
	nodes := make([]*Node, len(values))
	for i, val := range values {
		nodes[i] = &Node{Val: val}
	}

	// Set next pointers
	for i := 0; i < len(nodes)-1; i++ {
		nodes[i].Next = nodes[i+1]
	}

	// Set random pointers (using -1 to represent nil)
	for i, randomIdx := range randomIndices {
		if randomIdx != -1 && randomIdx < len(nodes) {
			nodes[i].Random = nodes[randomIdx]
		}
	}

	return nodes[0]
}

// Helper function to compare two lists for deep copy verification
func compareLists(head1, head2 *Node) bool {
	if head1 == nil && head2 == nil {
		return true
	}
	if head1 == nil || head2 == nil {
		return false
	}

	// Check if they are the same reference (not a deep copy)
	if head1 == head2 {
		return false
	}

	var nodes1, nodes2 []*Node
	current1, current2 := head1, head2

	// Collect all nodes
	for current1 != nil {
		nodes1 = append(nodes1, current1)
		current1 = current1.Next
	}

	for current2 != nil {
		nodes2 = append(nodes2, current2)
		current2 = current2.Next
	}

	if len(nodes1) != len(nodes2) {
		return false
	}

	// Check values and structure
	for i := range nodes1 {
		if nodes1[i].Val != nodes2[i].Val {
			return false
		}

		// Check random pointer structure
		if nodes1[i].Random == nil && nodes2[i].Random == nil {
			continue
		} else if nodes1[i].Random == nil || nodes2[i].Random == nil {
			return false
		} else {
			// Find index of random pointer in original list
			randomIdx1 := findNodeIndex(nodes1, nodes1[i].Random)
			randomIdx2 := findNodeIndex(nodes2, nodes2[i].Random)
			if randomIdx1 != randomIdx2 {
				return false
			}
		}
	}

	return true
}

// Helper function to find node index in slice
func findNodeIndex(nodes []*Node, target *Node) int {
	for i, node := range nodes {
		if node == target {
			return i
		}
	}
	return -1
}

// Test function
func testCopyRandomList() {
	// Test case 1: List with random pointers (using -1 for nil random)
	head1 := createListWithRandom([]int{7, 13, 11, 10, 1}, []int{-1, 0, 4, 2, 0})
	copied1 := copyRandomList(head1)
	if !compareLists(head1, copied1) {
		fmt.Printf("Test 1 failed: deep copy verification failed\n")
		return
	}

	// Test case 2: Simple list
	head2 := createListWithRandom([]int{1, 2}, []int{1, 1})
	copied2 := copyRandomList(head2)
	if !compareLists(head2, copied2) {
		fmt.Printf("Test 2 failed: deep copy verification failed\n")
		return
	}

	// Test case 3: List with nil random pointers
	head3 := createListWithRandom([]int{3, 3, 3}, []int{-1, 0, -1})
	copied3 := copyRandomList(head3)
	if !compareLists(head3, copied3) {
		fmt.Printf("Test 3 failed: deep copy verification failed\n")
		return
	}

	// Test case 4: Empty list
	copied4 := copyRandomList(nil)
	if copied4 != nil {
		fmt.Printf("Test 4 failed: expected nil, got %v\n", copied4)
		return
	}

	// Test interweaving approach
	head5 := createListWithRandom([]int{7, 13, 11, 10, 1}, []int{-1, 0, 4, 2, 0})
	copied5 := copyRandomListInterweaving(head5)
	if !compareLists(head5, copied5) {
		fmt.Printf("Test 5 failed: interweaving approach failed\n")
		return
	}

	fmt.Println("All test cases passed!")
}

func main() {
	testCopyRandomList()
}
