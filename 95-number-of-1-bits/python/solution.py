"""
Number of 1 Bits - Bit Manipulation

Problem: Count the number of set bits (1s) in the binary representation of an integer.

Multiple approaches:
1. Check each bit using n & 1
2. Brian Kernighan's algorithm using n & (n-1)  
3. Built-in functions

Time Complexity: O(log n) for approach 1, O(k) for approach 2, O(1) for approach 3
Space Complexity: O(1) - All approaches use constant space
"""


def hamming_weight_basic(n: int) -> int:
    """
    Count set bits using basic bit checking approach.
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    count = 0
    while n:
        count += n & 1  # Check if least significant bit is 1
        n >>= 1        # Right shift to check next bit
    return count


def hamming_weight_kernighan(n: int) -> int:
    """
    Brian Kernighan's algorithm - more efficient for sparse bit patterns.
    
    Key insight: n & (n-1) turns off the rightmost set bit.
    Only iterates for the number of set bits.
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    count = 0
    while n:
        n &= n - 1  # Turn off rightmost set bit
        count += 1
    return count


def hamming_weight_builtin(n: int) -> int:
    """
    Using Python's built-in bin() function and count().
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    return bin(n).count('1')


def hamming_weight_bit_count(n: int) -> int:
    """
    Using Python 3.10+ bit_count() method (most efficient).
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    return n.bit_count()


def hamming_weight_lookup_table(n: int) -> int:
    """
    Using lookup table for 4-bit chunks (educational purpose).
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    # Precomputed lookup table for 4-bit values (0-15)
    lookup = [0, 1, 1, 2, 1, 2, 2, 3, 1, 2, 2, 3, 2, 3, 3, 4]
    
    count = 0
    while n:
        count += lookup[n & 0xF]  # Process 4 bits at a time
        n >>= 4
    return count


def hamming_weight_parallel(n: int) -> int:
    """
    Parallel bit counting using bit manipulation tricks.
    Advanced technique for educational purposes.
    
    Args:
        n: Positive integer
        
    Returns:
        Number of set bits (1s) in binary representation
    """
    # Count bits in parallel using divide and conquer
    n = n - ((n >> 1) & 0x55555555)
    n = (n & 0x33333333) + ((n >> 2) & 0x33333333)
    n = (n + (n >> 4)) & 0x0F0F0F0F
    n = n + (n >> 8)
    n = n + (n >> 16)
    return n & 0x3F


# Test cases
def test_hamming_weight():
    """Test all hamming weight functions with various test cases."""
    
    test_cases = [
        (11, 3),        # 1011 -> 3 ones
        (128, 1),       # 10000000 -> 1 one
        (2147483645, 30),  # Many ones
        (1, 1),         # 1 -> 1 one
        (0, 0),         # 0 -> 0 ones (edge case)
        (255, 8),       # 11111111 -> 8 ones
        (1024, 1),      # 10000000000 -> 1 one
        (2047, 11),     # 11111111111 -> 11 ones
    ]
    
    functions = [
        ("Basic", hamming_weight_basic),
        ("Kernighan", hamming_weight_kernighan),
        ("Built-in", hamming_weight_builtin),
        ("Lookup", hamming_weight_lookup_table),
        ("Parallel", hamming_weight_parallel),
    ]
    
    # Add bit_count if available (Python 3.10+)
    try:
        functions.append(("Bit Count", hamming_weight_bit_count))
    except AttributeError:
        pass
    
    for n, expected in test_cases:
        print(f"Input: {n} (binary: {bin(n)})")
        print(f"Expected: {expected}")
        
        all_pass = True
        for name, func in functions:
            try:
                result = func(n)
                print(f"Got ({name}): {result}")
                if result != expected:
                    all_pass = False
            except AttributeError:
                print(f"Got ({name}): Not available in this Python version")
        
        print(f"Pass: {all_pass}")
        print()


def demonstrate_kernighan_algorithm():
    """Demonstrate Brian Kernighan's algorithm step by step."""
    print("Brian Kernighan's Algorithm Demonstration:")
    print("=" * 50)
    
    n = 12  # Binary: 1100
    original_n = n
    step = 1
    
    print(f"Original number: {original_n} (binary: {bin(original_n)})")
    print()
    
    while n:
        print(f"Step {step}:")
        print(f"  n = {n} (binary: {bin(n)})")
        print(f"  n-1 = {n-1} (binary: {bin(n-1)})")
        n &= n - 1
        print(f"  n & (n-1) = {n} (binary: {bin(n)})")
        print(f"  Removed one set bit")
        print()
        step += 1
    
    print(f"Total set bits removed: {step - 1}")


if __name__ == "__main__":
    demonstrate_kernighan_algorithm()
    test_hamming_weight()