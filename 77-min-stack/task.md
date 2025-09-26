# Min Stack

## Problem Description

Design a stack that supports push, pop, top, and retrieving the minimum element in constant time.

Implement the `MinStack` class:

- `MinStack()` initializes the stack object.
- `void push(int val)` pushes the element `val` onto the stack.
- `void pop()` removes the element on the top of the stack.
- `int top()` gets the top element of the stack.
- `int getMin()` retrieves the minimum element in the stack.

You must implement a solution with `O(1)` time complexity for each function.

## Constraints

- `-2^31 <= val <= 2^31 - 1`
- Methods `pop`, `top` and `getMin` operations will always be called on non-empty stacks
- At most `3 * 10^4` calls will be made to `push`, `pop`, `top`, and `getMin`

## Examples

### Example 1

```text
Input
["MinStack","push","push","push","getMin","pop","top","getMin"]
[[],[-2],[0],[-3],[],[],[],[]]

Output
[null,null,null,null,-3,null,0,-2]

Explanation
MinStack minStack = new MinStack();
minStack.push(-2);
minStack.push(0);
minStack.push(-3);
minStack.getMin(); // return -3
minStack.pop();
minStack.top();    // return 0
minStack.getMin(); // return -2
```

## Approach

### Method 1: Two Stacks

1. **Main stack**: Stores all elements
2. **Min stack**: Stores minimum elements at each level
3. **Push**: Add to both stacks (min stack only if new min)
4. **Pop**: Remove from both stacks if needed
5. **Time Complexity**: O(1) for all operations
6. **Space Complexity**: O(n)

### Method 2: Single Stack with Pairs

1. **Store pairs**: Each element stores (value, current_min)
2. **Track minimum**: Keep track of minimum at each level
3. **Time Complexity**: O(1) for all operations
4. **Space Complexity**: O(n) but with overhead

### Method 3: Single Stack with Encoding

1. **Encode minimum**: Use mathematical encoding to store min info
2. **Push**: Store encoded value when new minimum
3. **Pop**: Decode to retrieve previous minimum
4. **Time Complexity**: O(1) for all operations
5. **Space Complexity**: O(n) optimal

### Algorithm Steps (Two Stacks)

1. **Initialization**: Create main stack and min stack
2. **Push**:
   - Add element to main stack
   - If min stack empty or element ≤ current min, add to min stack
3. **Pop**:
   - Remove from main stack
   - If popped element equals current min, remove from min stack
4. **Top**: Return top of main stack
5. **GetMin**: Return top of min stack

## Time Complexity

- All operations: O(1)

## Space Complexity

- O(n) where n is the number of elements in the stack