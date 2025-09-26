def convert(s: str, num_rows: int) -> str:
    """
    Convert string to zigzag pattern and read line by line.

    Args:
        s: Input string
        num_rows: Number of rows in zigzag pattern

    Returns:
        String read line by line from zigzag pattern

    Time Complexity: O(n)
    Space Complexity: O(n)
    """
    if num_rows == 1 or num_rows >= len(s):
        return s

    # Create rows to store characters
    rows = [''] * num_rows
    current_row = 0
    going_down = False

    for char in s:
        rows[current_row] += char

        # Change direction when we hit top or bottom
        if current_row == 0 or current_row == num_rows - 1:
            going_down = not going_down

        # Move to next row
        current_row += 1 if going_down else -1

    # Concatenate all rows
    return ''.join(rows)


def test_convert():
    """Test cases for convert function."""

    # Test case 1
    result1 = convert("PAYPALISHIRING", 3)
    expected1 = "PAHNAPLSIIGYIR"
    assert result1 == expected1

    # Test case 2
    result2 = convert("PAYPALISHIRING", 4)
    expected2 = "PINALSIGYAHRPI"
    assert result2 == expected2

    # Test case 3
    result3 = convert("A", 1)
    expected3 = "A"
    assert result3 == expected3

    # Test case 4 - Two rows
    result4 = convert("ABCD", 2)
    expected4 = "ACBD"
    assert result4 == expected4

    print("All test cases passed!")


if __name__ == "__main__":
    test_convert()