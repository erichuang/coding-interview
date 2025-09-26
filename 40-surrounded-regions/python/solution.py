from typing import List


def solve(board: List[List[str]]) -> None:
    """
    Capture all regions surrounded by 'X'.

    Modifies the board in-place by flipping surrounded 'O's to 'X's.
    Uses DFS to mark all 'O's connected to the border as safe.

    Args:
        board: 2D matrix containing 'X' and 'O'

    Time Complexity: O(m × n) where m, n are board dimensions
    Space Complexity: O(m × n) for recursion stack in worst case
    """
    if not board or not board[0]:
        return

    rows, cols = len(board), len(board[0])

    def dfs(r: int, c: int) -> None:
        """Mark all connected 'O's starting from (r, c) as safe."""
        if (r < 0 or r >= rows or c < 0 or c >= cols or
            board[r][c] != 'O'):
            return

        # Mark as safe (temporarily use '*')
        board[r][c] = '*'

        # Explore all 4 directions
        dfs(r + 1, c)
        dfs(r - 1, c)
        dfs(r, c + 1)
        dfs(r, c - 1)

    # Step 1: Mark all border-connected 'O's as safe
    # Check first and last rows
    for c in range(cols):
        if board[0][c] == 'O':
            dfs(0, c)
        if board[rows - 1][c] == 'O':
            dfs(rows - 1, c)

    # Check first and last columns
    for r in range(rows):
        if board[r][0] == 'O':
            dfs(r, 0)
        if board[r][cols - 1] == 'O':
            dfs(r, cols - 1)

    # Step 2: Process the entire board
    for r in range(rows):
        for c in range(cols):
            if board[r][c] == 'O':
                # Surrounded 'O' -> flip to 'X'
                board[r][c] = 'X'
            elif board[r][c] == '*':
                # Safe 'O' -> restore to 'O'
                board[r][c] = 'O'


def solve_iterative(board: List[List[str]]) -> None:
    """
    Iterative solution using BFS to avoid stack overflow.

    Args:
        board: 2D matrix containing 'X' and 'O'

    Time Complexity: O(m × n)
    Space Complexity: O(m × n) for queue in worst case
    """
    if not board or not board[0]:
        return

    rows, cols = len(board), len(board[0])

    def bfs(start_r: int, start_c: int) -> None:
        """Mark all connected 'O's starting from (start_r, start_c) as safe."""
        queue = [(start_r, start_c)]

        while queue:
            r, c = queue.pop(0)

            if (r < 0 or r >= rows or c < 0 or c >= cols or
                board[r][c] != 'O'):
                continue

            # Mark as safe
            board[r][c] = '*'

            # Add neighbors to queue
            queue.extend([(r + 1, c), (r - 1, c), (r, c + 1), (r, c - 1)])

    # Step 1: Mark all border-connected 'O's as safe
    # Check borders
    for c in range(cols):
        if board[0][c] == 'O':
            bfs(0, c)
        if board[rows - 1][c] == 'O':
            bfs(rows - 1, c)

    for r in range(rows):
        if board[r][0] == 'O':
            bfs(r, 0)
        if board[r][cols - 1] == 'O':
            bfs(r, cols - 1)

    # Step 2: Process the entire board
    for r in range(rows):
        for c in range(cols):
            if board[r][c] == 'O':
                board[r][c] = 'X'
            elif board[r][c] == '*':
                board[r][c] = 'O'


# Test cases
if __name__ == "__main__":
    def test_solve(solve_func):
        # Test case 1
        board1 = [["X","X","X","X"],
                  ["X","O","O","X"],
                  ["X","X","O","X"],
                  ["X","O","X","X"]]

        expected1 = [["X","X","X","X"],
                     ["X","X","X","X"],
                     ["X","X","X","X"],
                     ["X","O","X","X"]]

        solve_func(board1)
        assert board1 == expected1, f"Test 1 failed: {board1}"

        # Test case 2
        board2 = [["X"]]
        expected2 = [["X"]]
        solve_func(board2)
        assert board2 == expected2, f"Test 2 failed: {board2}"

        # Test case 3
        board3 = [["O","O","O"],
                  ["O","O","O"],
                  ["O","O","O"]]

        expected3 = [["O","O","O"],
                     ["O","O","O"],
                     ["O","O","O"]]

        solve_func(board3)
        assert board3 == expected3, f"Test 3 failed: {board3}"

        print("✓ All tests passed")

    print("Testing DFS solution:")
    test_solve(solve)

    print("Testing BFS solution:")
    test_solve(solve_iterative)