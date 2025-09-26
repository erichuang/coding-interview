"""
Palindrome Number - Mathematical Problem

Problem: Determine if an integer is a palindrome without converting to string.

Multiple approaches:
1. String conversion (simple but uses extra space)
2. Full mathematical reversal
3. Half reversal (optimal)

Time Complexity: O(log n) - Number of digits
Space Complexity: O(1) - Mathematical approaches use constant space
"""


def is_palindrome_string(x: int) -> bool:
    """
    Check palindrome using string conversion.
    Simple but uses O(log n) extra space.
    
    Args:
        x: Integer to check
        
    Returns:
        True if x is palindrome, False otherwise
    """
    s = str(x)
    return s == s[::-1]


def is_palindrome_full_reverse(x: int) -> bool:
    """
    Check palindrome by fully reversing the number mathematically.
    
    Args:
        x: Integer to check
        
    Returns:
        True if x is palindrome, False otherwise
    """
    # Negative numbers are not palindromes
    if x < 0:
        return False
    
    original = x
    reversed_num = 0
    
    while x > 0:
        reversed_num = reversed_num * 10 + x % 10
        x //= 10
    
    return original == reversed_num


def is_palindrome_half_reverse(x: int) -> bool:
    """
    Optimal approach: only reverse half the digits.
    
    Key insight: We only need to reverse half the number and compare
    with the remaining half.
    
    Args:
        x: Integer to check
        
    Returns:
        True if x is palindrome, False otherwise
    """
    # Special cases
    if x < 0 or (x % 10 == 0 and x != 0):
        return False
    
    reversed_half = 0
    while x > reversed_half:
        reversed_half = reversed_half * 10 + x % 10
        x //= 10
    
    # For even number of digits: x == reversed_half
    # For odd number of digits: x == reversed_half // 10
    return x == reversed_half or x == reversed_half // 10


def is_palindrome_recursive(x: int) -> bool:
    """
    Recursive approach for educational purposes.
    
    Args:
        x: Integer to check
        
    Returns:
        True if x is palindrome, False otherwise
    """
    if x < 0:
        return False
    
    def get_digits(num):
        if num == 0:
            return 0
        return 1 + get_digits(num // 10)
    
    def check_palindrome(num, digits):
        if digits <= 1:
            return True
        
        # Get first and last digits
        first_digit = num // (10 ** (digits - 1))
        last_digit = num % 10
        
        if first_digit != last_digit:
            return False
        
        # Remove first and last digits
        middle = (num % (10 ** (digits - 1))) // 10
        return check_palindrome(middle, digits - 2)
    
    if x == 0:
        return True
    
    digit_count = get_digits(x)
    return check_palindrome(x, digit_count)


# Test cases
def test_is_palindrome():
    """Test all palindrome functions with various test cases."""
    
    test_cases = [
        (121, True),
        (-121, False),
        (10, False),
        (0, True),
        (1, True),
        (11, True),
        (12321, True),
        (12345, False),
        (1001, True),
        (1000021, False),
        (2147447412, True),
        (-1, False),
    ]
    
    functions = [
        ("String", is_palindrome_string),
        ("Full Reverse", is_palindrome_full_reverse),
        ("Half Reverse", is_palindrome_half_reverse),
        ("Recursive", is_palindrome_recursive),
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


def demonstrate_half_reverse():
    """Demonstrate the half reverse algorithm step by step."""
    print("Half Reverse Algorithm Demonstration:")
    print("=" * 50)
    
    examples = [12321, 1221, 123]
    
    for x in examples:
        print(f"Checking {x}:")
        original_x = x
        reversed_half = 0
        step = 1
        
        while x > reversed_half:
            print(f"  Step {step}: x={x}, reversed_half={reversed_half}")
            reversed_half = reversed_half * 10 + x % 10
            x //= 10
            step += 1
        
        print(f"  Final: x={x}, reversed_half={reversed_half}")
        
        # Check both even and odd digit cases
        is_palindrome = x == reversed_half or x == reversed_half // 10
        print(f"  Is palindrome: {is_palindrome}")
        
        if x == reversed_half:
            print(f"  Even digits: {original_x} -> {x} == {reversed_half}")
        elif x == reversed_half // 10:
            print(f"  Odd digits: {original_x} -> {x} == {reversed_half // 10}")
        
        print()


if __name__ == "__main__":
    demonstrate_half_reverse()
    test_is_palindrome()