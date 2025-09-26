from typing import List
from collections import deque


def ladder_length(begin_word: str, end_word: str, word_list: List[str]) -> int:
    """
    Find the shortest transformation sequence from begin_word to end_word.

    Uses BFS to find the shortest path in the word transformation graph.

    Args:
        begin_word: Starting word
        end_word: Target word
        word_list: List of valid intermediate words

    Returns:
        Length of shortest transformation sequence, or 0 if impossible

    Time Complexity: O(M² × N) where M = word length, N = number of words
    Space Complexity: O(M × N) for storing words and BFS queue
    """
    if end_word not in word_list:
        return 0

    # Convert to set for O(1) lookup
    word_set = set(word_list)

    # BFS queue: (current_word, transformation_count)
    queue = deque([(begin_word, 1)])
    visited = {begin_word}

    while queue:
        current_word, count = queue.popleft()

        # Try changing each character
        for i in range(len(current_word)):
            for c in 'abcdefghijklmnopqrstuvwxyz':
                if c == current_word[i]:
                    continue

                # Create new word by changing character at position i
                new_word = current_word[:i] + c + current_word[i+1:]

                if new_word == end_word:
                    return count + 1

                if new_word in word_set and new_word not in visited:
                    visited.add(new_word)
                    queue.append((new_word, count + 1))

    return 0


def ladder_length_bidirectional(begin_word: str, end_word: str, word_list: List[str]) -> int:
    """
    Optimized version using bidirectional BFS.

    Search from both ends to reduce the search space.

    Time Complexity: O(M² × N)
    Space Complexity: O(M × N)
    """
    if end_word not in word_list:
        return 0

    word_set = set(word_list)

    # Two sets for bidirectional search
    front = {begin_word}
    back = {end_word}
    visited = set()

    length = 1

    while front and back:
        # Always search from the smaller set
        if len(front) > len(back):
            front, back = back, front

        next_front = set()

        for word in front:
            if word in visited:
                continue
            visited.add(word)

            # Generate all possible mutations
            for i in range(len(word)):
                for c in 'abcdefghijklmnopqrstuvwxyz':
                    if c == word[i]:
                        continue

                    new_word = word[:i] + c + word[i+1:]

                    # Found connection between two searches
                    if new_word in back:
                        return length + 1

                    if new_word in word_set and new_word not in visited:
                        next_front.add(new_word)

        front = next_front
        length += 1

    return 0


# Test cases
if __name__ == "__main__":
    test_cases = [
        ("hit", "cog", ["hot", "dot", "dog", "lot", "log", "cog"], 5),
        ("hit", "cog", ["hot", "dot", "dog", "lot", "log"], 0),
        ("a", "c", ["a", "b", "c"], 2),
        ("hot", "dog", ["hot", "dog"], 0),
        ("hot", "dog", ["hot", "hog", "dog"], 3)
    ]

    for begin, end, words, expected in test_cases:
        result1 = ladder_length(begin, end, words)
        result2 = ladder_length_bidirectional(begin, end, words)
        print(f"Begin: '{begin}', End: '{end}', Words: {words}")
        print(f"BFS Result: {result1}, Bidirectional Result: {result2}, Expected: {expected}")
        assert result1 == expected and result2 == expected
        print("✓ Passed\n")