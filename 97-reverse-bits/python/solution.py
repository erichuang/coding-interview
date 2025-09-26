"""
Reverse Bits - Bit Manipulation

Problem: Reverse bits of a 32-bit unsigned integer.

Multiple approaches:
1. Bit by bit processing
2. Divide and conquer with bit swapping
3. Lookup table for bytes

Time Complexity: O(1) - Fixed 32 operations
Space Complexity: O(1) - Constant extra space
"""


def reverse_bits_iterative(n: int) -> int:
    """
    Reverse bits by processing each bit from right to left.
    
    Args:
        n: 32-bit unsigned integer
        
    Returns:
        Integer with bits reversed
    """
    result = 0
    for i in range(32):
        result = (result << 1) | (n & 1)
        n >>= 1
    return result


def reverse_bits_divide_conquer(n: int) -> int:
    """
    Reverse bits using divide and conquer approach.
    Progressively swap larger chunks of bits.
    
    Args:
        n: 32-bit unsigned integer
        
    Returns:
        Integer with bits reversed
    """
    # Swap odd and even bits
    n = ((n & 0xAAAAAAAA) >> 1) | ((n & 0x55555555) << 1)
    
    # Swap consecutive pairs
    n = ((n & 0xCCCCCCCC) >> 2) | ((n & 0x33333333) << 2)
    
    # Swap nibbles (4-bit groups)
    n = ((n & 0xF0F0F0F0) >> 4) | ((n & 0x0F0F0F0F) << 4)
    
    # Swap bytes
    n = ((n & 0xFF00FF00) >> 8) | ((n & 0x00FF00FF) << 8)
    
    # Swap 16-bit halves
    n = (n >> 16) | (n << 16)
    
    return n & 0xFFFFFFFF  # Ensure 32-bit result


def reverse_bits_lookup(n: int) -> int:
    """
    Reverse bits using lookup table for bytes.
    More efficient for multiple calls.
    
    Args:
        n: 32-bit unsigned integer
        
    Returns:
        Integer with bits reversed
    """
    # Precomputed lookup table for byte reversal (0-255)
    lookup = [
        0, 128, 64, 192, 32, 160, 96, 224, 16, 144, 80, 208, 48, 176, 112, 240,
        8, 136, 72, 200, 40, 168, 104, 232, 24, 152, 88, 216, 56, 184, 120, 248,
        4, 132, 68, 196, 36, 164, 100, 228, 20, 148, 84, 212, 52, 180, 116, 244,
        12, 140, 76, 204, 44, 172, 108, 236, 28, 156, 92, 220, 60, 188, 124, 252,
        2, 130, 66, 194, 34, 162, 98, 226, 18, 146, 82, 210, 50, 178, 114, 242,
        10, 138, 74, 202, 42, 170, 106, 234, 26, 154, 90, 218, 58, 186, 122, 250,
        6, 134, 70, 198, 38, 166, 102, 230, 22, 150, 86, 214, 54, 182, 118, 246,
        14, 142, 78, 206, 46, 174, 110, 238, 30, 158, 94, 222, 62, 190, 126, 254,
        1, 129, 65, 193, 33, 161, 97, 225, 17, 145, 81, 209, 49, 177, 113, 241,
        9, 137, 73, 201, 41, 169, 105, 233, 25, 153, 89, 217, 57, 185, 121, 249,
        5, 133, 69, 197, 37, 165, 101, 229, 21, 149, 85, 213, 53, 181, 117, 245,
        13, 141, 77, 205, 45, 173, 109, 237, 29, 157, 93, 221, 61, 189, 125, 253,
        3, 131, 67, 195, 35, 163, 99, 227, 19, 147, 83, 211, 51, 179, 115, 243,
        11, 139, 75, 203, 43, 171, 107, 235, 27, 155, 91, 219, 59, 187, 123, 251,
        7, 135, 71, 199, 39, 167, 103, 231, 23, 151, 87, 215, 55, 183, 119, 247,
        15, 143, 79, 207, 47, 175, 111, 239, 31, 159, 95, 223, 63, 191, 127, 255
    ]
    
    # Reverse each byte and combine
    result = 0
    for i in range(4):
        byte_val = (n >> (i * 8)) & 0xFF
        result |= lookup[byte_val] << (24 - i * 8)
    
    return result


def reverse_bits_string(n: int) -> int:
    """
    Reverse bits using string manipulation (for educational purposes).
    Less efficient but easier to understand.
    
    Args:
        n: 32-bit unsigned integer
        
    Returns:
        Integer with bits reversed
    """
    # Convert to 32-bit binary string, reverse, convert back
    binary = format(n, '032b')
    reversed_binary = binary[::-1]
    return int(reversed_binary, 2)


# Generate lookup table for byte reversal
def generate_lookup_table():
    """Generate lookup table for reversing bits in a byte."""
    lookup = []
    for i in range(256):
        reversed_byte = 0
        byte = i
        for _ in range(8):
            reversed_byte = (reversed_byte << 1) | (byte & 1)
            byte >>= 1
        lookup.append(reversed_byte)
    return lookup


# Test cases
def test_reverse_bits():
    """Test all reverse bits functions with various test cases."""
    
    test_cases = [
        (0b00000010100101000001111010011100, 964176192),
        (0b11111111111111111111111111111101, 3221225471),
        (0, 0),
        (0xFFFFFFFF, 0xFFFFFFFF),
        (1, 0x80000000),
        (0x80000000, 1),
        (0x12345678, 0x1E6A2C48),
    ]
    
    functions = [
        ("Iterative", reverse_bits_iterative),
        ("Divide & Conquer", reverse_bits_divide_conquer),
        ("Lookup Table", reverse_bits_lookup),
        ("String Method", reverse_bits_string),
    ]
    
    for n, expected in test_cases:
        print(f"Input: {n:032b} ({n})")
        print(f"Expected: {expected:032b} ({expected})")
        
        all_pass = True
        for name, func in functions:
            result = func(n)
            print(f"Got ({name}): {result:032b} ({result})")
            if result != expected:
                all_pass = False
        
        print(f"Pass: {all_pass}")
        print()


def demonstrate_divide_conquer():
    """Demonstrate divide and conquer approach step by step."""
    print("Divide and Conquer Demonstration:")
    print("=" * 50)
    
    n = 0b11010010  # 8-bit example for clarity
    print(f"Original: {n:08b}")
    
    # Step 1: Swap odd and even bits
    n = ((n & 0xAA) >> 1) | ((n & 0x55) << 1)
    print(f"After swapping odd/even: {n:08b}")
    
    # Step 2: Swap pairs
    n = ((n & 0xCC) >> 2) | ((n & 0x33) << 2)
    print(f"After swapping pairs: {n:08b}")
    
    # Step 3: Swap nibbles
    n = ((n & 0xF0) >> 4) | ((n & 0x0F) << 4)
    print(f"After swapping nibbles: {n:08b}")
    
    print()


if __name__ == "__main__":
    demonstrate_divide_conquer()
    test_reverse_bits()