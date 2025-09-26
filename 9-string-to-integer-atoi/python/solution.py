def my_atoi(s: str) -> int:
    """
    Convert string to 32-bit signed integer.

    Args:
        s: Input string

    Returns:
        32-bit signed integer

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    INT_MAX = 2**31 - 1
    INT_MIN = -2**31

    # Step 1: Skip leading whitespace
    i = 0
    while i < len(s) and s[i] == ' ':
        i += 1

    if i == len(s):
        return 0

    # Step 2: Check sign
    sign = 1
    if s[i] == '-':
        sign = -1
        i += 1
    elif s[i] == '+':
        i += 1

    # Step 3: Read digits and build number
    result = 0
    while i < len(s) and s[i].isdigit():
        digit = int(s[i])

        # Check for overflow before adding digit
        if result > (INT_MAX - digit) // 10:
            return INT_MAX if sign == 1 else INT_MIN

        result = result * 10 + digit
        i += 1

    return sign * result


def test_my_atoi():
    """Test cases for my_atoi function."""

    assert my_atoi("42") == 42
    assert my_atoi("   -42") == -42
    assert my_atoi("4193 with words") == 4193
    assert my_atoi("words and 987") == 0
    assert my_atoi("-91283472332") == -2147483648  # INT_MIN
    assert my_atoi("91283472332") == 2147483647    # INT_MAX
    assert my_atoi("") == 0
    assert my_atoi("   ") == 0
    assert my_atoi("+1") == 1

    print("All test cases passed!")


if __name__ == "__main__":
    test_my_atoi()