# Word Ladder

## Problem Statement

A transformation sequence from word `beginWord` to word `endWord` using a dictionary `wordList` is a sequence of words `beginWord -> s1 -> s2 -> ... -> sk` such that:

- Every adjacent pair of words differs by a single letter.
- Every `si` for `1 <= i <= k` is in `wordList`. Note that `beginWord` does not need to be in `wordList`.
- `sk == endWord`

Given two words, `beginWord` and `endWord`, and a dictionary `wordList`, return the length of the shortest transformation sequence from `beginWord` to `endWord`, or `0` if no such sequence exists.

## Constraints

- 1 ≤ beginWord.length ≤ 10
- endWord.length == beginWord.length
- 1 ≤ wordList.length ≤ 5000
- wordList[i].length == beginWord.length
- beginWord, endWord, and wordList[i] consist of lowercase English letters.
- beginWord ≠ endWord
- All the words in wordList are unique.

## Examples

### Example 1

**Input:** beginWord = "hit", endWord = "cog", wordList = ["hot","dot","dog","lot","log","cog"]
**Output:** 5
**Explanation:** One shortest transformation sequence is "hit" -> "hot" -> "dot" -> "dog" -> "cog", which is 5 words long.

### Example 2

**Input:** beginWord = "hit", endWord = "cog", wordList = ["hot","dot","dog","lot","log"]
**Output:** 0
**Explanation:** The endWord "cog" is not in wordList, therefore there is no valid transformation sequence.

### Example 3

**Input:** beginWord = "a", endWord = "c", wordList = ["a","b","c"]
**Output:** 2
**Explanation:** The shortest transformation is "a" -> "c", which is 2 words long.

## Solution Approach

This is a shortest path problem that can be solved using BFS (Breadth-First Search). We treat each word as a node in a graph, and two words are connected if they differ by exactly one character.

**Key insights:**

1. Use BFS to find the shortest path from beginWord to endWord
2. For each word, generate all possible one-character mutations
3. Use a set for O(1) lookup to check if a mutation exists in wordList
4. Track visited words to avoid cycles

**Optimization:** Use bidirectional BFS to reduce the search space by starting from both ends.

**Time Complexity:** O(M² × N) where M = length of each word, N = total number of words
**Space Complexity:** O(M × N) for storing the words and BFS queue
