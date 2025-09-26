from typing import List


class MyQueue:
    """
    Implement Queue using Stacks with amortized O(1) operations.

    Uses two stacks: input_stack for push operations, output_stack for pop/peek.
    Transfer happens only when output_stack is empty and we need to pop/peek.
    """

    def __init__(self):
        """Initialize the queue with two empty stacks."""
        self.input_stack = []
        self.output_stack = []

    def push(self, x: int) -> None:
        """
        Push element x to the back of queue.

        Time Complexity: O(1)
        """
        self.input_stack.append(x)

    def pop(self) -> int:
        """
        Removes the element from the front of queue and returns it.

        Time Complexity: O(1) amortized, O(n) worst case
        """
        self._move_input_to_output()
        return self.output_stack.pop()

    def peek(self) -> int:
        """
        Returns the element at the front of the queue.

        Time Complexity: O(1) amortized, O(n) worst case
        """
        self._move_input_to_output()
        return self.output_stack[-1]

    def empty(self) -> bool:
        """
        Returns whether the queue is empty.

        Time Complexity: O(1)
        """
        return len(self.input_stack) == 0 and len(self.output_stack) == 0

    def _move_input_to_output(self) -> None:
        """
        Move all elements from input_stack to output_stack if output_stack is empty.

        This ensures FIFO order for pop and peek operations.
        """
        if not self.output_stack:
            while self.input_stack:
                self.output_stack.append(self.input_stack.pop())


class MyQueueImmediate:
    """
    Alternative implementation with immediate transfer approach.

    Always maintains queue order by transferring elements on each operation.
    """

    def __init__(self):
        """Initialize the queue with two empty stacks."""
        self.stack1 = []
        self.stack2 = []

    def push(self, x: int) -> None:
        """
        Push element x to the back of queue.

        Time Complexity: O(n)
        """
        # Move all elements to stack2
        while self.stack1:
            self.stack2.append(self.stack1.pop())

        # Add new element to stack1
        self.stack1.append(x)

        # Move everything back to stack1
        while self.stack2:
            self.stack1.append(self.stack2.pop())

    def pop(self) -> int:
        """
        Removes the element from the front of queue and returns it.

        Time Complexity: O(1)
        """
        return self.stack1.pop()

    def peek(self) -> int:
        """
        Returns the element at the front of the queue.

        Time Complexity: O(1)
        """
        return self.stack1[-1]

    def empty(self) -> bool:
        """
        Returns whether the queue is empty.

        Time Complexity: O(1)
        """
        return len(self.stack1) == 0


def main():
    """Test the MyQueue implementations with example operations."""

    # Test case 1: Basic operations
    print("=== Test Case 1: Amortized O(1) Implementation ===")
    queue1 = MyQueue()

    operations = [
        ("push", 1),
        ("push", 2),
        ("peek", None),
        ("pop", None),
        ("empty", None),
        ("push", 3),
        ("pop", None),
        ("pop", None),
        ("empty", None),
    ]

    expected_results = [None, None, 1, 1, False, None, 2, 3, True]

    for i, (op, arg) in enumerate(operations):
        if op == "push":
            result = queue1.push(arg)
            print(f"Operation: {op}({arg}) -> {result}")
        elif op == "pop":
            result = queue1.pop()
            print(f"Operation: {op}() -> {result}")
        elif op == "peek":
            result = queue1.peek()
            print(f"Operation: {op}() -> {result}")
        elif op == "empty":
            result = queue1.empty()
            print(f"Operation: {op}() -> {result}")

        expected = expected_results[i]
        if expected is not None:
            status = "✓" if result == expected else "✗"
            print(f"  {status} Expected: {expected}, Got: {result}")

    print("\n=== Test Case 2: Immediate Transfer Implementation ===")
    queue2 = MyQueueImmediate()

    for i, (op, arg) in enumerate(operations):
        if op == "push":
            result = queue2.push(arg)
            print(f"Operation: {op}({arg}) -> {result}")
        elif op == "pop":
            result = queue2.pop()
            print(f"Operation: {op}() -> {result}")
        elif op == "peek":
            result = queue2.peek()
            print(f"Operation: {op}() -> {result}")
        elif op == "empty":
            result = queue2.empty()
            print(f"Operation: {op}() -> {result}")

        expected = expected_results[i]
        if expected is not None:
            status = "✓" if result == expected else "✗"
            print(f"  {status} Expected: {expected}, Got: {result}")


if __name__ == "__main__":
    main()