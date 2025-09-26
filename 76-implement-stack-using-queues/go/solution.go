package main

import (
	"fmt"
)

// MyStack implements stack using queues with transfer on push approach
type MyStack struct {
	mainQueue []int
	auxQueue  []int
}

// Constructor initializes the stack
func Constructor() MyStack {
	return MyStack{
		mainQueue: make([]int, 0),
		auxQueue:  make([]int, 0),
	}
}

// Push pushes element x onto stack
// Time Complexity: O(n)
func (s *MyStack) Push(x int) {
	// Add new element to auxiliary queue
	s.auxQueue = append(s.auxQueue, x)
	
	// Transfer all elements from main queue to auxiliary queue
	for len(s.mainQueue) > 0 {
		s.auxQueue = append(s.auxQueue, s.mainQueue[0])
		s.mainQueue = s.mainQueue[1:]
	}
	
	// Swap the queues
	s.mainQueue, s.auxQueue = s.auxQueue, s.mainQueue
}

// Pop removes the element on top of the stack and returns it
// Time Complexity: O(1)
func (s *MyStack) Pop() int {
	top := s.mainQueue[0]
	s.mainQueue = s.mainQueue[1:]
	return top
}

// Top returns the element on top of the stack
// Time Complexity: O(1)
func (s *MyStack) Top() int {
	return s.mainQueue[0]
}

// Empty returns whether the stack is empty
// Time Complexity: O(1)
func (s *MyStack) Empty() bool {
	return len(s.mainQueue) == 0
}

// MyStackTransferOnPop implements stack with transfer on pop approach
type MyStackTransferOnPop struct {
	mainQueue []int
	auxQueue  []int
}

// ConstructorTransferOnPop initializes the transfer-on-pop stack
func ConstructorTransferOnPop() MyStackTransferOnPop {
	return MyStackTransferOnPop{
		mainQueue: make([]int, 0),
		auxQueue:  make([]int, 0),
	}
}

// Push pushes element x onto stack
// Time Complexity: O(1)
func (s *MyStackTransferOnPop) Push(x int) {
	s.mainQueue = append(s.mainQueue, x)
}

// Pop removes the element on top of the stack and returns it
// Time Complexity: O(n)
func (s *MyStackTransferOnPop) Pop() int {
	// Transfer all elements except the last one to auxiliary queue
	for len(s.mainQueue) > 1 {
		s.auxQueue = append(s.auxQueue, s.mainQueue[0])
		s.mainQueue = s.mainQueue[1:]
	}
	
	// Pop the last element (top of stack)
	result := s.mainQueue[0]
	s.mainQueue = s.mainQueue[1:]
	
	// Swap the queues
	s.mainQueue, s.auxQueue = s.auxQueue, s.mainQueue
	
	return result
}

// Top returns the element on top of the stack
// Time Complexity: O(n)
func (s *MyStackTransferOnPop) Top() int {
	// Transfer all elements except the last one to auxiliary queue
	for len(s.mainQueue) > 1 {
		s.auxQueue = append(s.auxQueue, s.mainQueue[0])
		s.mainQueue = s.mainQueue[1:]
	}
	
	// Peek the last element (top of stack)
	result := s.mainQueue[0]
	
	// Transfer the last element to auxiliary queue as well
	s.auxQueue = append(s.auxQueue, s.mainQueue[0])
	s.mainQueue = s.mainQueue[1:]
	
	// Swap the queues
	s.mainQueue, s.auxQueue = s.auxQueue, s.mainQueue
	
	return result
}

// Empty returns whether the stack is empty
// Time Complexity: O(1)
func (s *MyStackTransferOnPop) Empty() bool {
	return len(s.mainQueue) == 0
}

// MyStackSingleQueue implements stack using single queue (follow-up)
type MyStackSingleQueue struct {
	queue []int
}

// ConstructorSingleQueue initializes the single queue stack
func ConstructorSingleQueue() MyStackSingleQueue {
	return MyStackSingleQueue{
		queue: make([]int, 0),
	}
}

// Push pushes element x onto stack
// Time Complexity: O(n)
func (s *MyStackSingleQueue) Push(x int) {
	size := len(s.queue)
	s.queue = append(s.queue, x)
	
	// Rotate the queue to bring new element to front
	for i := 0; i < size; i++ {
		s.queue = append(s.queue, s.queue[0])
		s.queue = s.queue[1:]
	}
}

// Pop removes the element on top of the stack and returns it
// Time Complexity: O(1)
func (s *MyStackSingleQueue) Pop() int {
	top := s.queue[0]
	s.queue = s.queue[1:]
	return top
}

// Top returns the element on top of the stack
// Time Complexity: O(1)
func (s *MyStackSingleQueue) Top() int {
	return s.queue[0]
}

// Empty returns whether the stack is empty
// Time Complexity: O(1)
func (s *MyStackSingleQueue) Empty() bool {
	return len(s.queue) == 0
}

// Interface for testing different implementations
type StackInterface interface {
	Push(x int)
	Pop() int
	Top() int
	Empty() bool
}

func testImplementation(name string, stack StackInterface) {
	fmt.Printf("=== %s Implementation ===\n", name)
	
	type Operation struct {
		op  string
		arg *int
	}
	
	// Helper function to create int pointer
	intPtr := func(i int) *int { return &i }
	
	operations := []Operation{
		{"push", intPtr(1)},
		{"push", intPtr(2)},
		{"top", nil},
		{"pop", nil},
		{"empty", nil},
		{"push", intPtr(3)},
		{"push", intPtr(4)},
		{"pop", nil},
		{"top", nil},
		{"pop", nil},
		{"empty", nil},
	}
	
	expectedResults := []*int{nil, nil, intPtr(2), intPtr(2), nil, nil, nil, intPtr(4), intPtr(3), intPtr(3), nil}
	expectedBools := []bool{false, false, false, false, false, false, false, false, false, false, true}
	
	for i, op := range operations {
		switch op.op {
		case "push":
			stack.Push(*op.arg)
			fmt.Printf("Operation: %s(%d) -> nil\n", op.op, *op.arg)
		case "pop":
			result := stack.Pop()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "top":
			result := stack.Top()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "empty":
			result := stack.Empty()
			fmt.Printf("Operation: %s() -> %t\n", op.op, result)
			status := "✓"
			if result != expectedBools[i] {
				status = "✗"
			}
			fmt.Printf("  %s Expected: %t, Got: %t\n", status, expectedBools[i], result)
		}
	}
	fmt.Println()
}

func main() {
	// Test all three implementations
	stack1 := Constructor()
	testImplementation("Transfer on Push", &stack1)
	
	stack2 := ConstructorTransferOnPop()
	testImplementation("Transfer on Pop", &stack2)
	
	stack3 := ConstructorSingleQueue()
	testImplementation("Single Queue", &stack3)
}