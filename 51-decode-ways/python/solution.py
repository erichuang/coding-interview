def numDecodings(s: str) -> int:
    """
    Count number of ways to decode a numeric string.

    Dynamic Programming approach - bottom-up.

    Args:
        s: String containing only digits

    Returns:
        Number of ways to decode the string

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not s or s[0] == '0':
        return 0

    n = len(s)
    # dp[i] represents number of ways to decode s[0:i]
    dp = [0] * (n + 1)

    # Base cases
    dp[0] = 1  # Empty string has one way to decode
    dp[1] = 1  # First character is valid (checked above)

    for i in range(2, n + 1):
        # Check single digit (current character)
        if s[i-1] != '0':
            dp[i] += dp[i-1]

        # Check two digits (previous and current character)
        two_digit = int(s[i-2:i])
        if 10 <= two_digit <= 26:
            dp[i] += dp[i-2]

    return dp[n]


def numDecodings_space_optimized(s: str) -> int:
    """
    Space-optimized version using only two variables.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not s or s[0] == '0':
        return 0

    n = len(s)
    if n == 1:
        return 1

    # Only need previous two values
    prev2 = 1  # dp[0] - empty string
    prev1 = 1  # dp[1] - first character

    for i in range(2, n + 1):
        current = 0

        # Check single digit
        if s[i-1] != '0':
            current += prev1

        # Check two digits
        two_digit = int(s[i-2:i])
        if 10 <= two_digit <= 26:
            current += prev2

        # Update for next iteration
        prev2 = prev1
        prev1 = current

    return prev1


def numDecodings_recursive_memo(s: str) -> int:
    """
    Top-down recursive approach with memoization.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if not s:
        return 0

    memo = {}

    def decode_from(index: int) -> int:
        """
        Calculate number of ways to decode from index onwards.

        Args:
            index: Starting position in string

        Returns:
            Number of ways to decode substring s[index:]
        """
        # Base case: reached end of string
        if index == len(s):
            return 1

        # Invalid: leading zero
        if s[index] == '0':
            return 0

        # Check memoization
        if index in memo:
            return memo[index]

        # Try single digit decoding
        ways = decode_from(index + 1)

        # Try two digit decoding if possible
        if index + 1 < len(s):
            two_digit = int(s[index:index + 2])
            if 10 <= two_digit <= 26:
                ways += decode_from(index + 2)

        memo[index] = ways
        return ways

    return decode_from(0)


def numDecodings_iterative(s: str) -> int:
    """
    Iterative approach without recursion.

    Similar to Fibonacci but with conditions.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    if not s or s[0] == '0':
        return 0

    n = len(s)
    if n == 1:
        return 1

    # Initialize for first two positions
    first = 1   # Ways to decode s[0:1]

    # Ways to decode s[0:2]
    if s[1] != '0':
        second = 1
    else:
        second = 0

    two_digit = int(s[0:2])
    if 10 <= two_digit <= 26:
        second += 1

    if n == 2:
        return second

    # Process remaining characters
    for i in range(2, n):
        current = 0

        # Single digit
        if s[i] != '0':
            current += second

        # Two digits
        two_digit = int(s[i-1:i+1])
        if 10 <= two_digit <= 26:
            current += first

        # Update for next iteration
        first = second
        second = current

    return second


def numDecodings_with_actual_decodings(s: str) -> tuple:
    """
    Return both count and all possible decodings.

    Returns:
        Tuple of (count, list_of_all_decodings)
    """
    if not s or s[0] == '0':
        return 0, []

    def generate_decodings(index: int) -> list:
        """Generate all possible decodings from index onwards."""
        if index == len(s):
            return [""]

        if s[index] == '0':
            return []

        result = []

        # Single digit decoding
        single_digit = int(s[index])
        letter = chr(ord('A') + single_digit - 1)
        for suffix in generate_decodings(index + 1):
            result.append(letter + suffix)

        # Two digit decoding
        if index + 1 < len(s):
            two_digit = int(s[index:index + 2])
            if 10 <= two_digit <= 26:
                letter = chr(ord('A') + two_digit - 1)
                for suffix in generate_decodings(index + 2):
                    result.append(letter + suffix)

        return result

    all_decodings = generate_decodings(0)
    return len(all_decodings), all_decodings


def is_valid_encoding(encoding: str) -> bool:
    """
    Check if an encoding string is valid.

    Args:
        encoding: String of digits

    Returns:
        True if the encoding can be decoded validly
    """
    return numDecodings(encoding) > 0


def count_decodings_with_constraints(s: str, forbidden_letters: set) -> int:
    """
    Extension: Count decodings excluding certain forbidden letters.

    Args:
        s: Input string
        forbidden_letters: Set of letters that cannot appear in decoding

    Returns:
        Number of valid decodings without forbidden letters
    """
    if not s or s[0] == '0':
        return 0

    def decode_from(index: int) -> int:
        if index == len(s):
            return 1

        if s[index] == '0':
            return 0

        ways = 0

        # Single digit
        single_digit = int(s[index])
        letter = chr(ord('A') + single_digit - 1)
        if letter not in forbidden_letters:
            ways += decode_from(index + 1)

        # Two digits
        if index + 1 < len(s):
            two_digit = int(s[index:index + 2])
            if 10 <= two_digit <= 26:
                letter = chr(ord('A') + two_digit - 1)
                if letter not in forbidden_letters:
                    ways += decode_from(index + 2)

        return ways

    return decode_from(0)


