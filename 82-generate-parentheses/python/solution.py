from typing import List


class Solution:
    def generateParenthesis(self, n: int) -> List[str]:
        """
        Generate all valid parentheses combinations using backtracking.

        Time Complexity: O(4^n / √n) - Catalan number
        Space Complexity: O(n) - recursion depth
        """
        result = []

        def backtrack(current: str, open_count: int, close_count: int) -> None:
            # Base case: we've used all n pairs
            if len(current) == 2 * n:
                result.append(current)
                return

            # Add opening parenthesis if we haven't used all n
            if open_count < n:
                backtrack(current + "(", open_count + 1, close_count)

            # Add closing parenthesis if it doesn't exceed opening ones
            if close_count < open_count:
                backtrack(current + ")", open_count, close_count + 1)

        backtrack("", 0, 0)
        return result

    def generateParenthesisDP(self, n: int) -> List[str]:
        """
        Generate parentheses using dynamic programming.

        Time Complexity: O(4^n / √n)
        Space Complexity: O(4^n / √n)
        """
        if n == 0:
            return [""]

        # dp[i] contains all valid combinations for i pairs
        dp = [[] for _ in range(n + 1)]
        dp[0] = [""]

        for i in range(1, n + 1):
            for j in range(i):
                # For i pairs, we can have j pairs inside first parenthesis
                # and (i-1-j) pairs after the first parenthesis pair
                for left in dp[j]:
                    for right in dp[i - 1 - j]:
                        dp[i].append(f"({left}){right}")

        return dp[n]

    def generateParenthesisIterative(self, n: int) -> List[str]:
        """
        Generate parentheses using iterative approach with stack.

        Time Complexity: O(4^n / √n)
        Space Complexity: O(4^n / √n)
        """
        if n == 0:
            return [""]

        result = []
        # Stack contains tuples of (current_string, open_count, close_count)
        stack = [("", 0, 0)]

        while stack:
            current, open_count, close_count = stack.pop()

            # If we've reached the target length
            if len(current) == 2 * n:
                result.append(current)
                continue

            # Add opening parenthesis if possible
            if open_count < n:
                stack.append((current + "(", open_count + 1, close_count))

            # Add closing parenthesis if possible
            if close_count < open_count:
                stack.append((current + ")", open_count, close_count + 1))

        return result


def test_generate_parentheses():
    """Test the generate parentheses solutions."""
    solution = Solution()

    # Test cases
    test_cases = [
        (1, ["()"]),
        (2, ["(())", "()()"]),
        (3, ["((()))", "(()())", "(())()", "()(())", "()()()"]),
    ]

    for i, (n, expected) in enumerate(test_cases):
        result1 = solution.generateParenthesis(n)
        result2 = solution.generateParenthesisDP(n)
        result3 = solution.generateParenthesisIterative(n)

        # Sort for comparison since order might differ
        result1_sorted = sorted(result1)
        result2_sorted = sorted(result2)
        result3_sorted = sorted(result3)
        expected_sorted = sorted(expected)

        print(f"Test {i+1}: n = {n}")
        print(f"  Expected: {expected_sorted}")
        print(f"  Backtracking: {result1_sorted}")
        print(f"  Dynamic Programming: {result2_sorted}")
        print(f"  Iterative: {result3_sorted}")
        print(f"  All correct: {result1_sorted == expected_sorted and result2_sorted == expected_sorted and result3_sorted == expected_sorted}")
        print()


def test_edge_cases():
    """Test edge cases for generate parentheses."""
    solution = Solution()

    # n = 0 (edge case)
    result0 = solution.generateParenthesis(0)
    print(f"n=0: {result0} (should be empty)")

    # n = 1
    result1 = solution.generateParenthesis(1)
    print(f"n=1: {result1}")

    # Verify all results are valid
    def is_valid_parentheses(s: str) -> bool:
        """Check if a string has valid parentheses."""
        count = 0
        for char in s:
            if char == '(':
                count += 1
            elif char == ')':
                count -= 1
                if count < 0:
                    return False
        return count == 0

    # Test validity for n = 4
    result4 = solution.generateParenthesis(4)
    all_valid = all(is_valid_parentheses(s) for s in result4)
    print(f"n=4: Generated {len(result4)} combinations, all valid: {all_valid}")

    # Check Catalan numbers
    catalan_numbers = [1, 1, 2, 5, 14, 42, 132, 429]  # C_0 to C_7
    for n in range(1, 6):
        result = solution.generateParenthesis(n)
        expected_count = catalan_numbers[n]
        print(f"n={n}: Generated {len(result)}, expected {expected_count}, correct: {len(result) == expected_count}")


def test_performance():
    """Test performance for larger inputs."""
    solution = Solution()

    import time

    for n in [5, 6, 7]:
        start_time = time.time()
        result = solution.generateParenthesis(n)
        end_time = time.time()

        print(f"n={n}: Generated {len(result)} combinations in {end_time - start_time:.4f} seconds")


if __name__ == "__main__":
    test_generate_parentheses()
    test_edge_cases()
    test_performance()