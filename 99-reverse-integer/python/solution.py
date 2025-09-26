"""
Reverse Integer - Mathematical Problem with Overflow Detection

Problem: Reverse digits of a 32-bit signed integer, return 0 if overflow occurs.

Key challenges:
1. Handle negative numbers correctly
2. Detect overflow before it happens
3. Don't use 64-bit integers

Time Complexity: O(log x) - Number of digits
Space Complexity: O(1) - Constant extra space
"""


def reverse_integer(x: int) -> int:
    """
    Reverse integer with overflow detection.
    
    Args:
        x: 32-bit signed integer to reverse
        
    Returns:
        Reversed integer, or 0 if overflow would occur
    """
    INT_MAX = 2**31 - 1  # 2147483647
    INT_MIN = -2**31     # -2147483648
    
    result = 0
    sign = 1 if x >= 0 else -1
    x = abs(x)
    
    while x != 0:
        digit = x % 10
        x //= 10
        
        # Check for overflow before adding the digit
        if result > (INT_MAX - digit) // 10:
            return 0
        
        result = result * 10 + digit
    
    result *= sign
    
    # Final bounds check
    if result < INT_MIN or result > INT_MAX:
        return 0
    
    return result


def reverse_integer_alternative(x: int) -> int:
    """
    Alternative implementation with explicit overflow checking.
    
    Args:
        x: 32-bit signed integer to reverse
        
    Returns:
        Reversed integer, or 0 if overflow would occur
    """
    INT_MAX = 2**31 - 1
    INT_MIN = -2**31
    
    result = 0
    
    while x != 0:
        # Handle negative numbers by preserving sign through division
        if x > 0:
            digit = x % 10
            x //= 10
        else:
            digit = -((-x) % 10)  # Preserve negative sign
            x = -((-x) // 10)
        
        # Check overflow before multiplication
        if result > INT_MAX // 10 or (result == INT_MAX // 10 and digit > INT_MAX % 10):
            return 0
        if result < INT_MIN // 10 or (result == INT_MIN // 10 and digit < INT_MIN % 10):
            return 0
        
        result = result * 10 + digit
    
    return result


def reverse_integer_string_method(x: int) -> int:
    """
    String-based approach for comparison (not recommended for this problem).
    
    Args:
        x: 32-bit signed integer to reverse
        
    Returns:
        Reversed integer, or 0 if overflow would occur
    """
    INT_MAX = 2**31 - 1
    INT_MIN = -2**31
    
    sign = 1 if x >= 0 else -1
    reversed_str = str(abs(x))[::-1]
    result = sign * int(reversed_str)
    
    if result < INT_MIN or result > INT_MAX:
        return 0
    
    return result


# Test cases
def test_reverse_integer():
    """Test reverse integer functions with various test cases."""
    
    test_cases = [
        (123, 321),
        (-123, -321),
        (120, 21),
        (0, 0),
        (1534236469, 0),  # Overflow case
        (-2147483648, 0),  # Overflow case when reversed
        (1463847412, 2147483641),
        (-1463847412, -2147483641),
        (7, 7),
        (-7, -7),
        (1000, 1),
        (-1000, -1),
    ]
    
    functions = [
        ("Main Method", reverse_integer),
        ("Alternative", reverse_integer_alternative),
        ("String Method", reverse_integer_string_method),
    ]
    
    for x, expected in test_cases:
        print(f"Input: {x}")
        print(f"Expected: {expected}")
        
        all_pass = True
        for name, func in functions:
            result = func(x)
            print(f"Got ({name}): {result}")
            if result != expected:
                all_pass = False
        
        print(f"Pass: {all_pass}")
        print()


def demonstrate_overflow_detection():
    """Demonstrate overflow detection step by step."""
    print("Overflow Detection Demonstration:")
    print("=" * 50)
    
    INT_MAX = 2**31 - 1
    print(f"INT_MAX = {INT_MAX}")
    print(f"INT_MAX // 10 = {INT_MAX // 10}")
    print(f"INT_MAX % 10 = {INT_MAX % 10}")
    print()
    
    # Example that would overflow
    x = 1534236469
    print(f"Reversing {x} (would become 9646324351):")
    
    result = 0
    step = 1
    
    while x != 0:
        digit = x % 10
        x //= 10
        
        print(f"Step {step}: digit={digit}, result={result}")
        
        # Check overflow before adding digit
        if result > (INT_MAX - digit) // 10:
            print(f"  Overflow detected! {result} > {(INT_MAX - digit) // 10}")
            print(f"  Would become: {result * 10 + digit} > {INT_MAX}")
            break
        
        result = result * 10 + digit
        print(f"  New result: {result}")
        step += 1
    
    print()


if __name__ == "__main__":
    demonstrate_overflow_detection()
    test_reverse_integer()