def is_happy(n: int) -> bool:
    """
    Determine if a number is happy using hash set approach.

    Args:
        n: Positive integer to check

    Returns:
        True if n is a happy number, False otherwise

    Time Complexity: O(log n)
    Space Complexity: O(log n)
    """
    def get_sum_of_squares(num: int) -> int:
        """Calculate sum of squares of digits."""
        total = 0
        while num > 0:
            digit = num % 10
            total += digit * digit
            num //= 10
        return total

    seen = set()

    while n != 1 and n not in seen:
        seen.add(n)
        n = get_sum_of_squares(n)

    return n == 1


def is_happy_two_pointers(n: int) -> bool:
    """
    Determine if a number is happy using Floyd's cycle detection.

    Time Complexity: O(log n)
    Space Complexity: O(1)
    """
    def get_sum_of_squares(num: int) -> int:
        """Calculate sum of squares of digits."""
        total = 0
        while num > 0:
            digit = num % 10
            total += digit * digit
            num //= 10
        return total

    slow = n
    fast = get_sum_of_squares(n)

    # Floyd's cycle detection algorithm
    while fast != 1 and slow != fast:
        slow = get_sum_of_squares(slow)
        fast = get_sum_of_squares(get_sum_of_squares(fast))

    return fast == 1


def main():
    """Test the is_happy functions with example cases."""
    test_cases = [
        (19, True),
        (2, False),
        (1, True),
        (7, True),
        (10, True),
        (23, True),
        (4, False),
        (20, False),
        (82, True),  # From the 19 example sequence
        (68, False), # From the 19 example sequence but will cycle
    ]

    for i, (n, expected) in enumerate(test_cases):
        result1 = is_happy(n)
        result2 = is_happy_two_pointers(n)

        status1 = "✓" if result1 == expected else "✗"
        status2 = "✓" if result2 == expected else "✗"

        print(f"Test {i + 1}: {status1} hash_set({n}) = {result1}")
        print(f"         {status2} two_pointers({n}) = {result2}, expected {expected}")


if __name__ == "__main__":
    main()