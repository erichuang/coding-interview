# 75. Implement Queue using Stacks

## Problem Statement

Implement a first in first out (FIFO) queue using only two stacks. The implemented queue should support all the functions of a normal queue (`push`, `peek`, `pop`, and `empty`).

Implement the `MyQueue` class:

- `MyQueue()` Initializes the queue object
- `void push(int x)` Pushes element `x` to the back of the queue
- `int pop()` Removes the element from the front of the queue and returns it
- `int peek()` Returns the element at the front of the queue
- `boolean empty()` Returns `true` if the queue is empty, `false` otherwise

## Notes

- You must use only standard operations of a stack, which means only `push to top`, `peek/pop from top`, `size`, and `is empty` operations are valid
- Depending on your language, the stack may not be supported natively. You may simulate a stack using a list or deque (double-ended queue) as long as you use only a stack's standard operations

## Examples

### Example 1

```text
Input
["MyQueue", "push", "push", "peek", "pop", "empty"]
[[], [1], [2], [], [], []]

Output
[null, null, null, 1, 1, false]

Explanation
MyQueue myQueue = new MyQueue();
myQueue.push(1); // queue is: [1]
myQueue.push(2); // queue is: [1, 2] (leftmost is front of the queue)
myQueue.peek(); // return 1
myQueue.pop(); // return 1, queue is [2]
myQueue.empty(); // return false
```

## Constraints

- `1 <= x <= 9`
- At most `100` calls will be made to `push`, `pop`, `peek`, and `empty`
- All the calls to `pop` and `peek` are valid

## Follow-up

Can you implement the queue such that each operation is amortized O(1) time complexity? In other words, performing `n` operations will take overall O(n) time even if one of those operations may take longer.

## Solution Approaches

### Approach 1: Two Stacks with Transfer on Pop/Peek

Use two stacks:

- `input_stack`: For push operations
- `output_stack`: For pop/peek operations

Transfer elements from input to output stack only when output stack is empty and we need to pop/peek.

**Time Complexity:**

- Push: O(1)
- Pop: O(1) amortized, O(n) worst case
- Peek: O(1) amortized, O(n) worst case
- Empty: O(1)

**Space Complexity:** O(n)

### Approach 2: Two Stacks with Immediate Transfer

Always keep the queue order in one stack by transferring elements back and forth.

**Time Complexity:**

- Push: O(n)
- Pop: O(1)
- Peek: O(1)
- Empty: O(1)

**Space Complexity:** O(n)
