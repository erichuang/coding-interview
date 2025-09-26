def climb_stairs(n: int) -> int:
    """
    Calculate number of ways to climb n stairs (can climb 1 or 2 steps at a time).

    Optimal iterative approach using constant space.

    Args:
        n: Number of steps in the staircase

    Returns:
        Number of distinct ways to reach the top

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if n <= 2:
        return n

    # Only need to track last two values (like Fibonacci)
    prev2 = 1  # ways(1)
    prev1 = 2  # ways(2)

    for i in range(3, n + 1):
        current = prev1 + prev2
        prev2 = prev1
        prev1 = current

    return prev1


def climb_stairs_memoization(n: int) -> int:
    """
    Top-down dynamic programming approach with memoization.

    Time Complexity: O(n)
    Space Complexity: O(n) for memoization and recursion stack
    """
    memo = {}

    def dp(steps: int) -> int:
        """Helper function for memoized recursion."""
        if steps in memo:
            return memo[steps]

        if steps <= 2:
            return steps

        memo[steps] = dp(steps - 1) + dp(steps - 2)
        return memo[steps]

    return dp(n)


def climb_stairs_dp_array(n: int) -> int:
    """
    Bottom-up dynamic programming using array.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if n <= 2:
        return n

    dp = [0] * (n + 1)
    dp[1] = 1
    dp[2] = 2

    for i in range(3, n + 1):
        dp[i] = dp[i - 1] + dp[i - 2]

    return dp[n]


def climb_stairs_matrix_exponentiation(n: int) -> int:
    """
    Advanced approach using matrix exponentiation for O(log n) time.

    Useful when n is very large.

    Time Complexity: O(log n)
    Space Complexity: O(1)
    """
    if n <= 2:
        return n

    def matrix_multiply(A, B):
        """Multiply two 2x2 matrices."""
        return [
            [A[0][0] * B[0][0] + A[0][1] * B[1][0], A[0][0] * B[0][1] + A[0][1] * B[1][1]],
            [A[1][0] * B[0][0] + A[1][1] * B[1][0], A[1][0] * B[0][1] + A[1][1] * B[1][1]]
        ]

    def matrix_power(matrix, power):
        """Calculate matrix^power using binary exponentiation."""
        if power == 1:
            return matrix

        if power % 2 == 0:
            half = matrix_power(matrix, power // 2)
            return matrix_multiply(half, half)
        else:
            return matrix_multiply(matrix, matrix_power(matrix, power - 1))

    # Base transformation matrix [[1,1],[1,0]]
    # When raised to power (n-1), gives us [[F(n),F(n-1)],[F(n-1),F(n-2)]]
    base_matrix = [[1, 1], [1, 0]]
    result_matrix = matrix_power(base_matrix, n - 1)

    # F(n) = result_matrix[0][0] * F(2) + result_matrix[0][1] * F(1)
    #      = result_matrix[0][0] * 2 + result_matrix[0][1] * 1
    return result_matrix[0][0] * 2 + result_matrix[0][1] * 1


def climb_stairs_recursive(n: int) -> int:
    """
    Naive recursive approach (for educational purposes).

    Time Complexity: O(2^n) - exponential
    Space Complexity: O(n) - recursion stack
    """
    if n <= 2:
        return n

    return climb_stairs_recursive(n - 1) + climb_stairs_recursive(n - 2)


# Test cases
if __name__ == "__main__":
    test_cases = [
        (1, 1),
        (2, 2),
        (3, 3),
        (4, 5),
        (5, 8),
        (6, 13),
        (10, 89),
        (20, 10946),
    ]

    for n, expected in test_cases:
        result1 = climb_stairs(n)
        result2 = climb_stairs_memoization(n)
        result3 = climb_stairs_dp_array(n)
        result4 = climb_stairs_matrix_exponentiation(n)

        print(f"n = {n}")
        print(f"Iterative: {result1}")
        print(f"Memoization: {result2}")
        print(f"DP Array: {result3}")
        print(f"Matrix Exp: {result4}")
        print(f"Expected: {expected}")

        # Only test recursive for small values due to exponential time
        if n <= 10:
            result5 = climb_stairs_recursive(n)
            print(f"Recursive: {result5}")
            assert result5 == expected

        assert (result1 == expected and result2 == expected and
                result3 == expected and result4 == expected)
        print("✓ Passed\n")