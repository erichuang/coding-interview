from typing import List
from collections import defaultdict, deque


def alien_order(words: List[str]) -> str:
    """
    Find the order of characters in alien language using topological sort.

    Time Complexity: O(N × M + V + E) where N = words, M = avg length, V = chars, E = edges
    Space Complexity: O(V + E) for graph storage
    """
    # Step 1: Build graph and in-degree count
    graph = defaultdict(set)
    in_degree = defaultdict(int)

    # Initialize all characters with in-degree 0
    for word in words:
        for char in word:
            in_degree[char] = 0

    # Step 2: Build the graph by comparing adjacent words
    for i in range(len(words) - 1):
        word1, word2 = words[i], words[i + 1]
        min_len = min(len(word1), len(word2))

        # Check for invalid case: word1 is prefix of word2 but word1 > word2
        if len(word1) > len(word2) and word1[:min_len] == word2[:min_len]:
            return ""

        # Find first different character
        for j in range(min_len):
            if word1[j] != word2[j]:
                if word2[j] not in graph[word1[j]]:
                    graph[word1[j]].add(word2[j])
                    in_degree[word2[j]] += 1
                break

    # Step 3: Topological sort using BFS (Kahn's algorithm)
    queue = deque([char for char in in_degree if in_degree[char] == 0])
    result = []

    while queue:
        char = queue.popleft()
        result.append(char)

        # Remove edges and update in-degrees
        for neighbor in graph[char]:
            in_degree[neighbor] -= 1
            if in_degree[neighbor] == 0:
                queue.append(neighbor)

    # Check if we processed all characters (no cycle)
    if len(result) != len(in_degree):
        return ""  # Cycle detected

    return "".join(result)


def alien_order_dfs(words: List[str]) -> str:
    """
    DFS-based topological sort with cycle detection.
    """
    # Build graph
    graph = defaultdict(set)
    chars = set()

    for word in words:
        chars.update(word)

    # Build edges
    for i in range(len(words) - 1):
        word1, word2 = words[i], words[i + 1]
        min_len = min(len(word1), len(word2))

        if len(word1) > len(word2) and word1[:min_len] == word2[:min_len]:
            return ""

        for j in range(min_len):
            if word1[j] != word2[j]:
                graph[word1[j]].add(word2[j])
                break

    # DFS with three states: 0=unvisited, 1=visiting, 2=visited
    state = {char: 0 for char in chars}
    result = []

    def dfs(char):
        if state[char] == 1:  # Cycle detected
            return False
        if state[char] == 2:  # Already processed
            return True

        state[char] = 1  # Mark as visiting

        for neighbor in graph[char]:
            if not dfs(neighbor):
                return False

        state[char] = 2  # Mark as visited
        result.append(char)
        return True

    # Process all characters
    for char in chars:
        if state[char] == 0 and not dfs(char):
            return ""

    return "".join(reversed(result))


# Test cases
if __name__ == "__main__":
    test_cases = [
        (["wrt", "wrf", "er", "ett", "rftt"], "wertf"),
        (["z", "x"], "zx"),
        (["z", "x", "z"], ""),
        (["abc", "ab"], ""),  # Invalid: abc should come before ab
        (["z", "z"], "z"),
        (["ac", "ab", "zc", "zb"], "acbz"),
    ]

    for words, expected in test_cases:
        result1 = alien_order(words)
        result2 = alien_order_dfs(words)

        print(f"Words: {words}")
        print(f"BFS Result: '{result1}', DFS Result: '{result2}', Expected: '{expected}'")

        # For valid cases, verify the ordering is correct
        if expected and result1 and result2:
            # Check if both results are valid topological orders
            def is_valid_order(order, words):
                if len(set(order)) != len(order):  # No duplicates
                    return False

                char_pos = {char: i for i, char in enumerate(order)}

                for i in range(len(words) - 1):
                    word1, word2 = words[i], words[i + 1]
                    for j in range(min(len(word1), len(word2))):
                        if word1[j] != word2[j]:
                            if char_pos[word1[j]] >= char_pos[word2[j]]:
                                return False
                            break
                    else:
                        if len(word1) > len(word2):
                            return False
                return True

            valid1 = is_valid_order(result1, words)
            valid2 = is_valid_order(result2, words)
            print(f"BFS Valid: {valid1}, DFS Valid: {valid2}")
        else:
            # For invalid cases, both should return empty string
            assert result1 == expected and result2 == expected

        print("✓ Passed\n")