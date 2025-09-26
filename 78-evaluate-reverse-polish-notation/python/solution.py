from typing import List


class Solution:
    def evalRPN(self, tokens: List[str]) -> int:
        """
        Evaluate Reverse Polish Notation using a stack.

        Time Complexity: O(n)
        Space Complexity: O(n)
        """
        stack = []
        operators = {'+', '-', '*', '/'}

        for token in tokens:
            if token in operators:
                # Pop two operands (second operand first, then first operand)
                second = stack.pop()
                first = stack.pop()

                # Apply operation
                result = 0
                if token == '+':
                    result = first + second
                elif token == '-':
                    result = first - second
                elif token == '*':
                    result = first * second
                elif token == '/':
                    # Division should truncate toward zero
                    result = int(first / second)

                stack.append(result)
            else:
                # Token is a number, push to stack
                stack.append(int(token))

        # Final result is the only element left in stack
        return stack[0]

    def evalRPNAlternative(self, tokens: List[str]) -> int:
        """
        Alternative implementation using operator mapping.

        Time Complexity: O(n)
        Space Complexity: O(n)
        """
        stack = []

        # Define operations as lambdas
        operations = {
            '+': lambda a, b: a + b,
            '-': lambda a, b: a - b,
            '*': lambda a, b: a * b,
            '/': lambda a, b: int(a / b),  # Truncate toward zero
        }

        for token in tokens:
            if token in operations:
                second = stack.pop()
                first = stack.pop()
                result = operations[token](first, second)
                stack.append(result)
            else:
                stack.append(int(token))

        return stack[0]


def test_evaluate_rpn():
    """Test the RPN evaluation solutions."""
    solution = Solution()

    # Test cases
    test_cases = [
        (["2", "1", "+", "3", "*"], 9),
        (["4", "13", "5", "/", "+"], 6),
        (["10", "6", "9", "3", "+", "-11", "*", "/", "*", "17", "+", "5", "+"], 22),
        (["4", "3", "-"], 1),
        (["15", "7", "1", "1", "+", "/", "/", "3", "*", "2", "1", "1", "+", "+", "-"], 5),
        (["3", "11", "+", "5", "-"], 9),
        (["18"], 18),
        (["2", "3", "+"], 5),
        (["6", "-132", "/"], 0),  # 6 / -132 = 0 (truncated toward zero)
    ]

    for i, (tokens, expected) in enumerate(test_cases):
        result1 = solution.evalRPN(tokens.copy())
        result2 = solution.evalRPNAlternative(tokens.copy())

        print(f"Test {i+1}: tokens = {tokens}")
        print(f"  Expected: {expected}")
        print(f"  Standard solution: {result1}")
        print(f"  Alternative solution: {result2}")
        print(f"  Both correct: {result1 == expected and result2 == expected}")
        print()


def test_edge_cases():
    """Test edge cases for RPN evaluation."""
    solution = Solution()

    # Single number
    assert solution.evalRPN(["42"]) == 42

    # Simple operations
    assert solution.evalRPN(["1", "2", "+"]) == 3
    assert solution.evalRPN(["5", "3", "-"]) == 2
    assert solution.evalRPN(["4", "5", "*"]) == 20
    assert solution.evalRPN(["6", "2", "/"]) == 3

    # Division truncating toward zero
    assert solution.evalRPN(["5", "-3", "/"]) == -1  # 5 / -3 = -1.67 -> -1
    assert solution.evalRPN(["-5", "3", "/"]) == -1  # -5 / 3 = -1.67 -> -1

    # Negative numbers
    assert solution.evalRPN(["-1", "2", "+"]) == 1
    assert solution.evalRPN(["1", "-2", "*"]) == -2

    print("All edge cases passed!")


def test_complex_expressions():
    """Test more complex RPN expressions."""
    solution = Solution()

    # Test mathematical expression equivalents
    # (1 + 2) * (3 + 4) = 21
    # RPN: 1 2 + 3 4 + *
    assert solution.evalRPN(["1", "2", "+", "3", "4", "+", "*"]) == 21

    # (5 - 3) / (2 + 1) = 0 (truncated)
    # RPN: 5 3 - 2 1 + /
    assert solution.evalRPN(["5", "3", "-", "2", "1", "+", "/"]) == 0

    # 2 * 3 + 4 * 5 = 26
    # RPN: 2 3 * 4 5 * +
    assert solution.evalRPN(["2", "3", "*", "4", "5", "*", "+"]) == 26

    print("All complex expression tests passed!")


if __name__ == "__main__":
    test_evaluate_rpn()
    test_edge_cases()
    test_complex_expressions()