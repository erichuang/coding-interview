"""
Factorial Trailing Zeroes - Mathematical Analysis

Problem: Count trailing zeroes in n! without computing the factorial.

Key insight: Trailing zeroes come from factors of 10 = 2 × 5.
Since there are always more factors of 2 than 5, count factors of 5.

Formula: ⌊n/5⌋ + ⌊n/25⌋ + ⌊n/125⌋ + ⌊n/625⌋ + ...

Time Complexity: O(log₅ n) - Number of powers of 5 ≤ n  
Space Complexity: O(1) - Constant extra space
"""


def trailing_zeroes(n: int) -> int:
    """
    Count trailing zeroes in n! by counting factors of 5.
    
    Args:
        n: Non-negative integer
        
    Returns:
        Number of trailing zeroes in n!
    """
    count = 0
    power_of_5 = 5
    
    while power_of_5 <= n:
        count += n // power_of_5
        power_of_5 *= 5
    
    return count


def trailing_zeroes_iterative(n: int) -> int:
    """
    Alternative iterative approach dividing by 5.
    
    Args:
        n: Non-negative integer
        
    Returns:
        Number of trailing zeroes in n!
    """
    count = 0
    
    while n >= 5:
        n //= 5
        count += n
    
    return count


def trailing_zeroes_recursive(n: int) -> int:
    """
    Recursive approach for educational purposes.
    
    Args:
        n: Non-negative integer
        
    Returns:
        Number of trailing zeroes in n!
    """
    if n < 5:
        return 0
    
    return n // 5 + trailing_zeroes_recursive(n // 5)


def trailing_zeroes_naive(n: int) -> int:
    """
    Naive approach: actually compute factorial and count zeroes.
    Only works for small n due to factorial growth.
    
    Args:
        n: Non-negative integer (should be small)
        
    Returns:
        Number of trailing zeroes in n!
    """
    if n > 20:  # Prevent excessive computation
        return -1
    
    # Compute factorial
    factorial = 1
    for i in range(1, n + 1):
        factorial *= i
    
    # Count trailing zeroes
    count = 0
    while factorial > 0 and factorial % 10 == 0:
        count += 1
        factorial //= 10
    
    return count


def count_factors_in_factorial(n: int, factor: int) -> int:
    """
    General function to count factors of any number in n!.
    Useful for understanding the concept.
    
    Args:
        n: Non-negative integer
        factor: Prime factor to count
        
    Returns:
        Number of times factor appears in prime factorization of n!
    """
    count = 0
    power = factor
    
    while power <= n:
        count += n // power
        power *= factor
    
    return count


# Test cases
def test_trailing_zeroes():
    """Test all trailing zeroes functions with various test cases."""
    
    test_cases = [
        (0, 0),
        (1, 0),
        (3, 0),
        (5, 1),
        (10, 2),
        (25, 6),
        (50, 12),
        (100, 24),
        (125, 31),
        (1000, 249),
    ]
    
    functions = [
        ("Main Method", trailing_zeroes),
        ("Iterative", trailing_zeroes_iterative),
        ("Recursive", trailing_zeroes_recursive),
    ]
    
    for n, expected in test_cases:
        print(f"Input: {n}")
        print(f"Expected: {expected}")
        
        all_pass = True
        for name, func in functions:
            result = func(n)
            print(f"Got ({name}): {result}")
            if result != expected:
                all_pass = False
        
        # Test naive approach for small values
        if n <= 20:
            naive_result = trailing_zeroes_naive(n)
            print(f"Got (Naive): {naive_result}")
            if naive_result != expected:
                all_pass = False
        
        print(f"Pass: {all_pass}")
        print()


def demonstrate_factor_counting():
    """Demonstrate how factors of 5 contribute to trailing zeroes."""
    print("Factor of 5 Counting Demonstration:")
    print("=" * 50)
    
    test_values = [25, 50, 125]
    
    for n in test_values:
        print(f"n = {n}")
        print(f"Multiples of 5: {n // 5}")
        print(f"Multiples of 25: {n // 25}")
        print(f"Multiples of 125: {n // 125}")
        print(f"Multiples of 625: {n // 625}")
        
        total = 0
        power = 5
        breakdown = []
        
        while power <= n:
            contribution = n // power
            total += contribution
            breakdown.append(f"{n}//{power} = {contribution}")
            power *= 5
        
        print(f"Total: {' + '.join(breakdown)} = {total}")
        print(f"Trailing zeroes in {n}!: {total}")
        print()


def analyze_small_factorials():
    """Analyze small factorials to show the pattern."""
    print("Small Factorial Analysis:")
    print("=" * 40)
    
    for n in range(11):
        factorial = 1
        for i in range(1, n + 1):
            factorial *= i
        
        # Count trailing zeroes manually
        temp = factorial
        trailing_count = 0
        while temp > 0 and temp % 10 == 0:
            trailing_count += 1
            temp //= 10
        
        # Count factors of 2 and 5
        factors_2 = count_factors_in_factorial(n, 2)
        factors_5 = count_factors_in_factorial(n, 5)
        
        print(f"{n}! = {factorial}")
        print(f"  Factors of 2: {factors_2}, Factors of 5: {factors_5}")
        print(f"  Trailing zeroes: {trailing_count} = min({factors_2}, {factors_5})")
        print()


if __name__ == "__main__":
    analyze_small_factorials()
    demonstrate_factor_counting()
    test_trailing_zeroes()