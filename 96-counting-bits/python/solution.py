"""
Counting Bits - Dynamic Programming with Bit Manipulation

Problem: Generate array where ans[i] = number of 1 bits in binary of i.

Multiple DP approaches:
1. Using i & (i-1) relationship
2. Using right shift i >> 1 relationship
3. Using offset pattern with powers of 2

Time Complexity: O(n) - Single pass with O(1) work per element
Space Complexity: O(1) - Excluding output array
"""

from typing import List


def count_bits_kernighan(n: int) -> List[int]:
    """
    DP approach using Brian Kernighan's insight: i & (i-1) removes lowest set bit.
    
    Relationship: dp[i] = dp[i & (i-1)] + 1
    
    Args:
        n: Maximum number to count bits for
        
    Returns:
        Array where ans[i] = number of 1 bits in i
    """
    dp = [0] * (n + 1)
    
    for i in range(1, n + 1):
        dp[i] = dp[i & (i - 1)] + 1
    
    return dp


def count_bits_shift(n: int) -> List[int]:
    """
    DP approach using right shift relationship.
    
    Relationship: dp[i] = dp[i >> 1] + (i & 1)
    i >> 1 removes the last bit, i & 1 adds it back if it was 1.
    
    Args:
        n: Maximum number to count bits for
        
    Returns:
        Array where ans[i] = number of 1 bits in i
    """
    dp = [0] * (n + 1)
    
    for i in range(1, n + 1):
        dp[i] = dp[i >> 1] + (i & 1)
    
    return dp


def count_bits_offset(n: int) -> List[int]:
    """
    DP approach using offset pattern with powers of 2.
    
    For numbers in range [2^k, 2^(k+1)), the pattern repeats with +1.
    
    Args:
        n: Maximum number to count bits for
        
    Returns:
        Array where ans[i] = number of 1 bits in i
    """
    dp = [0] * (n + 1)
    offset = 1
    
    for i in range(1, n + 1):
        if offset * 2 == i:
            offset = i
        dp[i] = dp[i - offset] + 1
    
    return dp


def count_bits_naive(n: int) -> List[int]:
    """
    Naive approach using built-in bit counting (for comparison).
    
    Args:
        n: Maximum number to count bits for
        
    Returns:
        Array where ans[i] = number of 1 bits in i
    """
    return [bin(i).count('1') for i in range(n + 1)]


def count_bits_manual(n: int) -> List[int]:
    """
    Manual bit counting for each number (for comparison).
    
    Args:
        n: Maximum number to count bits for
        
    Returns:
        Array where ans[i] = number of 1 bits in i
    """
    def count_ones(num):
        count = 0
        while num:
            count += num & 1
            num >>= 1
        return count
    
    return [count_ones(i) for i in range(n + 1)]


# Test cases
def test_count_bits():
    """Test all counting bits functions with various test cases."""
    
    test_cases = [
        (0, [0]),
        (1, [0, 1]),
        (2, [0, 1, 1]),
        (5, [0, 1, 1, 2, 1, 2]),
        (8, [0, 1, 1, 2, 1, 2, 2, 3, 1]),
        (15, [0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4]),
    ]
    
    functions = [
        ("Kernighan DP", count_bits_kernighan),
        ("Shift DP", count_bits_shift), 
        ("Offset DP", count_bits_offset),
        ("Naive", count_bits_naive),
        ("Manual", count_bits_manual),
    ]
    
    for n, expected in test_cases:
        print(f"Input: n = {n}")
        print(f"Expected: {expected}")
        
        all_pass = True
        for name, func in functions:
            result = func(n)
            print(f"Got ({name}): {result}")
            if result != expected:
                all_pass = False
        
        print(f"Pass: {all_pass}")
        print()


def demonstrate_patterns():
    """Demonstrate the bit counting patterns for educational purposes."""
    print("Bit Counting Patterns Demonstration:")
    print("=" * 50)
    
    n = 15
    for i in range(n + 1):
        binary = bin(i)[2:]
        count = binary.count('1')
        print(f"{i:2d}: {binary:>4s} -> {count} bits")
    
    print("\nKernighan relationship (i & (i-1)):")
    for i in range(1, 9):
        prev = i & (i - 1)
        print(f"dp[{i}] = dp[{prev}] + 1")
    
    print("\nShift relationship (i >> 1):")
    for i in range(1, 9):
        shifted = i >> 1
        last_bit = i & 1
        print(f"dp[{i}] = dp[{shifted}] + {last_bit}")
    
    print()


if __name__ == "__main__":
    demonstrate_patterns()
    test_count_bits()