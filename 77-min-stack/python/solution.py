from typing import List, Optional, Union


class MinStack:
    """
    Stack that supports retrieving minimum element in O(1) time using two stacks.

    Time Complexity: O(1) for all operations
    Space Complexity: O(n)
    """

    def __init__(self):
        """Initialize the MinStack object."""
        self.stack: List[int] = []  # Main stack to store all elements
        self.min_stack: List[int] = []  # Stack to store minimum elements    def push(self, val: int) -> None:
        """Push element val onto the stack."""
        self.stack.append(val)

        # Push to min_stack if it's empty or val is <= current minimum
        if not self.min_stack or val <= self.min_stack[-1]:
            self.min_stack.append(val)

    def pop(self) -> None:
        """Remove the element on the top of the stack."""
        if self.stack:
            popped = self.stack.pop()
            # If popped element was the minimum, remove it from min_stack too
            if self.min_stack and popped == self.min_stack[-1]:
                self.min_stack.pop()

    def top(self) -> int:
        """Get the top element of the stack."""
        if not self.stack:
            raise IndexError("Stack is empty")
        return self.stack[-1]

    def get_min(self) -> int:
        """Retrieve the minimum element in the stack."""
        if not self.min_stack:
            raise IndexError("Stack is empty")
        return self.min_stack[-1]
class MinStackPairs:
    """
    Alternative implementation using single stack with pairs.

    Time Complexity: O(1) for all operations
    Space Complexity: O(n) with overhead for pairs
    """

    def __init__(self):
        """Initialize the MinStack object."""
        self.stack = []  # Stack stores (value, current_min) pairs

    def push(self, val: int) -> None:
        """Push element val onto the stack."""
        # Current minimum is either val or the previous minimum
        current_min = val if not self.stack else min(val, self.stack[-1][1])
        self.stack.append((val, current_min))

    def pop(self) -> None:
        """Remove the element on the top of the stack."""
        if self.stack:
            self.stack.pop()

    def top(self) -> int:
        """Get the top element of the stack."""
        if not self.stack:
            raise IndexError("Stack is empty")
        return self.stack[-1][0]

    def get_min(self) -> int:
        """Retrieve the minimum element in the stack."""
        if not self.stack:
            raise IndexError("Stack is empty")
        return self.stack[-1][1]
class MinStackEncoded:
    """
    Space-optimized implementation using mathematical encoding.

    Time Complexity: O(1) for all operations
    Space Complexity: O(n) optimal
    """

    def __init__(self):
        """Initialize the MinStack object."""
        self.stack: List[int] = []
        self.min_val: Optional[int] = None

    def push(self, val: int) -> None:
        """Push element val onto the stack."""
        if not self.stack:
            self.stack.append(val)
            self.min_val = val
        else:
            if self.min_val is not None and val >= self.min_val:
                self.stack.append(val)
            else:
                # Encode: store 2*val - min_val to preserve previous min
                if self.min_val is not None:
                    self.stack.append(2 * val - self.min_val)
                self.min_val = val

    def pop(self) -> None:
        """Remove the element on the top of the stack."""
        if self.stack:
            top = self.stack.pop()
            # If encoded value, restore previous minimum
            if self.min_val is not None and top < self.min_val:
                self.min_val = 2 * self.min_val - top

    def top(self) -> int:
        """Get the top element of the stack."""
        if not self.stack:
            raise IndexError("Stack is empty")

        top_val = self.stack[-1]
        # If encoded, return the actual minimum value
        if self.min_val is not None and top_val < self.min_val:
            return self.min_val
        else:
            return top_val    def get_min(self) -> int:
        """Retrieve the minimum element in the stack."""
        if self.min_val is None:
            raise IndexError("Stack is empty")
        return self.min_val


def test_min_stack():
    """Test cases for MinStack implementations."""

    def test_implementation(MinStackClass):
        """Test a specific MinStack implementation."""
        # Test case 1: Basic operations
        min_stack = MinStackClass()
        min_stack.push(-2)
        min_stack.push(0)
        min_stack.push(-3)

        assert min_stack.get_min() == -3
        min_stack.pop()
        assert min_stack.top() == 0
        assert min_stack.get_min() == -2

        # Test case 2: Duplicate minimums
        min_stack2 = MinStackClass()
        min_stack2.push(1)
        min_stack2.push(1)
        min_stack2.push(1)
        assert min_stack2.get_min() == 1
        min_stack2.pop()
        assert min_stack2.get_min() == 1

        # Test case 3: Decreasing sequence
        min_stack3 = MinStackClass()
        min_stack3.push(5)
        min_stack3.push(3)
        min_stack3.push(1)
        assert min_stack3.get_min() == 1
        min_stack3.pop()
        assert min_stack3.get_min() == 3
        min_stack3.pop()
        assert min_stack3.get_min() == 5

    # Test all implementations
    test_implementation(MinStack)
    test_implementation(MinStackPairs)
    test_implementation(MinStackEncoded)

    print("All test cases passed!")


if __name__ == "__main__":
    test_min_stack()