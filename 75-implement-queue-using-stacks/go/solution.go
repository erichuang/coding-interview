package main

import (
	"fmt"
)

// MyQueue implements a queue using two stacks with amortized O(1) operations
type MyQueue struct {
	inputStack  []int
	outputStack []int
}

// Constructor initializes the queue
func Constructor() MyQueue {
	return MyQueue{
		inputStack:  make([]int, 0),
		outputStack: make([]int, 0),
	}
}

// Push pushes element x to the back of queue
// Time Complexity: O(1)
func (q *MyQueue) Push(x int) {
	q.inputStack = append(q.inputStack, x)
}

// Pop removes the element from the front of queue and returns it
// Time Complexity: O(1) amortized, O(n) worst case
func (q *MyQueue) Pop() int {
	q.moveInputToOutput()

	// Pop from output stack
	top := q.outputStack[len(q.outputStack)-1]
	q.outputStack = q.outputStack[:len(q.outputStack)-1]
	return top
}

// Peek returns the element at the front of the queue
// Time Complexity: O(1) amortized, O(n) worst case
func (q *MyQueue) Peek() int {
	q.moveInputToOutput()
	return q.outputStack[len(q.outputStack)-1]
}

// Empty returns whether the queue is empty
// Time Complexity: O(1)
func (q *MyQueue) Empty() bool {
	return len(q.inputStack) == 0 && len(q.outputStack) == 0
}

// moveInputToOutput transfers all elements from input stack to output stack if output stack is empty
func (q *MyQueue) moveInputToOutput() {
	if len(q.outputStack) == 0 {
		for len(q.inputStack) > 0 {
			// Pop from input stack and push to output stack
			top := q.inputStack[len(q.inputStack)-1]
			q.inputStack = q.inputStack[:len(q.inputStack)-1]
			q.outputStack = append(q.outputStack, top)
		}
	}
}

// MyQueueImmediate implements queue with immediate transfer approach
type MyQueueImmediate struct {
	stack1 []int
	stack2 []int
}

// ConstructorImmediate initializes the immediate transfer queue
func ConstructorImmediate() MyQueueImmediate {
	return MyQueueImmediate{
		stack1: make([]int, 0),
		stack2: make([]int, 0),
	}
}

// Push pushes element x to the back of queue
// Time Complexity: O(n)
func (q *MyQueueImmediate) Push(x int) {
	// Move all elements to stack2
	for len(q.stack1) > 0 {
		top := q.stack1[len(q.stack1)-1]
		q.stack1 = q.stack1[:len(q.stack1)-1]
		q.stack2 = append(q.stack2, top)
	}

	// Add new element to stack1
	q.stack1 = append(q.stack1, x)

	// Move everything back to stack1
	for len(q.stack2) > 0 {
		top := q.stack2[len(q.stack2)-1]
		q.stack2 = q.stack2[:len(q.stack2)-1]
		q.stack1 = append(q.stack1, top)
	}
}

// Pop removes the element from the front of queue and returns it
// Time Complexity: O(1)
func (q *MyQueueImmediate) Pop() int {
	top := q.stack1[len(q.stack1)-1]
	q.stack1 = q.stack1[:len(q.stack1)-1]
	return top
}

// Peek returns the element at the front of the queue
// Time Complexity: O(1)
func (q *MyQueueImmediate) Peek() int {
	return q.stack1[len(q.stack1)-1]
}

// Empty returns whether the queue is empty
// Time Complexity: O(1)
func (q *MyQueueImmediate) Empty() bool {
	return len(q.stack1) == 0
}

func main() {
	fmt.Println("=== Test Case 1: Amortized O(1) Implementation ===")

	queue1 := Constructor()

	type Operation struct {
		op  string
		arg *int
	}

	// Helper function to create int pointer
	intPtr := func(i int) *int { return &i }

	operations := []Operation{
		{"push", intPtr(1)},
		{"push", intPtr(2)},
		{"peek", nil},
		{"pop", nil},
		{"empty", nil},
		{"push", intPtr(3)},
		{"pop", nil},
		{"pop", nil},
		{"empty", nil},
	}

	expectedResults := []*int{nil, nil, intPtr(1), intPtr(1), nil, nil, intPtr(2), intPtr(3), nil}
	expectedBools := []bool{false, false, false, false, false, false, false, false, true}

	for i, op := range operations {
		switch op.op {
		case "push":
			queue1.Push(*op.arg)
			fmt.Printf("Operation: %s(%d) -> nil\n", op.op, *op.arg)
		case "pop":
			result := queue1.Pop()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "peek":
			result := queue1.Peek()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "empty":
			result := queue1.Empty()
			fmt.Printf("Operation: %s() -> %t\n", op.op, result)
			status := "✓"
			if result != expectedBools[i] {
				status = "✗"
			}
			fmt.Printf("  %s Expected: %t, Got: %t\n", status, expectedBools[i], result)
		}
	}

	fmt.Println("\n=== Test Case 2: Immediate Transfer Implementation ===")

	queue2 := ConstructorImmediate()

	for i, op := range operations {
		switch op.op {
		case "push":
			queue2.Push(*op.arg)
			fmt.Printf("Operation: %s(%d) -> nil\n", op.op, *op.arg)
		case "pop":
			result := queue2.Pop()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "peek":
			result := queue2.Peek()
			fmt.Printf("Operation: %s() -> %d\n", op.op, result)
			if expectedResults[i] != nil {
				status := "✓"
				if result != *expectedResults[i] {
					status = "✗"
				}
				fmt.Printf("  %s Expected: %d, Got: %d\n", status, *expectedResults[i], result)
			}
		case "empty":
			result := queue2.Empty()
			fmt.Printf("Operation: %s() -> %t\n", op.op, result)
			status := "✓"
			if result != expectedBools[i] {
				status = "✗"
			}
			fmt.Printf("  %s Expected: %t, Got: %t\n", status, expectedBools[i], result)
		}
	}
}
