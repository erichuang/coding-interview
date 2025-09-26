# 76. Implement Stack using Queues

## Problem Statement

Implement a last-in-first-out (LIFO) stack using only two queues. The implemented stack should support all the functions of a normal stack (`push`, `top`, `pop`, and `empty`).

Implement the `MyStack` class:

- `MyStack()` Initializes the stack object
- `void push(int x)` Pushes element `x` to the top of the stack
- `int pop()` Removes the element on the top of the stack and returns it
- `int top()` Returns the element on the top of the stack
- `boolean empty()` Returns `true` if the stack is empty, `false` otherwise

## Notes

- You must use only standard operations of a queue, which means that only `push to back`, `peek/pop from front`, `size` and `is empty` operations are valid
- Depending on your language, the queue may not be supported natively. You may simulate a queue using a list or deque (double-ended queue) as long as you use only a queue's standard operations

## Examples

### Example 1

```text
Input
["MyStack", "push", "push", "top", "pop", "empty"]
[[], [1], [2], [], [], []]

Output
[null, null, null, 2, 2, false]

Explanation
MyStack myStack = new MyStack();
myStack.push(1);
myStack.push(2);
myStack.top(); // return 2
myStack.pop(); // return 2
myStack.empty(); // return False
```

## Constraints

- `1 <= x <= 9`
- At most `100` calls will be made to `push`, `pop`, `top`, and `empty`
- All the calls to `pop` and `top` are valid

## Follow-up

Can you implement the stack using only one queue?

## Solution Approaches

### Approach 1: Two Queues with Transfer on Push

Use two queues where one queue maintains the stack order:

- Push: Add new element to empty queue, then transfer all elements from main queue
- Pop/Top: Remove/peek from the main queue

**Time Complexity:**

- Push: O(n)
- Pop: O(1)
- Top: O(1)
- Empty: O(1)

**Space Complexity:** O(n)

### Approach 2: Two Queues with Transfer on Pop

Use two queues where elements are added normally:

- Push: Add to main queue
- Pop/Top: Transfer n-1 elements to auxiliary queue, then pop/peek last element

**Time Complexity:**

- Push: O(1)
- Pop: O(n)
- Top: O(n)
- Empty: O(1)

**Space Complexity:** O(n)

### Approach 3: Single Queue (Follow-up)

Use one queue and rotate elements:

- Push: Add element, then rotate queue to bring new element to front

**Time Complexity:**

- Push: O(n)
- Pop: O(1)
- Top: O(1)
- Empty: O(1)

**Space Complexity:** O(n)
