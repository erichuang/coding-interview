"""
Single Number - Bit Manipulation

Problem: Find the element that appears once while all others appear twice.

Approach: Use XOR operation
- XOR has properties: a ⊕ a = 0, a ⊕ 0 = a
- XORing all elements cancels out pairs, leaves single element

Time Complexity: O(n) - Single pass through array
Space Complexity: O(1) - Only using one variable
"""

from typing import List
from functools import reduce
import operator


def single_number(nums: List[int]) -> int:
    """
    Find the single number that appears once using XOR.
    
    Args:
        nums: Array where every element appears twice except one
        
    Returns:
        The element that appears only once
    """
    result = 0
    for num in nums:
        result ^= num
    return result


def single_number_functional(nums: List[int]) -> int:
    """
    Functional approach using reduce and XOR operator.
    
    Args:
        nums: Array where every element appears twice except one
        
    Returns:
        The element that appears only once
    """
    return reduce(operator.xor, nums, 0)


def single_number_set_approach(nums: List[int]) -> int:
    """
    Alternative approach using set (for educational purposes).
    Less efficient but demonstrates the mathematical relationship.
    
    Args:
        nums: Array where every element appears twice except one
        
    Returns:
        The element that appears only once
    """
    # 2 * (sum of unique numbers) - (sum of all numbers) = single number
    return 2 * sum(set(nums)) - sum(nums)


def single_number_hash_approach(nums: List[int]) -> int:
    """
    Hash table approach (for educational purposes).
    Not optimal for this problem but shows alternative thinking.
    
    Args:
        nums: Array where every element appears twice except one
        
    Returns:
        The element that appears only once
    """
    count = {}
    for num in nums:
        count[num] = count.get(num, 0) + 1
    
    for num, freq in count.items():
        if freq == 1:
            return num
    
    return -1  # Should never reach here with valid input


# Test cases
def test_single_number():
    """Test the single_number functions with various test cases."""
    
    test_cases = [
        ([2, 2, 1], 1),
        ([4, 1, 2, 1, 2], 4),
        ([1], 1),
        ([0, 1, 0], 1),
        ([-1, -1, 2], 2),
        ([1, 2, 3, 2, 1], 3),
    ]
    
    for nums, expected in test_cases:
        result1 = single_number(nums)
        result2 = single_number_functional(nums)
        result3 = single_number_set_approach(nums)
        result4 = single_number_hash_approach(nums)
        
        print(f"Input: {nums}")
        print(f"Expected: {expected}")
        print(f"Got (XOR): {result1}")
        print(f"Got (functional): {result2}")
        print(f"Got (set): {result3}")
        print(f"Got (hash): {result4}")
        
        pass_all = (result1 == expected and result2 == expected and 
                   result3 == expected and result4 == expected)
        print(f"Pass: {pass_all}")
        print()


def demonstrate_xor_properties():
    """Demonstrate XOR properties for educational purposes."""
    print("XOR Properties Demonstration:")
    print("=" * 40)
    
    # Self-inverse property
    a = 5
    print(f"{a} ⊕ {a} = {a ^ a}")
    
    # Identity property  
    print(f"{a} ⊕ 0 = {a ^ 0}")
    
    # Commutative property
    b = 3
    print(f"{a} ⊕ {b} = {a ^ b}, {b} ⊕ {a} = {b ^ a}")
    
    # Associative property
    c = 7
    print(f"({a} ⊕ {b}) ⊕ {c} = {(a ^ b) ^ c}")
    print(f"{a} ⊕ ({b} ⊕ {c}) = {a ^ (b ^ c)}")
    
    print("\nExample with pairs:")
    nums = [4, 1, 2, 1, 2]
    result = 0
    for i, num in enumerate(nums):
        result ^= num
        print(f"Step {i+1}: {result} (after XOR with {num})")
    print(f"Final result: {result}")
    print()


if __name__ == "__main__":
    demonstrate_xor_properties()
    test_single_number()