def decode_with_wildcards(s: str) -> int:
    """
    Extension: Handle wildcards ('*') which can represent any digit 1-9.

    Args:
        s: String containing digits and '*'

    Returns:
        Number of ways to decode considering wildcards
    """
    MOD = 10**9 + 7

    if not s:
        return 0

    n = len(s)
    dp = [0] * (n + 1)
    dp[0] = 1

    # Handle first character
    if s[0] == '*':
        dp[1] = 9  # Can be any digit 1-9
    elif s[0] != '0':
        dp[1] = 1
    else:
        return 0  # Cannot start with '0'

    for i in range(2, n + 1):
        # Single character
        if s[i-1] == '*':
            dp[i] = (dp[i] + 9 * dp[i-1]) % MOD
        elif s[i-1] != '0':
            dp[i] = (dp[i] + dp[i-1]) % MOD

        # Two characters
        if s[i-2] == '*':
            if s[i-1] == '*':
                # ** can be 11-19, 21-26 = 15 combinations
                dp[i] = (dp[i] + 15 * dp[i-2]) % MOD
            elif '0' <= s[i-1] <= '6':
                # *0 to *6 can be 10-16, 20-26
                dp[i] = (dp[i] + 2 * dp[i-2]) % MOD
            else:
                # *7 to *9 can only be 17-19
                dp[i] = (dp[i] + dp[i-2]) % MOD
        elif s[i-2] == '1':
            if s[i-1] == '*':
                # 1* can be 11-19 = 9 combinations
                dp[i] = (dp[i] + 9 * dp[i-2]) % MOD
            else:
                # 10-19 are all valid
                dp[i] = (dp[i] + dp[i-2]) % MOD
        elif s[i-2] == '2':
            if s[i-1] == '*':
                # 2* can be 21-26 = 6 combinations
                dp[i] = (dp[i] + 6 * dp[i-2]) % MOD
            elif '0' <= s[i-1] <= '6':
                # 20-26 are valid
                dp[i] = (dp[i] + dp[i-2]) % MOD

    return dp[n]


# Test cases
if __name__ == "__main__":
    test_cases = [
        ("12", 2),      # "AB" (1,2) or "L" (12)
        ("226", 3),     # "BZ" (2,26), "VF" (22,6), "BBF" (2,2,6)
        ("06", 0),      # Invalid due to leading zero
        ("0", 0),       # Invalid
        ("10", 1),      # "J" (10)
        ("27", 1),      # "BG" (2,7) - 27 is invalid
        ("1", 1),       # "A" (1)
        ("11", 2),      # "AA" (1,1) or "K" (11)
        ("111", 3),     # "AAA" (1,1,1), "KA" (11,1), "AK" (1,11)
        ("1111", 5),    # Multiple combinations
        ("101", 1),     # "JA" (10,1)
        ("110", 1),     # "AJ" (1,10)
        ("230", 0),     # Invalid: 30 is not valid, 0 cannot be decoded alone
    ]

    for s, expected in test_cases:
        result1 = numDecodings(s)
        result2 = numDecodings_space_optimized(s)
        result3 = numDecodings_recursive_memo(s)
        result4 = numDecodings_iterative(s)

        print(f"String: '{s}'")
        print(f"DP: {result1}")
        print(f"Space-optimized: {result2}")
        print(f"Recursive+Memo: {result3}")
        print(f"Iterative: {result4}")
        print(f"Expected: {expected}")

        # Test with actual decodings
        count, decodings = numDecodings_with_actual_decodings(s)
        print(f"Actual decodings: {decodings}")
        print(f"Count from decodings: {count}")

        assert (result1 == expected and result2 == expected and
                result3 == expected and result4 == expected and
                count == expected)
        print("✓ Passed\n")

    # Test extensions
    print("Testing extensions:")

    # Test with forbidden letters
    test_str = "12"
    forbidden = {'A', 'L'}  # Forbid letters for 1 and 12
    constrained_count = count_decodings_with_constraints(test_str, forbidden)
    print(f"Decodings of '{test_str}' without {forbidden}: {constrained_count}")

    # Test with wildcards
    wildcard_tests = [
        ("*", 9),
        ("1*", 18),  # 11-19: 9 two-digit + 9 single-digit
        ("*1", 11),  # 11, 21 + 9 single-digit ways
    ]

    for wild_str, expected_wild in wildcard_tests:
        wild_result = decode_with_wildcards(wild_str)
        print(f"Wildcards '{wild_str}': {wild_result}, Expected: {expected_wild}")
        assert wild_result == expected_wild

    print("✓ All extensions passed")