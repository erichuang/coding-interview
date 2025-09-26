package main

import (
	"fmt"
	"math"
)

// Approach 1: Two Stacks
type MinStack struct {
	stack    []int
	minStack []int
}

func NewMinStack() *MinStack {
	return &MinStack{
		stack:    make([]int, 0),
		minStack: make([]int, 0),
	}
}

func (ms *MinStack) Push(val int) {
	ms.stack = append(ms.stack, val)
	if len(ms.minStack) == 0 || val <= ms.minStack[len(ms.minStack)-1] {
		ms.minStack = append(ms.minStack, val)
	}
}

func (ms *MinStack) Pop() {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	val := ms.stack[len(ms.stack)-1]
	ms.stack = ms.stack[:len(ms.stack)-1]
	if val == ms.minStack[len(ms.minStack)-1] {
		ms.minStack = ms.minStack[:len(ms.minStack)-1]
	}
}

func (ms *MinStack) Top() int {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	return ms.stack[len(ms.stack)-1]
}

func (ms *MinStack) GetMin() int {
	if len(ms.minStack) == 0 {
		panic("Stack is empty")
	}
	return ms.minStack[len(ms.minStack)-1]
}

// Approach 2: Single Stack with Pairs
type MinStackPairs struct {
	stack []Pair
}

type Pair struct {
	val int
	min int
}

func NewMinStackPairs() *MinStackPairs {
	return &MinStackPairs{
		stack: make([]Pair, 0),
	}
}

func (ms *MinStackPairs) Push(val int) {
	minVal := val
	if len(ms.stack) > 0 && ms.stack[len(ms.stack)-1].min < val {
		minVal = ms.stack[len(ms.stack)-1].min
	}
	ms.stack = append(ms.stack, Pair{val: val, min: minVal})
}

func (ms *MinStackPairs) Pop() {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	ms.stack = ms.stack[:len(ms.stack)-1]
}

func (ms *MinStackPairs) Top() int {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	return ms.stack[len(ms.stack)-1].val
}

func (ms *MinStackPairs) GetMin() int {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	return ms.stack[len(ms.stack)-1].min
}

// Approach 3: Single Stack with Encoding (Space-Optimized)
type MinStackEncoded struct {
	stack []int
	min   int
}

func NewMinStackEncoded() *MinStackEncoded {
	return &MinStackEncoded{
		stack: make([]int, 0),
		min:   math.MaxInt32,
	}
}

func (ms *MinStackEncoded) Push(val int) {
	if len(ms.stack) == 0 {
		ms.stack = append(ms.stack, val)
		ms.min = val
	} else if val >= ms.min {
		ms.stack = append(ms.stack, val)
	} else {
		ms.stack = append(ms.stack, 2*val-ms.min)
		ms.min = val
	}
}

func (ms *MinStackEncoded) Pop() {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	val := ms.stack[len(ms.stack)-1]
	ms.stack = ms.stack[:len(ms.stack)-1]

	if val < ms.min {
		ms.min = 2*ms.min - val
	}
}

func (ms *MinStackEncoded) Top() int {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	val := ms.stack[len(ms.stack)-1]
	if val < ms.min {
		return ms.min
	}
	return val
}

func (ms *MinStackEncoded) GetMin() int {
	if len(ms.stack) == 0 {
		panic("Stack is empty")
	}
	return ms.min
}

// Test functions
func testMinStack() {
	fmt.Println("Testing MinStack (Two Stacks):")
	ms := NewMinStack()
	ms.Push(-2)
	ms.Push(0)
	ms.Push(-3)
	fmt.Printf("GetMin: %d (expected: -3)\n", ms.GetMin())
	ms.Pop()
	fmt.Printf("Top: %d (expected: 0)\n", ms.Top())
	fmt.Printf("GetMin: %d (expected: -2)\n", ms.GetMin())

	fmt.Println("\nTesting MinStackPairs:")
	msp := NewMinStackPairs()
	msp.Push(-2)
	msp.Push(0)
	msp.Push(-3)
	fmt.Printf("GetMin: %d (expected: -3)\n", msp.GetMin())
	msp.Pop()
	fmt.Printf("Top: %d (expected: 0)\n", msp.Top())
	fmt.Printf("GetMin: %d (expected: -2)\n", msp.GetMin())

	fmt.Println("\nTesting MinStackEncoded:")
	mse := NewMinStackEncoded()
	mse.Push(-2)
	mse.Push(0)
	mse.Push(-3)
	fmt.Printf("GetMin: %d (expected: -3)\n", mse.GetMin())
	mse.Pop()
	fmt.Printf("Top: %d (expected: 0)\n", mse.Top())
	fmt.Printf("GetMin: %d (expected: -2)\n", mse.GetMin())
}

func testEdgeCases() {
	fmt.Println("\nTesting edge cases:")

	// Test single element
	ms := NewMinStack()
	ms.Push(1)
	fmt.Printf("Single element - Top: %d, Min: %d\n", ms.Top(), ms.GetMin())
	ms.Pop()

	// Test duplicate minimums
	ms = NewMinStack()
	ms.Push(2)
	ms.Push(1)
	ms.Push(1)
	ms.Push(3)
	fmt.Printf("Before popping min: %d\n", ms.GetMin())
	ms.Pop()
	ms.Pop()
	fmt.Printf("After popping one min: %d\n", ms.GetMin())
	ms.Pop()
	fmt.Printf("After popping both mins: %d\n", ms.GetMin())

	// Test negative numbers
	ms = NewMinStack()
	ms.Push(-1)
	ms.Push(-5)
	ms.Push(-3)
	fmt.Printf("Negative numbers min: %d\n", ms.GetMin())
	ms.Pop()
	fmt.Printf("After pop min: %d\n", ms.GetMin())
}

func main() {
	testMinStack()
	testEdgeCases()
}
