from typing import List, Set


def solve_n_queens(n: int) -> List[List[str]]:
    """
    Solve the N-Queens puzzle using backtracking.

    Args:
        n: Size of the chessboard (n×n)

    Returns:
        List of all distinct solutions

    Time Complexity: O(n!) - Factorial time due to decreasing choices
    Space Complexity: O(n²) - Board storage and recursion depth
    """
    result = []
    board = [['.' for _ in range(n)] for _ in range(n)]

    # Sets to track occupied columns and diagonals
    cols = set()
    diag1 = set()  # row - col
    diag2 = set()  # row + col

    def backtrack(row: int):
        # Base case: all queens placed
        if row == n:
            # Convert board to required format
            solution = [''.join(board_row) for board_row in board]
            result.append(solution)
            return

        # Try placing queen in each column of current row
        for col in range(n):
            # Check if position is under attack
            if col in cols or (row - col) in diag1 or (row + col) in diag2:
                continue

            # Place queen
            board[row][col] = 'Q'
            cols.add(col)
            diag1.add(row - col)
            diag2.add(row + col)

            # Recurse to next row
            backtrack(row + 1)

            # Backtrack
            board[row][col] = '.'
            cols.remove(col)
            diag1.remove(row - col)
            diag2.remove(row + col)

    backtrack(0)
    return result


def main():
    """Test the solve_n_queens function with example cases."""
    test_cases = [1, 2, 3, 4, 5, 8]
    expected_counts = [1, 0, 0, 2, 10, 92]  # Known solution counts

    for i, n in enumerate(test_cases):
        solutions = solve_n_queens(n)
        count = len(solutions)

        status = "✓" if count == expected_counts[i] else "✗"
        print(f"Test {i+1}: {status}")
        print(f"  n = {n}")
        print(f"  Solutions found: {count}")
        print(f"  Expected count:  {expected_counts[i]}")

        # Show first solution for small n
        if count > 0 and n <= 4:
            print(f"  First solution:")
            for row in solutions[0]:
                print(f"    {row}")
        print()


if __name__ == "__main__":
    main()