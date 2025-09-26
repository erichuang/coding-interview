# Alien Dictionary

## Problem Statement

There is a new alien language that uses the English alphabet. However, the order among the letters is unknown to you.

You are given a list of strings `words` from the alien language's dictionary, where the strings in `words` are sorted lexicographically by the rules of this new language.

Return a string of the unique letters in the new alien language sorted in lexicographically increasing order by the new language's rules. If there is no solution, return `""`. If there are multiple solutions, return any of them.

## Constraints

- 1 ≤ words.length ≤ 100
- 1 ≤ words[i].length ≤ 100
- words[i] consists of only lowercase English letters.

## Examples

### Example 1

**Input:** words = ["wrt","wrf","er","ett","rftt"]

**Output:** "wertf"

### Example 2

**Input:** words = ["z","x"]

**Output:** "zx"

### Example 3

**Input:** words = ["z","x","z"]

**Output:** ""

**Explanation:** The order is invalid, so return "".

## Solution Approach

This is a topological sorting problem. We need to:

1. **Build a graph** from the ordering constraints in the words
2. **Detect cycles** (invalid ordering)
3. **Perform topological sort** to get the final order

**Algorithm:**

1. Compare adjacent words to find character ordering relationships
2. Build directed graph where edge u→v means u comes before v
3. Use DFS-based topological sort with cycle detection
4. Return empty string if cycle found, otherwise return the sorted order

**Time Complexity:** O(N × M + V + E) where N = number of words, M = average word length, V = unique characters, E = edges in graph
**Space Complexity:** O(V + E) for graph storage
