from collections import deque
from typing import Optional


class MyStack:
    """
    Implement Stack using Queues with transfer on push approach.

    Uses two queues where one maintains the stack order by transferring
    elements on each push operation.
    """

    def __init__(self):
        """Initialize the stack with two empty queues."""
        self.main_queue = deque()
        self.aux_queue = deque()

    def push(self, x: int) -> None:
        """
        Push element x onto stack.

        Time Complexity: O(n)
        """
        # Add new element to auxiliary queue
        self.aux_queue.append(x)

        # Transfer all elements from main queue to auxiliary queue
        while self.main_queue:
            self.aux_queue.append(self.main_queue.popleft())

        # Swap the queues
        self.main_queue, self.aux_queue = self.aux_queue, self.main_queue

    def pop(self) -> int:
        """
        Removes the element on top of the stack and returns it.

        Time Complexity: O(1)
        """
        return self.main_queue.popleft()

    def top(self) -> int:
        """
        Returns the element on top of the stack.

        Time Complexity: O(1)
        """
        return self.main_queue[0]

    def empty(self) -> bool:
        """
        Returns whether the stack is empty.

        Time Complexity: O(1)
        """
        return len(self.main_queue) == 0


class MyStackTransferOnPop:
    """
    Alternative implementation with transfer on pop approach.

    Elements are added normally, but transfer happens during pop/top operations.
    """

    def __init__(self):
        """Initialize the stack with two empty queues."""
        self.main_queue = deque()
        self.aux_queue = deque()

    def push(self, x: int) -> None:
        """
        Push element x onto stack.

        Time Complexity: O(1)
        """
        self.main_queue.append(x)

    def pop(self) -> int:
        """
        Removes the element on top of the stack and returns it.

        Time Complexity: O(n)
        """
        # Transfer all elements except the last one to auxiliary queue
        while len(self.main_queue) > 1:
            self.aux_queue.append(self.main_queue.popleft())

        # Pop the last element (top of stack)
        result = self.main_queue.popleft()

        # Swap the queues
        self.main_queue, self.aux_queue = self.aux_queue, self.main_queue

        return result

    def top(self) -> int:
        """
        Returns the element on top of the stack.

        Time Complexity: O(n)
        """
        # Transfer all elements except the last one to auxiliary queue
        while len(self.main_queue) > 1:
            self.aux_queue.append(self.main_queue.popleft())

        # Peek the last element (top of stack)
        result = self.main_queue[0]

        # Transfer the last element to auxiliary queue as well
        self.aux_queue.append(self.main_queue.popleft())

        # Swap the queues
        self.main_queue, self.aux_queue = self.aux_queue, self.main_queue

        return result

    def empty(self) -> bool:
        """
        Returns whether the stack is empty.

        Time Complexity: O(1)
        """
        return len(self.main_queue) == 0


class MyStackSingleQueue:
    """
    Single queue implementation (follow-up).

    Uses rotation to maintain stack order with only one queue.
    """

    def __init__(self):
        """Initialize the stack with one empty queue."""
        self.queue = deque()

    def push(self, x: int) -> None:
        """
        Push element x onto stack.

        Time Complexity: O(n)
        """
        size = len(self.queue)
        self.queue.append(x)

        # Rotate the queue to bring new element to front
        for _ in range(size):
            self.queue.append(self.queue.popleft())

    def pop(self) -> int:
        """
        Removes the element on top of the stack and returns it.

        Time Complexity: O(1)
        """
        return self.queue.popleft()

    def top(self) -> int:
        """
        Returns the element on top of the stack.

        Time Complexity: O(1)
        """
        return self.queue[0]

    def empty(self) -> bool:
        """
        Returns whether the stack is empty.

        Time Complexity: O(1)
        """
        return len(self.queue) == 0


def main():
    """Test the MyStack implementations with example operations."""

    implementations = [
        ("Transfer on Push", MyStack),
        ("Transfer on Pop", MyStackTransferOnPop),
        ("Single Queue", MyStackSingleQueue),
    ]

    operations = [
        ("push", 1),
        ("push", 2),
        ("top", None),
        ("pop", None),
        ("empty", None),
        ("push", 3),
        ("push", 4),
        ("pop", None),
        ("top", None),
        ("pop", None),
        ("empty", None),
    ]

    expected_results = [None, None, 2, 2, False, None, None, 4, 3, 3, True]

    for impl_name, impl_class in implementations:
        print(f"=== {impl_name} Implementation ===")
        stack = impl_class()

        for i, (op, arg) in enumerate(operations):
            if op == "push":
                result = stack.push(arg)
                print(f"Operation: {op}({arg}) -> {result}")
            elif op == "pop":
                result = stack.pop()
                print(f"Operation: {op}() -> {result}")
            elif op == "top":
                result = stack.top()
                print(f"Operation: {op}() -> {result}")
            elif op == "empty":
                result = stack.empty()
                print(f"Operation: {op}() -> {result}")

            expected = expected_results[i]
            if expected is not None:
                status = "✓" if result == expected else "✗"
                print(f"  {status} Expected: {expected}, Got: {result}")

        print()


if __name__ == "__main__":
    main()