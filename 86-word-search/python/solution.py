from typing import List


def exist(board: List[List[str]], word: str) -> bool:
    """
    Check if word exists in the board using backtracking.

    Args:
        board: 2D grid of characters
        word: Target word to search

    Returns:
        True if word exists in board, False otherwise

    Time Complexity: O(m × n × 4^L) where L is word length
    Space Complexity: O(L) for recursion depth
    """
    if not board or not board[0] or not word:
        return False

    m, n = len(board), len(board[0])

    def dfs(row: int, col: int, index: int) -> bool:
        # Base case: found complete word
        if index == len(word):
            return True

        # Check bounds and character match
        if (row < 0 or row >= m or col < 0 or col >= n or
            board[row][col] != word[index]):
            return False

        # Mark as visited by temporarily changing the character
        original_char = board[row][col]
        board[row][col] = '#'  # Use a character not in input

        # Search in 4 directions
        found = (dfs(row + 1, col, index + 1) or  # Down
                dfs(row - 1, col, index + 1) or  # Up
                dfs(row, col + 1, index + 1) or  # Right
                dfs(row, col - 1, index + 1))    # Left

        # Backtrack: restore original character
        board[row][col] = original_char

        return found

    # Try starting from each cell
    for i in range(m):
        for j in range(n):
            if dfs(i, j, 0):
                return True

    return False


def main():
    """Test the exist function with example cases."""
    test_cases = [
        ([["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], "ABCCED"),
        ([["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], "SEE"),
        ([["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], "ABCB"),
        ([["A"]], "A"),
        ([["A","B"],["C","D"]], "ACDB"),
        ([["C","A","A"],["A","A","A"],["B","C","D"]], "AAB"),
    ]

    expected = [True, True, False, True, True, True]

    for i, (board, word) in enumerate(test_cases):
        # Make a copy to avoid modifying original
        board_copy = [row[:] for row in board]
        result = exist(board_copy, word)

        status = "✓" if result == expected[i] else "✗"
        print(f"Test {i+1}: {status}")
        print(f"  Board: {board}")
        print(f"  Word:  '{word}'")
        print(f"  Result:   {result}")
        print(f"  Expected: {expected[i]}")
        print()


if __name__ == "__main__":
    main()