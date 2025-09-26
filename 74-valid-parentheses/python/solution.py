def is_valid_stack(s: str) -> bool:
    """
    Check if parentheses are valid using stack approach.

    Args:
        s: String containing parentheses

    Returns:
        True if parentheses are valid, False otherwise

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    # Stack to track opening brackets
    stack = []

    # Mapping of closing to opening brackets
    mapping = {')': '(', '}': '{', ']': '['}

    for char in s:
        if char in mapping:  # Closing bracket
            # Pop from stack if not empty, otherwise use dummy value
            top_element = stack.pop() if stack else '#'

            # Check if the popped opening bracket matches
            if mapping[char] != top_element:
                return False
        else:  # Opening bracket
            stack.append(char)

    # Valid if stack is empty (all brackets matched)
    return not stack


def is_valid_optimized(s: str) -> bool:
    """
    Optimized stack approach with early termination.

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    # Early termination for odd length strings
    if len(s) % 2 == 1:
        return False

    stack = []
    opening = set(['(', '[', '{'])
    mapping = {')': '(', '}': '{', ']': '['}

    for char in s:
        if char in opening:
            stack.append(char)
        elif char in mapping:
            if not stack or stack.pop() != mapping[char]:
                return False
        # Skip any other characters (though problem states only brackets)

    return len(stack) == 0


def is_valid_replacement(s: str) -> bool:
    """
    Alternative approach using string replacement (less efficient).

    Time Complexity: O(n²) in worst case
    Space Complexity: O(n)
    """
    # Keep replacing valid pairs until no more changes
    while True:
        original_length = len(s)
        s = s.replace('()', '')
        s = s.replace('[]', '')
        s = s.replace('{}', '')

        # If no replacements were made, break
        if len(s) == original_length:
            break

    # Valid if string is empty
    return len(s) == 0


def is_valid_counter(s: str) -> bool:
    """
    Counter-based approach (only works for single type of brackets).
    This is included for educational purposes but doesn't handle mixed types correctly.

    Time Complexity: O(n)
    Space Complexity: O(1)
    """
    # This approach only works correctly for strings with one type of bracket
    # Left as an example of why stack is necessary for mixed brackets

    counter = 0
    for char in s:
        if char in '([{':
            counter += 1
        elif char in ')]}':
            counter -= 1
            if counter < 0:  # More closing than opening so far
                return False

    return counter == 0


def test_is_valid():
    """Test cases for is_valid functions."""

    test_cases = [
        ("()", True),
        ("()[]{}", True),
        ("(]", False),
        ("([)]", False),
        ("{[]}", True),
        ("", True),
        ("((", False),
        ("))", False),
        ("(())", True),
        ("([{}])", True),
        ("([{]})", False),
        ("((()))", True),
        ("()[]{}()", True),
        ("([)]", False),
    ]

    for s, expected in test_cases:
        # Test stack approach
        result1 = is_valid_stack(s)
        assert result1 == expected, f"Stack approach failed for '{s}': got {result1}, expected {expected}"

        # Test optimized approach
        result2 = is_valid_optimized(s)
        assert result2 == expected, f"Optimized approach failed for '{s}': got {result2}, expected {expected}"

        # Test replacement approach
        result3 = is_valid_replacement(s)
        assert result3 == expected, f"Replacement approach failed for '{s}': got {result3}, expected {expected}"

        # Note: Counter approach will only work correctly for some cases
        # So we don't test it against all cases

    print("All test cases passed!")


if __name__ == "__main__":
    test_is_valid()